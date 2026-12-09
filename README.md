# bay

**One git worktree, one isolated Docker Compose stack.**

`bay` creates a linked git worktree with its own Docker Compose project and shifted ports, shares or copies selected files, volumes and services from `main`, and removes both when the branch is done. This repository (`bay`) is the Go implementation of `bay`.

```console
$ bay run feat/warp-drive
worktree
  ✓ create             origin/develop -> orbit-feat-warp-drive
    ~/code/orbit/.worktrees/orbit-feat-warp-drive

cargo
  ✓ rewrite files      apps/sol/.env (localhost:18080 -> localhost:22486)

worktree
  ✓ write override     docker-compose.override.yml

network
  ✓ create             orbit-feat-warp-drive_bay
    ↳ docker network create orbit-feat-warp-drive_bay  41ms

cargo
  ✓ connect services   connected terra, archive, customs to orbit-feat-warp-drive_bay
    ↳ docker network connect orbit-feat-warp-drive_bay ×3  180ms

containers
  ✓ start              docker compose up -d --wait, this can take minutes
    │ ✔ sol              Healthy  8.1s
    │ ✔ probe            Exited
    │
    │ => 7 of 8 containers up in 9s. Exited: probe (0)
    ↳ docker compose up orbit-feat-warp-drive  9.0s

done in 9.6s: worktree 0.4s, cargo 0.2s, network 41ms, containers 9.0s

$ bay ls
  DOCK    BRANCH             HOST                               CONTAINERS
* main    develop (main)     orbit.localhost                    29/30
  1       feat/warp-drive    feat-warp-drive.orbit.localhost    7/8
```

## How it works

Each checkout gets a dock (the main dock, `0`, for `main`, `1..99` for worktrees), a port offset, and a `docker-compose.override.yml` so plain `docker compose` works inside any worktree.

- **Git worktrees**: creates linked worktrees under `.worktrees/<project>-<branch>` (or adopts existing ones) so each branch stays in its own directory without stashing or switching branches.
- **No port collisions**: shifts every published port by one offset per worktree (`hash` or `step`).
- **Share or isolate**: attach `main` services over a dedicated network (`share`), run fresh copies (`fresh`/`copy`), or turn services off (`skip`).
- **Dotenv rewriting**: copies ignored `.env` files, rewrites `localhost:<port>` values, and exports `BAY_HOST` and `BAY_PORT_*`.
- **Safe cleanup**: `--dry-run` previews without mutating; `bay undock --worktree` blocks on dirty trees or unpushed commits unless `--force` is passed.

<p align="center">
  <img src="docs/assets/docks.svg" alt="bay docks architecture">
</p>

## Usage

```sh
bay dock feat/warp-drive               # create worktree and stack (containers down)
bay run feat/warp-drive                # create worktree, stack, and start containers
bay ls                                 # list main and worktrees by dock
bay switch 1                           # cd into the checkout of dock 1, or pick one from a menu
bay ps feat/warp-drive                 # inspect containers of a checkout
bay events --since 1h                  # what Docker did to the containers, volumes and networks of a checkout
bay print-urls feat/warp-drive         # print shifted URLs
bay reset feat/warp-drive              # make a worktree again from .bay.yaml, asking its modes
bay stop feat/warp-drive               # stop containers without removing them
bay undock feat/warp-drive --worktree  # remove stack, worktree, and branch
bay prune --yes                        # remove clean merged worktrees
```

The Nix package installs completion for zsh, bash and fish, of commands, flags, branches, docks and the modes of `--inherit`. Elsewhere, load `bay completion zsh` (or `bash`, `fish`) in the shell.

`bay switch` changes the directory of your shell through a `bay` function. Load it in your shell rc:

```sh
eval "$(bay shell-init zsh)"   # ~/.zshrc
eval "$(bay shell-init bash)"  # ~/.bashrc
bay shell-init fish | source   # ~/.config/fish/config.fish
```

Without it, `bay switch` only prints the path. `bay switch --all` also lists the worktrees with no dock.

Run `bay help <command>` for flags, or see [`docs/cli/`](docs/cli/) for recorded output of every command.

## Configuration

Put `.bay.yaml` in the repo root or `~/.config/bay/<repo>.yaml` locally. `bay init` writes a draft of the first one from `docker compose config`, every service and volume in mode `fresh`, and `bay init --global` the local one. Schema: [`schema/v1/config.json`](schema/v1/config.json). Reference: [`docs/spec/config.md`](docs/spec/config.md).

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/emaiax/bay/main/schema/v1/config.json
version: 1
project: app

cargo:
  files:
    dotenv:
      name: .env
      mode: copy
      dotenv: true
      vars:
        APP_URL: http://$BAY_HOST:$BAY_PORT_WEB_3000
  volumes:
    bundle:
      mode: share
      after:
        share: docker compose run --rm web bundle install
  services:
    db:
      mode: share
      ask: [share, fresh]
      after:
        fresh:
          - docker compose up -d --wait db
          - docker compose run --rm web bin/rails db:prepare
    storybook:
      mode: skip
      ask: [skip, fresh]
```

## Install

Download the archive of your system from the [releases](https://github.com/emaiax/bay/releases): `darwin` or `linux`, `amd64` or `arm64`. On a Mac with Apple silicon:

```sh
v=0.1.0
curl -fLO "https://github.com/emaiax/bay/releases/download/v$v/bay_${v}_darwin_arm64.tar.gz"
curl -fLO "https://github.com/emaiax/bay/releases/download/v$v/checksums.txt"
shasum -a 256 -c --ignore-missing checksums.txt   # expected: bay_0.1.0_darwin_arm64.tar.gz: OK
tar -xzf "bay_${v}_darwin_arm64.tar.gz" bay && mkdir -p ~/.local/bin && install -m 0755 bay ~/.local/bin/bay
bay version                                       # expected: v0.1.0+<commit>
```

The darwin binaries are not signed. A `curl` download gets no `com.apple.quarantine` flag, so macOS runs it. A browser download gets the flag, and Gatekeeper refuses the binary until `xattr -d com.apple.quarantine bay` (unverified).

With Nix, [`docs/develop-nix.md`](docs/develop-nix.md) has the flake and home-manager. With Go 1.27, `GOPRIVATE=forgejo.emx.casa go install github.com/emaiax/bay/cmd/bay@v0.1.0` builds it and `bay version` prints `v0.1.0`. `GOPRIVATE` makes Go fetch from this Forgejo instead of the public Go proxy.

## Development

Requires `git`, Docker Compose v2 with `--progress json` ([Compose CLI reference](https://docs.docker.com/reference/cli/docker/compose/)), and [just](https://just.systems/man/en/). Go and `golangci-lint` run in the dev container. [`docs/develop.md`](docs/develop.md) has the steps.

```sh
just doctor        # check host tools
just setup         # build the bay-dev image and download the modules
just check         # run go test + golangci-lint in the container
just orbit-smoke   # run real-container tests against disposable scenario/orbit
```

## Docs

| Topic                                   | Path                                             |
| --------------------------------------- | ------------------------------------------------ |
| Behavior specification                  | [`docs/spec/`](docs/spec/README.md)              |
| Per-command reference (recorded output) | [`docs/cli/`](docs/cli/README.md)                |
| Pipelines, steps, and packages          | [`docs/bay.md`](docs/bay.md)                     |
| Developing `bay` in its container    | [`docs/develop.md`](docs/develop.md)             |
| Installing and building with Nix        | [`docs/develop-nix.md`](docs/develop-nix.md)     |
| Go conventions                          | [`docs/go.md`](docs/go.md)                       |
| Orbit sandbox and smoke tests           | [`tests/orbit/README.md`](tests/orbit/README.md) |
