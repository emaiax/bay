# Runtime: logging, variables and actions

This file defines `bay`'s log format and levels, exported environment variables, worktree state file and resource actions.

## Logging

- Each action logs under its label, e.g. `network create`, whose first word is its phase (`worktree`, `cargo`, `network`, `containers`). The output a command exists for (`bay env`, `bay ls`, etc.) is not a log line and always prints.
- At `info` the engine reports each call that changes something, once it worked: `network create`, `network connect`, `network disconnect`, `network rm`, `volume create`, `volume copy`, `volume rm`, `compose up`, `compose stop`, `compose down`, `stop`, `start` and `rm`, with its subject (the network, the volume, the project, or a count of containers) and time. Calls of one kind in a row fold into one line: `<subject> ×N` for one subject, else up to three subjects and `+N` more. Reads (`compose config`, `ps`, `inspect`, `volume ls`) appear only at `debug`, as the raw command.
- When stdout is a terminal, the actions print as a tree: the phase as a heading when it changes, after a blank line, then one line per action, marked `✓` (did), `·` (skipped, the reason in gray) or `✗` (failed), with the engine calls of the action under it, once it ends, as gray `↳ docker <kind> <subject>  <time>` lines. A line the action prints after its first goes under it, indented by four spaces, with no mark. A warning or an error of `bay` stands between blank lines. An action that printed `✓` and then fails is marked `✗` in place, while its line is still on the screen. An action that runs actions, as `bay prune` runs `bay undock`, leaves its time to them. The tree ends with `done in <time>: <phase> <time>, ...`, the time of the command and of each phase, except under `--dry-run`. A time reads `120ms` under a second, `1.4s` under a minute and `2m18s` above.

  ```text
  worktree
    ✓ create             origin/main -> orbit-feat-warp-drive
      ~/code/orbit/.worktrees/orbit-feat-warp-drive

  network
    ✓ create             orbit-feat-warp-drive_bay
      ↳ docker network create orbit-feat-warp-drive_bay  42ms

  cargo
    ✓ connect services   connected 2 services to orbit-feat-warp-drive_bay
      terra
      sol
      ↳ docker network connect orbit-feat-warp-drive_bay ×2  61ms

  done in 3.2s: worktree 1.1s, network 42ms, cargo 61ms
  ```

- An action that acted on several items (`cargo drop volumes`, `cargo connect services`, the services `bay` starts in main) says how many on its line, then lists one per line under it. An action with no count, such as `cargo bring files`, leaves its line bare and lists every item under it. In the tree, a name loses the prefix of the project of a worktree, `<project>_`, when every name has it. An engine line whose subjects are all names the action listed folds to `×N`, such as `docker volume rm ×11`, and `--verbose` keeps them. One item stays on the line of the action.

  ```text
  cargo
    ✓ drop volumes       3 volumes
      db_data
      archive_data
      bundle
      ↳ docker volume rm ×3  316ms
  ```

- Otherwise each event is one line, in the order it happened: the seconds since the command started, the phase (`docker` for the engine), the action and the message. A failed action gets a `failed` line.

  ```text
    0.4s  docker     network create     orbit-feat-warp-drive_bay  42ms
    0.4s  network    create             orbit-feat-warp-drive_bay
    0.5s  docker     network connect    orbit-feat-warp-drive_bay ×2  61ms
    0.5s  cargo      connect services   connected 2 services to orbit-feat-warp-drive_bay
    0.5s  cargo      connect services   terra
    0.5s  cargo      connect services   sol
  ```

  An action that acted on several items repeats its line for each one, with the full name, so grep finds it.

- On a terminal (unless `NO_COLOR` is non-empty, [no-color.org](https://no-color.org)), phases are colored by domain (`worktree` blue, `cargo` magenta, `network` cyan, `containers` green, other yellow), step names are bold, skipped actions and engine calls are gray with the time of a call of 10s or more in yellow, the output of a tool under its step is gray, a failed action is red, `bay:` is red for errors, and a warning of `bay` is yellow as a whole. `just colors` prints every kind of line in color, from `internal/cli/testdata/golden/colors.ansi`, which `TestColorGallery` keeps in sync: run `go test ./internal/cli -run TestColorGallery -update` after a change of palette. `NO_COLOR` strips colors and keeps the layout. `--dry-run` lines are never colored. A blank line separates the last action from trailing output such as URLs.
- `docker compose up`, `stop` and `down`, the Compose calls that change state, run with `--progress json`, and `bay` draws their output at `info` and `debug`. On a terminal the action gets its line in the tree first. While Compose runs, one line under it shows a spinner, how many resources are done, the ones still working and the time, redrawn in place. Once Compose ends, that line goes and each resource gets a line under the action, after the gutter `    │ `: a mark (`✔` done, `✘` error, `!` warning, `·` still working), its name (the service of a container without the project and its `-1`, or `volume terra_data`, `network default`, `image busybox:1.36`), its last state, followed for an error or a warning by the details of Compose, and its time from 100ms. A line the action prints after them, such as the summary of `containers` up, follows an empty gutter line, as `    │ => <summary>`. A warning or an error of Compose prints under the action as it comes, marked `!`, but for `container <name> exited (0)`, a job that `bay` waits past, which prints gray and marked `·`. The engine calls of the action that came before Compose print before its resources. Off a terminal each resource that reaches a state prints one line as it happens, `compose` in the phase column, its name in the step column and its state, such as `  0.1s  compose    terra              Healthy`; a state that is still working, such as `Waiting`, prints nothing. `--quiet` shows none of it, and neither does a Compose that refuses `--progress json`: `bay` runs the call again without the flag, its output only in the error. Every Compose call runs with `DOCKER_CLI_HINTS=false`, since the hint of the Docker CLI calls an `up` that `bay` recovers from an error to fix. Ctrl-C interrupts Compose, so it can stop what it started. An action that fails after its resources printed gets its first line marked `✗` in place. The single calls (`network create`, `volume rm`, `stop`, `start` and the rest) keep only their engine line: what they print is an ID or a name.
- `containers` up logs before `docker compose up` and prints a summary after, e.g. `13 of 14 containers up in 7m42s. Exited: sidekiq (17), web (129, out of memory)`. If `docker compose up --wait` stops because one-shot services exited 0, `bay` waits for the remaining services and succeeds; otherwise it fails with the last 5 Compose lines, which a terminal shows already, and `Exited: <service> (<code>)` for each non-zero exit. With `--no-wait`, or `containers.wait: false` and no `--wait` (`docs/spec/commands.md`), it logs `docker compose up -d, without --wait`, runs `docker compose up -d`, and prints `compose up returned in 3s without waiting for healthchecks: bay ps shows the state of each container`: Compose returns before any healthcheck passes, so `bay` counts no containers and cannot apply the rule of one-shot services.

| Level   | Prints                                                                                                                                                                       |
| ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `error` | Errors only, to stderr                                                                                                                                                       |
| `info`  | Errors and warnings to stderr, and each action and the output of `docker compose up`, `stop` and `down` to stdout                                                            |
| `debug` | All of `info`, plus each engine and `before`/`after` command to stderr, and `start`, `end` (with ms) or `fail` for each workflow and action                                  |

`--quiet` sets `error` and `--verbose` sets `debug` for one command, overriding `verbosity`.

`--debug` sets `debug` and produces a failure report. The last of `--debug`, `--no-debug` and `--skip-debug` (or `--no_debug` and `--skip_debug`) wins, and a value of `true`, `t`, `false` or `f`, in either case, after it or after `=` decides it, even after `--no-debug`.

- Log lines prefix their level in place of `bay: ` (`[debug]`, `[info]`, `[error]`). `--dry-run` and primary command output keep no prefix.
- On exit (success or failure), `bay` overwrites `.bay.env` in the current checkout root and adds `/.bay.env` to `.git/info/exclude`, containing `BAY_DEBUG_COMMAND`, `BAY_DEBUG_EXIT`, `BAY_DEBUG_ERROR`, `BAY_DEBUG_AT`, one `BAY_CONTEXT_<KEY>` per field of the state of the workflow, as JSON with map keys sorted and no option that is false, and `bay env` variables (or `BAY_DEBUG_VARS_ERROR`). Values with characters outside `[\w./:@,+=-]` are JSON-encoded.

## Variables

`bay` sets these variables for `before`/`after` commands, dotenv `vars` and `bay exec`, replacing shell values. Unset `BAY_*` variables from the calling shell are cleared so stale values never leak. The git variables that point at a repo (`GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE` and the rest of `git rev-parse --local-env-vars` but the config ones) are cleared too, so a command run from a git hook sees the checkout. Example: project `orbit`, branch `feat/warp-drive`, dock 4.

| Variable                                 | Value                                                                                                                                    | Example                           |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------- |
| `BAY_NAME`                               | Branch in lower case; characters outside `a-z0-9-` become `-`. Unset on main                                                             | `feat-warp-drive`                 |
| `BAY_DOCK`                               | The dock. On main, 0                                                                                                                     | `4`                               |
| `BAY_PROJECT` and `COMPOSE_PROJECT_NAME` | `<project>-<BAY_NAME>`. On main, `<project>`                                                                                             | `orbit-feat-warp-drive`           |
| `BAY_HOST`                               | `<BAY_NAME>.<project>.localhost`. On main, `<project>.localhost`                                                                         | `feat-warp-drive.orbit.localhost` |
| `BAY_MAIN`                               | Path of main                                                                                                                             | `~/code/work/orbit`               |
| `BAY_CONFIG_DIR`                         | Directory of the config file (repo root for `.bay.yaml`)                                                                                 | `~/.config/bay`                   |
| `BAY_INHERIT_<ID>`                       | Mode of each item (`<ID>` upper case, non-`A-Z0-9` as `_`). Skipped items get `skip`                                                     | `BAY_INHERIT_DB=share`            |
| `BAY_PORT_<SERVICE>_<PORT>`              | Host port of each published port, and of each port a service shared from a dock publishes there. Unset while the worktree does not exist | `BAY_PORT_SOL_3000=13030`         |

The worktree directory is `.worktrees/<BAY_PROJECT>`, and the override sets `name: <BAY_PROJECT>` (beating any `name:` in the base Compose file) so plain `docker compose` inside the worktree never targets main.

`bay` persists `branch`, `dock`, `offset`, `modes` and the starting commit (`base`) to `$(git rev-parse --git-dir)/bay`. That file lives under main's `.git`, is never committed, and is removed by `git worktree remove`.

A state file with a `dock` (or `slot`) outside 1 to 99, or an `offset` outside 1 to 65534, is invalid, as one with no `modes` is: bay skips it in `bay ls` and names the file when a command targets it. A port that the offset moves outside 1 to 65535 fails with exit 1, naming the service and the port, before `bay` writes the override, prints `BAY_PORT_*` or prints a URL.

### The `.env` of a worktree beats the shell

In a worktree, `bay` removes from the environment of what it runs there every variable that the root `.env` of the worktree sets. Compose takes a shell variable over its `.env` ([docs](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/)), so without this a shell of main (direnv, for example) gives the worktree main's values: `bay run` from a shell with main's `.envrc` started the app with main's `PHX_HOST` and `PORT`, while the `.env` that `bay` wrote had the worktree's. The failure is silent, wrong URLs and cookies, so `bay` drops the shell value rather than trust it.

| Where                                                                    | Variables of the `.env` | What the process gets                                                                                                                                                                                              |
| ------------------------------------------------------------------------ | ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Compose in a worktree: `config`, `up`, `stop`, `down`                    | Removed                 | The value of the `.env`, which Compose reads itself                                                                                                                                                                |
| `before`/`after` commands and `bay exec` in a worktree                   | Removed                 | No value. A program that loads `.env` itself (Compose, dotenv libraries) gets the worktree's, since those never override a set variable. One that reads only its environment gets none, where before it got main's |
| `vars` of a dotenv file, which `bay` expands while it writes that `.env` | Kept                    | The shell value, as before                                                                                                                                                                                         |
| Main, the shared services `bay` starts in main, and the override check   | Kept                    | The shell, as a `docker compose` run there by hand gets it                                                                                                                                                         |

`bay` never removes `PATH`, `HOME`, `DOCKER_*` or `*_PROXY`, since docker and the shell read them only from their own environment. A `.env` that `bay` cannot read removes nothing, and Compose reports it. To give a command the values of the `.env` themselves, load it in the command: `bay exec feat/x -- bash -c 'set -a; . ./.env; exec <command>'`.

## Actions

An action is one checkout resource. `up` creates it and `down` removes it. Resources removed with another (such as files with the worktree) have only `up`. Commands run actions in this order going up, and in reverse going down.

| Action       | `up`                                                                                  | `down`                                                                                                                                      |
| ------------ | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `worktree`   | `git worktree add` (unless adopted), state file, override exclude line, then `before` | Removes state file and override. With `--worktree`, runs `git worktree remove` and `git branch -d` (`-D` with `--force` or a merged branch) |
| `files`      | Copies or links `files` and writes dotenv files (`docs/spec/config.md`)               |                                                                                                                                             |
| `overrides`  | Writes the Compose override and verifies Compose reads it                             |                                                                                                                                             |
| `network`    | Creates `<BAY_PROJECT>_bay` when a service is in mode `share`                         | Disconnects remaining containers and removes the network                                                                                    |
| `services`   | Connects main's `share` containers to the network                                     |                                                                                                                                             |
| `volumes`    | Copies `copy` volumes (stopping main's users during copy), then runs `after` commands | Removes volumes starting with `<BAY_PROJECT>_` or carrying the worktree's Compose project label                                             |
| `containers` | `docker compose -p <BAY_PROJECT> up -d --wait`, or `up -d` alone with `--no-wait`     | `docker compose -p <BAY_PROJECT> down --remove-orphans` (volumes stay)                                                                      |

On failure, `bay` stops and appends `Done: <labels>` for every side-effect action that finished (omitted under `--dry-run`).
