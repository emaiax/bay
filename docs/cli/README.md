# Commands of bay

One file per command with recorded output against the `orbit` sandbox. Behavior lives in `docs/spec/commands.md`; step and workflow inventories live in `docs/bay.md` and `docs/pipelines.html`.

| Command          | File            | Workflow                                              | Engine calls                                                                                                    |
| ---------------- | --------------- | ----------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `bay dock`       | `dock.md`       | `workflow.DockCreate`                                 | `compose config`, `network create/connect`, `volume ls/create` + `busybox cp` (copy), `compose up` (main share) |
| `bay run`        | `run.md`        | `workflow.DockRun`                                    | Same as `bay dock`, then `compose up -d [--wait]`                                                               |
| `bay reset`      | `reset.md`      | `workflow.DockReset`, `workflow.DockResetKeepVolumes` | Full: `undock` (keep worktree) then `dock`. `--keep-volumes`: `compose config`, `network create/connect`        |
| `bay start`      | `start.md`      | `workflow.DockStart`                                  | `network create/connect`, `compose up -d [--wait]` (plus down `share` services)                                 |
| `bay stop`       | `stop.md`       | `workflow.ContainerStop`                              | `compose stop`                                                                                                  |
| `bay link`       | `link.md`       | `workflow.DockLink`                                   | `network create/connect` (plus down `share` services)                                                           |
| `bay undock`     | `undock.md`     | `workflow.DockRemove`, `workflow.DockRemoveReleased`  | `compose down --remove-orphans` (or `rm -f -v` on `--force`), `volume ls/rm`, `network disconnect/rm`           |
| `bay prune`      | `prune.md`      | `workflow.DockPrune`                                  | Same as `bay undock --remove-worktree` per candidate                                                            |
| `bay ls`         | `ls.md`         | `workflow.DockList`                                   | `docker ps -a` (plus `docker system df -v` with `--volumes`)                                                    |
| `bay ps`         | `ps.md`         | `workflow.ContainerList`                              | `docker ps -a` by project label                                                                                 |
| `bay switch`     | `switch.md`     | none                                                  | none (reads git and state files)                                                                                |
| `bay print-urls` | `print-urls.md` | none                                                  | `compose config`                                                                                                |
| `bay env`        | `env.md`        | none                                                  | `compose config` (for `BAY_PORT_*`)                                                                             |
| `bay exec`       | `exec.md`       | none                                                  | `compose config` (for `BAY_PORT_*`)                                                                             |
| `bay inspect`    | `inspect.md`    | none                                                  | none (reads state files)                                                                                        |
| `bay events`     | `events.md`     | none                                                  | `docker events` filtered by project                                                                             |
| `bay version`    | none            | none                                                  | none                                                                                                            |

Every `docker compose` call passes `-p <BAY_PROJECT>` from the target worktree (except plain `docker compose config` in `dock.CheckOverride`). Under `--dry-run`, only read-only calls run; mutating steps print `would ...`.

## The orbit examples

Each command file's `Example with orbit` section was recorded on 2026-12-06 (Docker 29.10.1, Compose v5.8.1) against `scenario/orbit` (`just orbit-reset`, branch `develop`, `docker compose -p orbit up -d`). Re-record with `just orbit-docs` (`tests/orbit/README.md`).

| Order | Commands                                                                                                             | Files                                                 |
| ----- | -------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| 1     | `bay dock feat/warp-drive --yes` (after `--dry-run`)                                                                 | `dock.md`                                             |
| 2     | `bay start`, `bay ps` (and `--share`), `bay print-urls` (worktree and `develop`)                                     | `start.md`, `ps.md`, `print-urls.md`                  |
| 3     | `bay inspect`, `bay env`, `bay exec` on `feat/warp-drive`                                                            | `inspect.md`, `env.md`, `exec.md`                     |
| 4     | `bay link`, `bay ls` (`--modes --volumes`, `--path`, `--containers`), `bay switch` (`feat/warp-drive`, `0`)          | `link.md`, `ls.md`, `switch.md`                       |
| 5     | `bay stop`, `bay events --since 30s --until 0s`, `bay ls`, `bay switch feat/sketch`, `bay ps`                        | `stop.md`, `events.md`, `ls.md`, `ps.md`, `switch.md` |
| 6     | `bay run feat/colony-ship --inherits db=fresh,db_data=copy --yes`                                                    | `run.md`                                              |
| 7     | `bay dock feat/star-map --yes` (adopted worktree), `bay ps feat/star-map`                                            | `dock.md`, `ps.md`                                    |
| 8     | `bay stop develop`, `bay start develop`                                                                              | `stop.md`, `start.md`                                 |
| 9     | `bay undock feat/star-map`, `bay undock feat/warp-drive --remove-worktree`                                           | `undock.md`                                           |
| 10    | `bay prune` (after pushing and merging `feat/colony-ship` into `develop`)                                            | `prune.md`                                            |

## Worktree lifecycle

```mermaid
stateDiagram-v2
  direction LR
  state "no worktree" as none
  state "docked (down)" as built
  state "running" as up
  state "stopped" as stopped
  state "released (undocked)" as released
  [*] --> none
  none --> built: bay dock
  none --> up: bay run
  built --> up: bay start
  up --> stopped: bay stop
  stopped --> up: bay start
  built --> released: bay undock (adopted / --keep-worktree)
  up --> released: bay undock (adopted / --keep-worktree)
  stopped --> released: bay undock (adopted / --keep-worktree)
  built --> none: bay undock (owned / --remove-worktree)
  up --> none: bay undock (owned / --remove-worktree)
  stopped --> none: bay undock (owned / --remove-worktree)
  released --> built: bay dock (adopts)
  built --> built: bay reset
  up --> built: bay reset
  stopped --> built: bay reset
  released --> none: bay undock --remove-worktree
```
