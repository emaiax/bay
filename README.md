# bay

**Run parallel git worktrees with isolated Docker Compose stacks, zero port collisions, and shared databases.**

[![Release](https://img.shields.io/github/v/release/emaiax/bay)](https://github.com/emaiax/bay/releases)
[![CI](https://github.com/emaiax/bay/actions/workflows/check.yml/badge.svg)](https://github.com/emaiax/bay/actions/workflows/check.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/emaiax/bay)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Review a PR, test a hotfix, or let coding agents work on separate branches at the same time without tearing down your local stack or hitting `port is already allocated`. `bay` creates a linked git worktree with its own Compose project and shifted ports, shares or copies selected files, volumes and services from `main`, and removes both when the branch is done.

```console
$ bay run feat/warp-drive
cargo
  ✓ resolve modes      12 items
    · [copy] idp-users, dotenv, portal-local
    · [share] tool-versions, bundle, db, infra, archive, survey
    · [skip] db_data, archive_data, dashboards

worktree
  ✓ create             worktree orbit-feat-warp-drive from origin/develop
    · checked out in ~/code/orbit/.worktrees/orbit-feat-warp-drive

dock
  ✓ write state        feat/warp-drive docked at slot 1

cargo
  ✓ rewrite files      bay block in 1 file
    · apps/sol/.env  :18080 -> :22486, 5 vars

dock
  ✓ write override     docker-compose.override.yml

network
  ✓ create             orbit-feat-warp-drive_bay
    ↳ docker network create orbit-feat-warp-drive_bay  41ms

cargo
  ✓ connect services   dock orbit-feat-warp-drive_bay to 18 services of main
    ↳ docker network connect orbit-feat-warp-drive_bay terra  60ms
    ↳ docker network connect orbit-feat-warp-drive_bay archive  58ms
    ↳ docker network connect orbit-feat-warp-drive_bay customs  62ms

container
  ✓ start              7 of 8 containers up. Exited: probe (0)
    ↳ docker compose up -d --wait  9.0s
      · sol              Healthy  8.1s
      · probe            Exited

dock: feat/warp-drive, host: feat-warp-drive.orbit.localhost

  portal  :8080   http://feat-warp-drive.orbit.localhost:22486

done in 9.6s: cargo 0.2s, worktree 0.2s, dock 0.2s, network 41ms, container 9.0s

$ bay ls
  DOCK    BRANCH             HOST                               CONTAINERS
* main    develop (main)     orbit.localhost                    29/30
  1       feat/warp-drive    feat-warp-drive.orbit.localhost    7/8
```

## Why bay

Running `COMPOSE_PROJECT_NAME=branch docker compose up` in a second worktree fails as soon as two stacks publish the same port, read ignored `.env` files, or duplicate gigabytes of databases and caches.

| Problem                    | Plain `git worktree` + `docker compose`                 | `bay`                                                                     |
| -------------------------- | ------------------------------------------------------- | ------------------------------------------------------------------------- |
| Port collisions            | Manual edits to compose files or `.env` on every branch | Deterministic port offset per worktree (`hash` or `step`)                 |
| Heavy databases and caches | Duplicate every container and volume, or wire by hand   | Per-service `share`, `fresh`, or `skip` modes over a dedicated network    |
| Ignored `.env` files       | Copy manually and fix `localhost:<port>` references     | Copies files, rewrites shifted ports, exports `BAY_HOST` and `BAY_PORT_*` |
| Daily Compose workflow     | Wrapper scripts or custom flags for every command       | Generates `docker-compose.override.yml` so plain `docker compose` works   |
| Cleanup                    | Orphaned containers, networks, volumes, and stale trees | `bay undock --remove-worktree` and `bay prune`, guarded by `--dry-run`    |

## Install

Requires `git` and Docker Compose v2 with `--progress json`.

### Prebuilt binary

Download the archive for macOS or Linux (`amd64` / `arm64`) from [GitHub Releases](https://github.com/emaiax/bay/releases) and place `bay` on your `PATH`.

### Go

```sh
go install github.com/emaiax/bay/cmd/bay@latest
```

### Nix

```sh
nix run git+https://github.com/emaiax/bay -- version
```

For `home-manager` and flake setup, see [`docs/develop-nix.md`](docs/develop-nix.md).

## Quickstart

Generate a starter `.bay.yaml` from your existing `docker compose config`, start a branch in its own worktree and stack, and tear both down when merged:

```sh
bay init                               # inspect compose config and write .bay.yaml
bay run feat/my-branch                 # create worktree, shift ports, start containers
bay undock feat/my-branch              # remove the stack, and the worktree and branch bay dock created
```

### Shell integration (optional)

Load the shell wrapper so `bay switch` changes your current directory, and `bay undock` run from inside a worktree it removes takes you back to main, and enable completions for commands, branches, docks, and `--inherit` modes:

```sh
eval "$(bay shell-init zsh)"           # ~/.zshrc (also supports bash)
bay shell-init fish | source           # ~/.config/fish/config.fish
```

The Nix package installs these completions for zsh, bash and fish. Elsewhere, `bay completion zsh` (or `bash`, `fish`) prints them. Without `shell-init`, `bay switch` prints the worktree path instead of running `cd`. `bay switch --all` also lists worktrees without a dock.

## How it works

Each worktree gets a dock (`0` for `main`, `1..99` for worktrees), a port offset, and a generated `docker-compose.override.yml` so plain `docker compose` commands work inside any worktree.

- **Git worktrees**: creates linked worktrees under `.worktrees/<project>-<branch>` (or adopts existing ones) so each branch stays in its own directory without stashing or switching branches.
- **No port collisions**: shifts every published port by one offset per worktree (`hash` or `step`).
- **Share or isolate**: attach `main` services over a dedicated network (`share`), run fresh copies (`fresh` / `copy`), or turn services off (`skip`).
- **Dotenv rewriting**: copies ignored `.env` files, rewrites `localhost:<port>` values, and exports `BAY_HOST` and `BAY_PORT_*`.
- **Safe cleanup**: `--dry-run` previews without mutating; `bay undock` removes only the worktree and branch that `bay dock` created, and keeps one with uncommitted changes or unpushed commits; `--remove-worktree` blocks on those unless `--force` is passed.

<p align="center">
  <img src="docs/assets/docks.svg" alt="bay docks architecture">
</p>

## Commands

| Command                                 | What it does                                                           | Reference                                          |
| --------------------------------------- | ---------------------------------------------------------------------- | -------------------------------------------------- |
| `bay dock <branch>`                     | Create worktree and Compose stack with containers stopped              | [`docs/cli/dock.md`](docs/cli/dock.md)             |
| `bay run <branch>`                      | Create worktree, Compose stack, and start containers                   | [`docs/cli/run.md`](docs/cli/run.md)               |
| `bay ls`                                | List `main` and worktrees by dock, host, and container status          | [`docs/cli/ls.md`](docs/cli/ls.md)                 |
| `bay switch [dock]`                     | `cd` into a worktree, or pick one from an interactive menu             | [`docs/cli/switch.md`](docs/cli/switch.md)         |
| `bay ps [branch]`                       | Inspect containers of a worktree                                       | [`docs/cli/ps.md`](docs/cli/ps.md)                 |
| `bay events --since 1h`                 | Show Docker events for containers, volumes, and networks of a worktree | [`docs/cli/events.md`](docs/cli/events.md)         |
| `bay print-urls [branch]`               | Print shifted URLs for a worktree                                      | [`docs/cli/print-urls.md`](docs/cli/print-urls.md) |
| `bay reset [branch]`                    | Rebuild a worktree stack from `.bay.yaml`, prompting for service modes | [`docs/cli/reset.md`](docs/cli/reset.md)           |
| `bay stop [branch]`                     | Stop containers without removing them                                  | [`docs/cli/stop.md`](docs/cli/stop.md)             |
| `bay undock <branch> --remove-worktree` | Remove stack, worktree, and branch, whoever created them               | [`docs/cli/undock.md`](docs/cli/undock.md)         |
| `bay prune --yes`                       | Remove clean merged worktrees                                          | [`docs/cli/prune.md`](docs/cli/prune.md)           |

Run `bay help <command>` for flags, or browse [`docs/cli/`](docs/cli/) for recorded output of every command.

## Configuration

Put `.bay.yaml` in the repo root for the team, or `~/.config/bay/<repo>.yaml` locally (`bay init --global`). Schema: [`schema/v1/config.json`](schema/v1/config.json). Full reference: [`docs/spec/config.md`](docs/spec/config.md).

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

## Docs

| Topic                                   | Path                                             |
| --------------------------------------- | ------------------------------------------------ |
| Behavior specification                  | [`docs/spec/`](docs/spec/README.md)              |
| Per-command reference (recorded output) | [`docs/cli/`](docs/cli/README.md)                |
| Pipelines, steps, and packages          | [`docs/bay.md`](docs/bay.md)                     |
| Developing `bay` in its container       | [`docs/develop.md`](docs/develop.md)             |
| Install and build bay with Nix          | [`docs/develop-nix.md`](docs/develop-nix.md)     |
| Go conventions                          | [`docs/go.md`](docs/go.md)                       |
| Orbit sandbox and smoke tests           | [`tests/orbit/README.md`](tests/orbit/README.md) |

## Development

Requires `git`, Docker Compose v2 with `--progress json` ([Compose CLI reference](https://docs.docker.com/reference/cli/docker/compose/)), [just](https://just.systems/man/en/), and `bay` itself. Go and `golangci-lint` run in the dev container. See [`docs/develop.md`](docs/develop.md) for setup details.

```sh
just doctor        # check host tools
just setup         # build the bay-dev image and download modules
just check         # run go test + golangci-lint in the container
just orbit-smoke   # run real-container tests against disposable scenario/orbit
```

## License

MIT, in [`LICENSE`](LICENSE).
