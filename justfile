# Dev tasks of bay. just runs each recipe from the directory of this file, so a recipe acts on the checkout that
# holds it: main at the repo root, or a worktree under .worktrees/.
# Documentation: https://just.systems/man/en/

# Recipes pass their arguments as "$@", so an argument with spaces, like go test -run "a name", stays one word.
set positional-arguments

# Main runs as project bay and a worktree in .worktrees/<dir> as bay-<dir>, named as bay names it: lowercase,
# every character other than a-z, 0-9 and - turned into -, and no second bay- when bay made the dir.
worktree := replace_regex(replace_regex(lowercase(file_name(justfile_directory())), "[^a-z0-9-]", "-"), "^bay-", "")
project := if file_name(parent_directory(justfile_directory())) == ".worktrees" { "bay-" + worktree } else { "bay" }
compose := "docker compose -p " + project
# Each recipe runs in a container of its own that Compose removes when the command exits, so no container stays up.
run := compose + " run --rm"

[default]
[private]
default:
    @just --list --unsorted

# Check that this machine has what the dev container and the orbit tests need, and say how to fix the rest
[group('start')]
doctor:
    #!/usr/bin/env bash
    set -uo pipefail
    missing=0
    ok() { printf '  ok       %s\n' "$1"; }
    no() { printf '  missing  %s: %s\n' "$1" "$2"; missing=$((missing + 1)); }
    command -v git >/dev/null && ok "git $(git --version | cut -d' ' -f3)" || no git "install git"
    docker info >/dev/null 2>&1 && ok "docker $(docker version -f '{{{{.Server.Version}}' 2>/dev/null)" || no docker "start Docker Desktop, OrbStack or the Docker daemon"
    compose=$(docker compose version --short 2>/dev/null || true)
    [ -n "$compose" ] && ok "docker compose $compose" || no "docker compose" "install the Compose plugin of Docker, v2 or later"
    if [ "$missing" -gt 0 ]; then echo "doctor: $missing missing"; exit 1; fi
    echo "doctor: ready. Next: just setup"

# Build the image and download the modules of go.mod into the go volume of this checkout
[group('stack')]
setup:
    {{ compose }} build dev
    {{ run }} -T dev go mod download

# Remove the containers and the go volume of this checkout
[group('stack')]
down:
    {{ compose }} down -v

# Rebuild the bay-dev image, after a change to scenario/bay/Dockerfile
[group('stack')]
build:
    {{ compose }} build dev

# Open a shell in a dev container of this checkout, removed when the shell exits
[group('stack')]
shell:
    {{ run }} dev bash

# Run the tests with the race detector, or go test -race with the given packages and options
[group('test')]
test *args:
    {{ run }} -T dev go test -race "${@:-./...}"

# Show every kind of line of the log in color, as a terminal shows it; go test ./internal/cli -update writes it
[group('test')]
colors:
    @cat internal/cli/testdata/golden/colors.ansi

# Run golangci-lint, with the given options
[group('test')]
lint *args:
    {{ run }} -T dev golangci-lint run "$@"

# Run the tests and golangci-lint, as a PR needs
[group('test')]
check: test lint

# The GOOS and GOARCH of this machine, which just names macos and aarch64.
host_os := if os() == "macos" { "darwin" } else { os() }
host_arch := if arch() == "aarch64" { "arm64" } else if arch() == "x86_64" { "amd64" } else { arch() }

# Build bin/bay for this machine in the dev container, as the orbit tests run it. The commit comes from git on the host:
# the .git of a worktree points to a path the container does not have.
[group('test')]
bin:
    {{ run }} -T -e GOOS={{ host_os }} -e GOARCH={{ host_arch }} -e CGO_ENABLED=0 dev go build -buildvcs=false -ldflags "-X main.revision=$(git rev-parse --short HEAD)" -o bin/bay ./cmd/bay

# orbit, the test stack of scenario/orbit, gets a git repo of its own inside that directory, so bay sees it as a repo:
# branch develop, with origin pointing at itself. bay keeps tracking the files, and commits belong to bay.
# scenario/orbit/README.md says how to use it.
orbit_dir := "scenario/orbit"

# Make scenario/orbit a git repo for bay, with its .env and local files. Does nothing once the repo exists
[group('orbit')]
orbit-init:
    #!/usr/bin/env bash
    set -euo pipefail
    cd {{ orbit_dir }}
    just copy-env-files false && just copy-local-files
    [ -d .git ] && exit 0
    git init -q -b develop
    git config user.name orbit
    git config user.email orbit@localhost
    git remote add origin .
    git add -A
    git commit -qm "orbit as bay sees it"
    git fetch -q origin
    echo "orbit: {{ orbit_dir }} is a git repo on develop. cd there and run ../../bin/bay"

# Every Compose project, volume and network named orbit or orbit-*, then the repo and the worktrees in scenario/orbit.
[confirm("Remove the orbit repo, its worktrees and every orbit container and volume?")]
[doc("Remove the orbit repo, its worktrees and their Docker resources, and make the repo again from the files of today")]
[group('orbit')]
orbit-reset:
    #!/usr/bin/env bash
    set -euo pipefail
    for project in $(docker compose ls -aq | grep -E '^orbit(-|$)' || true); do
      docker compose -p "$project" down -v --remove-orphans
    done
    # Volumes that no container uses, such as a copy that bay made before a failed bay dock.
    docker volume ls -q | { grep -E '^orbit[-_]' || true; } | xargs -r docker volume rm
    # The network of each worktree, orbit-<name>_bay, which bay makes outside Compose.
    docker network ls --format '{{{{.Name}}' | { grep -E '^orbit[-_]' || true; } | xargs -r docker network rm
    rm -rf {{ orbit_dir }}/.git {{ orbit_dir }}/.worktrees
    just orbit-init

[doc("Check the orbit stack and bay on it, every smoke group or the ones named. tests/orbit/README.md lists them. --verbose shows the output that the groups hide")]
[group('orbit')]
orbit-smoke *groups: bin
    tests/orbit/smoke/run.sh "$@"

# Write the orbit examples of docs/cli from the logs that tests/orbit/docs-cli/record.sh made, with Go in the dev container
[private]
docs-cli-write logs:
    {{ run }} -T -v "$1:/logs" -e DOCS_CLI_LOGS=/logs dev go run ./tests/orbit/docs-cli/write.go

[doc("Reset orbit, run the orbit examples of docs/cli again, and write what they print into docs/cli. --verbose prints it all")]
[group('orbit')]
orbit-docs *args: bin
    tests/orbit/docs-cli/record.sh "$@"
