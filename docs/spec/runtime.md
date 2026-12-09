# Runtime: logging, variables and actions

This file defines `bay`'s log format and levels, exported environment variables, worktree state file and resource actions.

## Logging

Each action logs under a label whose first word is its phase (`worktree`, `cargo`, `network`, `container`, `dock`), such as `network create`. Primary command output (`bay env`, `bay ls`, `bay print-urls`, etc.) is not a log line and always prints.

### Log levels

| Level   | Prints                                                                                                                                      |
| ------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `error` | Errors only, to stderr                                                                                                                      |
| `info`  | Errors and warnings to stderr; each action and the output of `docker compose up`, `stop` and `down` to stdout                               |
| `debug` | All of `info`, plus each engine and `before`/`after` command to stderr, and `start`, `end` (with ms) or `fail` for each workflow and action |

`--quiet` sets `error` and `--verbose` sets `debug` for one command, overriding `verbosity` from config.

### Engine call logging

At `info`, the engine logs each mutating call after it succeeds: `network create`, `network connect`, `network disconnect`, `network rm`, `volume create`, `volume copy`, `volume rm`, `compose up`, `compose stop`, `compose down`, `stop`, `start` and `rm`, with its subject (the network and the service or container joining or leaving it, the volume, the project, or a container count) and duration.

- A `network connect` for a container already on the network reports `already connected` in place of its duration, except during dock reconnects after an `up` of main (where it is the common case).
- Each call prints on its own line, both in the TTY tree and off a terminal, so `grep` finds every name.
- Read-only calls (`compose config`, `ps`, `inspect`, `volume ls`) appear only at `debug`, as raw commands.
- Single calls (`network create`, `volume rm`, `stop`, `start`, etc.) keep only their engine line; their raw Docker output (IDs or names) is not printed.

### Terminal output (TTY tree)

When stdout is a terminal, actions render as a tree. `docs/log-design.html` is the design system of the tree: the role of each color, the glyphs by column and every command drawn with them. When it and `internal/cli` (`color.go` for the colors, `tree.go` for the glyphs and columns) disagree, the code wins: fix the page.

- A blank line and a phase heading print whenever the phase changes.
- Each action prints one line marked `✓` (succeeded), `·` (skipped, with the reason in gray) or `✗` (failed), then a summary that names what it touched, with no verb: the step name is the verb.
- Engine calls of an action appear below the line it printed after them, as `↳ docker <kind> <subject>  <time>` lines, so calls stay grouped with the line that logged them (such as each dock reconnect).
- Extra lines printed by an action are its items: four spaces, a green `·`, then gray text. A step that can do different things to its items tags every item with what it did, or with what the item is now (`[running] orbit-terra-1`), as `[kept] idp-users.yaml` in `cargo bring files` and `[fresh] archive_data` in `cargo copy volumes`. Paths print with `~` for the home directory.
- A warning or error of `bay` stands between blank lines. Only its `bay:` is colored. A `. Run <command>` at its end goes on a line of its own, as `     Run: <command>`; off a terminal the message stays one line.
- An action that printed `✓` and later fails is updated to `✗` in place while its line is still on screen.
- While an action runs for more than 300ms, a live gray line with a yellow spinner renders at the bottom (`⠋ worktree create  3.1s`) along with the engine call it waits on and that call's duration (`⠋ cargo copy volumes  ↳ docker volume copy <from> to <to>  14s`). Once the action prints its own line, the live line moves underneath it (`    ⠋ ↳ docker volume copy ...`). Incoming log lines replace it and it redraws below them; prompts clear it until answered, and so does a hook command from its first write until it ends, since it may wait for what a user types.
- A step with nothing to do because the config omits that feature (such as `cargo run before` with no `before` commands) prints nothing in the tree; `--verbose` shows it as skipped, and off a terminal it prints `skip: no before command`. Steps skipped for other reasons (such as `--skip-hooks`) always print their line.
- An action that delegates to other actions (such as `bay prune` running `bay undock`) leaves timing to them.
- The tree ends with `done in <time>: <phase> <time>, ...` (omitted under `--dry-run`) as the very last line of the command: `bay dock`, `bay run` and `bay start` print it after the URLs, separated by a blank line. Durations format as `120ms` under a second, `1.4s` under a minute and `2m18s` above.

```text
cargo
  ✓ resolve modes      12 items
    · [copy] idp-users, dotenv, portal-local
    · [share] tool-versions, bundle, db, infra, archive, survey
    · [skip] db_data, archive_data, dashboards

worktree
  ✓ create             worktree orbit-feat-warp-drive from origin/main
    · checked out in ~/code/orbit/.worktrees/orbit-feat-warp-drive

dock
  ✓ write state        feat/warp-drive docked at slot 1

network
  ✓ create             orbit-feat-warp-drive_bay
    ↳ docker network create orbit-feat-warp-drive_bay  42ms

cargo
  ✓ connect services   dock orbit-feat-warp-drive_bay to 2 services of main
    ↳ docker network connect orbit-feat-warp-drive_bay terra  33ms
    ↳ docker network connect orbit-feat-warp-drive_bay sol  28ms

done in 3.2s: cargo 63ms, worktree 0.9s, dock 0.2s, network 42ms
```

Every line of the tree follows one grammar (when this table and `internal/cli/log.go` with `tree.go` disagree, the code wins and the table should be updated):

| Element        | Shape                                    | Color                                                     |
| -------------- | ---------------------------------------- | --------------------------------------------------------- |
| Phase          | `cargo`                                  | bold in the hue of the phase                              |
| Step done      | `✓ bring files  from main to dock x`     | `✓` green, name bold, summary gray with its entities bold |
| Step skipped   | `· run before  <reason>`                 | `·` and reason gray, name bold                            |
| Step failed    | `✗ start`                                | red                                                       |
| Step running   | `⠋ copy volumes  ↳ <call>  14s`          | spinner yellow, the rest gray, redrawn                    |
| Item of a step | `    · [kept] idp-users.yaml`            | `·` green, text gray                                      |
| Process        | `    ↳ docker <kind> <subject>  <time>`  | `↳` green, text gray, the time yellow from 10s            |
| Process output | `      · terra  Healthy`                 | `·` green, text gray, a Compose state by its outcome      |
| Warning, error | `bay: <message>`, then `     Run: <cmd>` | `bay:` yellow or red, `Run` bold, the rest default        |
| End            | `done in <time>: <phase> <time>, ...`    | gray, the last line of the command                        |

#### Multi-item actions

- A step summary states what it acted on and where. When its engine calls already name the items, those calls are the list: `cargo connect services` prints `dock <network> to <n> services of main` (plus one line per source dock) with a `network connect` line per service; `cargo drop volumes` prints `3 volumes of the dock` with a `volume rm` line per volume.
- A step whose items are not engine calls (`cargo bring files`, services started in main) shows the count on its line (or leaves the line bare when there is no count) and lists one item per line underneath, even a single one. `cargo bring files` names where its files came from instead: `from <branch of the main worktree> to dock <name>`, its short commit when detached, and no summary when no file came from main.
- In the tree, `<project>_` is stripped from listed item names when every listed name shares that worktree project prefix.

```text
cargo
  ✓ drop volumes       3 volumes of the dock
    ↳ docker volume rm orbit-feat-warp-drive_db_data  102ms
    ↳ docker volume rm orbit-feat-warp-drive_archive_data  98ms
    ↳ docker volume rm orbit-feat-warp-drive_bundle  116ms
```

### Non-terminal output

When stdout is not a terminal, each event prints as one line in chronological order: elapsed seconds, phase (`docker` for engine calls), action and message. A failed action gets a `failed` line.

```text
  0.4s  docker     network create     orbit-feat-warp-drive_bay  42ms
  0.4s  network    create             orbit-feat-warp-drive_bay
  0.5s  docker     network connect    orbit-feat-warp-drive_bay terra  33ms
  0.5s  docker     network connect    orbit-feat-warp-drive_bay sol  28ms
  0.5s  cargo      connect services   dock orbit-feat-warp-drive_bay to 2 services of main
```

Multi-item actions repeat their line for each item using its full name (and each engine call prints its own line) so `grep` matches every entry. Steps whose engine calls already name the items print their summary once.

### Colors

On a terminal (unless `NO_COLOR` is non-empty, [no-color.org](https://no-color.org)):

- Each color has one role: green ok (`✓`, the `·` of an item, the `↳` of a process, a final Compose state), yellow warn, red fail, blue `34` ident (a URL or a variable to copy), gray muted, bold strong.
- Phases are bold in a hue no role uses: `worktree` violet `38;5;99`, `dock` teal `38;5;43`, `cargo` orange `38;5;208`, `network` cyan `36`, `container` sand `38;5;180`. Any other phase is bold alone.
- Step names are bold. A summary is gray with what it touched, a count or a name, bold.
- Items, skipped actions, processes and their output are gray; engine call durations of 10s or more are yellow.
- URLs after steps and in `bay print-urls` start with `dock: <branch>, host: <host>`, the branch and the host bold, then each `:port` gray and each URL blue. Each `VAR` in `bay env` is blue.
- Failed actions are red. A warning or an error colors only its `bay:`, yellow or red.
- `NO_COLOR` strips colors while keeping layout. `--dry-run` lines are never colored. A blank line separates the last action from trailing output such as URLs.
- `just colors` renders every line kind from `internal/cli/testdata/golden/colors.ansi` (kept in sync by `TestColorGallery`; update with `go test ./internal/cli -run TestColorGallery -update`).

### Compose progress and `containers` up

Mutating Compose calls (`docker compose up`, `stop` and `down`) run with `--progress json` and `DOCKER_CLI_HINTS=false`, and `bay` renders their output at `info` and `debug`.

- **On a terminal**: the action line prints bare when Compose starts to draw under it (preceded by any earlier engine calls), and its result fills it in place once Compose ends. While Compose runs, a live line updates in place with a spinner, the call (`↳ docker compose up -d --wait`, with the services it starts when it starts some), the latest Compose warning/error (`! <message>`), done count, active resources and elapsed time. When Compose finishes, that line is replaced by `↳ docker compose up -d --wait  <time>` (the only engine line for that call), followed at column 6 by Compose warnings/errors marked `!` in yellow or red (except `container <name> exited (0)`, which ends the resource as `Exited`, or prints after a green `·` for a job Compose did not name earlier) and one line per resource after a green `·`: resource name (service name without project and `-1`, or `volume terra_data`, `network default`, `image busybox:1.36`), state, details on error/warning, and duration from 100ms. The state takes the color of its outcome: green once final (`Created`, `Started`, `Healthy`, `Stopped`, `Removed`), gray while working or for `Exited` of a job, red for `Error`, yellow for a warning. An `up` continuing past a zero-exit job runs Compose twice in one block so each resource prints once with its second-run state. A later line of the step, as a reconnect, prints as an item, `    · <line>`, and so does the result when its line has scrolled off the screen or under `--verbose`. If the action fails after printing resources, its action line updates to `✗` in place.
- **Off a terminal**: each resource reaching a final state prints one line (`compose` phase, resource name in the step column, state), such as `  0.1s  compose    terra              Healthy`. In-progress states like `Waiting` are omitted.
- **Fallback and flags**: `--quiet` suppresses Compose progress. If Compose rejects `--progress json`, `bay` retries without it and shows Compose output only on error. Ctrl-C forwards to Compose so it can stop what it started.
- **The line of a `container` step**: `start`, `stop` and `remove` print their line once Compose ends, with the result: `13 of 14 containers up. Exited: sidekiq (17), web (129, out of memory)`, `30 containers of orbit`, `8 containers of orbit-feat-warp-drive`. In the tree, the line prints bare when Compose starts to draw under it, and the result fills it in place; when that line has scrolled off the screen, or under `--verbose`, the result goes as an item instead. The call under it names its flags, `docker compose up -d --wait`, and carries the time. Off a terminal, the line follows the call.
- **One-shot services**: if `docker compose up --wait` stops because one-shot services exited 0, `bay` waits for the remaining services and succeeds. Otherwise it fails with the last 5 Compose lines (already visible on a terminal) and `Exited: <service> (<code>)` for each non-zero exit.
- **Without `--wait`**: under `--no-wait` (or `containers.wait: false` with no `--wait`), `bay` runs `docker compose up -d` and prints `up without waiting for healthchecks: bay ps shows the state of each container`. Because Compose returns before healthchecks run, `bay` counts no containers and does not apply the one-shot rule.

### Failure reports (`--debug`)

`--debug` sets log level `debug` and writes a failure report on exit. The last of `--debug`, `--no-debug` and `--skip-debug` (or `--no_debug` and `--skip_debug`) wins, and a trailing or `=` value of `true`, `TRUE`, `t`, `T`, `false`, `FALSE`, `f` or `F` decides it even after `--no-debug`.

- Log lines prefix their level in place of `bay: ` (`[debug]`, `[info]`, `[error]`). `--dry-run` and primary command output keep no prefix.
- On exit (success or failure), `bay` overwrites `.bay.env` in the current worktree root and adds `/.bay.env` to `.git/info/exclude`.
- `.bay.env` contains `BAY_DEBUG_COMMAND`, `BAY_DEBUG_EXIT`, `BAY_DEBUG_ERROR`, `BAY_DEBUG_AT`, one `BAY_CONTEXT_<KEY>` per workflow state field, keyed by the snake_case of the Go field or by its `bay:` tag (JSON with sorted map keys; fields at their zero value, such as false options, omitted), and `bay env` variables (or `BAY_DEBUG_VARS_ERROR`). The keys follow the field names, such as `BAY_CONTEXT_HANGAR`, `BAY_CONTEXT_CARGO` for the Compose project and `BAY_CONTEXT_SLOT` for the number, so they are no stable interface: before #171 the project was `BAY_CONTEXT_STACK` and the number `BAY_CONTEXT_DOCK`, and before #176 the project was `BAY_CONTEXT_DOCK`. Before #199 the flags of `bay ls` wrote `BAY_CONTEXT_MODES`, `BAY_CONTEXT_PATH` and `BAY_CONTEXT_CONTAINERS`, keys that other fields of the state write too, and `BAY_CONTEXT_ALL`: #199 renamed them with a `_FLAG` suffix, and #225 took them out of the state: `cli` alone reads them, so `.bay.env` writes none of them. A test of `internal/workflow/run` refuses two fields with one key. Since #199 `.bay.env` leaves out the watcher of the trace and the answers of `--inherit`, which wrote only their type: `BAY_CONTEXT_WATCH` and `BAY_CONTEXT_ANSWERS` are gone. Since #201 `--remove-worktree` writes `BAY_CONTEXT_REMOVE_WORKTREE`, not `BAY_CONTEXT_WORKTREE`. The fields of the groups of the state (`Worktree`, `Items`, `Ports`, `Containers`, `Prune`, `Listing`) go inline: `BAY_CONTEXT_SLOT`, not `BAY_CONTEXT_PORTS`. Values with characters outside `[\w./:@,+=-]` are JSON-encoded.

## Variables

`bay` exports these variables for `before`/`after` commands, dotenv `vars` and `bay exec`, replacing shell values. Unset `BAY_*` variables from the calling shell are cleared so stale values never leak. Git repo variables (`GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE` and the rest of `git rev-parse --local-env-vars`, excluding config variables) are cleared too so commands run from git hooks see the target worktree.

Example: project `orbit`, branch `feat/warp-drive`, dock 4.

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

### The `.env` of a worktree beats the shell

In a worktree, `bay` strips from the child environment every variable set in the worktree's root `.env`. Docker Compose prefers shell variables over `.env` ([docs](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/)), so a shell that loaded main's `.envrc` (such as direnv) would silently pass main's `PHX_HOST` and `PORT` into the worktree, causing wrong URLs and cookies.

| Where                                                                    | Variables of the `.env` | What the process gets                                                                                                                                                                                   |
| ------------------------------------------------------------------------ | ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Compose in a worktree: `config`, `up`, `stop`, `down`                    | Removed                 | The value from `.env`, which Compose reads itself                                                                                                                                                       |
| `before`/`after` commands and `bay exec` in a worktree                   | Removed                 | Unset. Tools that load `.env` themselves (Compose, dotenv libraries) read the worktree's values, since they never override set variables. Tools that read only their environment get none, never main's |
| `vars` of a dotenv file, which `bay` expands while it writes that `.env` | Kept                    | The shell value, as before                                                                                                                                                                              |
| Main, the shared services `bay` starts in main, and the override check   | Kept                    | The shell value, matching a manual `docker compose` in main                                                                                                                                             |

Exceptions and notes:

- `PATH`, `HOME`, `DOCKER_*` and `*_PROXY` are never removed.
- If the worktree `.env` cannot be read, `bay` removes nothing and lets Compose report the error.
- To pass `.env` values directly into a `bay exec` command's environment, source it explicitly: `bay exec feat/x -- bash -c 'set -a; . ./.env; exec <command>'`.

## Worktree paths and state file

- **Directory**: `.worktrees/<BAY_PROJECT>`. The Compose override sets `name: <BAY_PROJECT>` (overriding any `name:` in the base Compose file) so plain `docker compose` inside the worktree never targets main.
- **State file**: `$(git rev-parse --absolute-git-dir)/bay` (lives under main's `.git`, never committed, removed by `git worktree remove`). Persists `branch`, `dock`, `offset`, `modes`, `sources` for dock-shared services (`docs/spec/ports.md`, "Services shared from a dock"), starting commit (`base`), `owns` and `brought` (`docs/spec/commands.md`, `bay undock`).
- **State validation**: a state file with `dock` (or legacy `slot`) outside 1 to 99, `offset` outside 1 to 65534, missing `modes`, or a malformed `base`, `sources`, `owns` or `brought` is invalid. `bay ls` skips it with a warning, and commands targeting it report the file path.
- **Port bounds**: if the offset moves any port outside 1 to 65535, `bay` exits 1 naming the service and port before writing the override, printing `BAY_PORT_*` or printing URLs.

## Actions

An action represents one worktree resource. `up` creates it and `down` removes it. Resources cleaned up together with another (such as files with the worktree) only have `up`. Commands run actions top-to-bottom going `up`, and in reverse order going `down`.

| Action       | `up`                                                                                  | `down`                                                                                                                                                                                                          |
| ------------ | ------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `worktree`   | `git worktree add` (unless adopted), state file, override exclude line, then `before` | Removes state file and override. With `--remove-worktree`, or on what `bay dock` created, runs `git worktree remove`, then `git branch -d` on a branch `bay dock` created (`-D` with `--force` or a merged branch). A branch `bay dock` did not create stays |
| `files`      | Copies or links `files` and writes dotenv files (`docs/spec/config.md`)               |                                                                                                                                                                                                                 |
| `overrides`  | Writes the Compose override and verifies Compose reads it                             |                                                                                                                                                                                                                 |
| `network`    | Creates `<BAY_PROJECT>_bay` when a service is in mode `share`                         | Disconnects remaining containers and removes the network                                                                                                                                                        |
| `services`   | Connects main's `share` containers to the network                                     |                                                                                                                                                                                                                 |
| `volumes`    | Copies `copy` volumes (stopping main's users during copy), then runs `after` commands | Removes volumes starting with `<BAY_PROJECT>_` or carrying the worktree's Compose project label                                                                                                                 |
| `containers` | `docker compose -p <BAY_PROJECT> up -d --wait`, or `up -d` alone with `--no-wait`     | `docker compose -p <BAY_PROJECT> down --remove-orphans` (volumes stay)                                                                                                                                          |

On failure, `bay` stops and appends `Done: <labels>` for every side-effect action that completed (omitted under `--dry-run`).

## Signals

Each Docker call runs in its own process group so terminal Ctrl-C reaches `bay` alone, and `bay` forwards each signal once to the entire group (both the `docker` CLI and the Compose plugin).

| Signal                      | Behavior                                                                                                                         |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| First Ctrl-C (or `SIGTERM`) | Cancels remaining steps, interrupts the active Docker call (Compose treats it as a graceful stop), and waits for it; exits `130` |
| Second Ctrl-C               | Interrupts the active call again (Compose treats it as force), or exits `bay` immediately when no call is running                |
| Third Ctrl-C                | Kills active process groups and exits `bay`                                                                                      |
| `SIGHUP` (closed terminal)  | Hangs up active process groups and exits `bay` with `129`                                                                        |
| `Ctrl-Z`                    | Stops `bay` alone; any running Compose call continues until `fg`                                                                 |

Additional rules:

- **Restoring main**: a call `bay` runs to bring main back (restarting main's containers after a volume copy) ignores the first Ctrl-C; the second interrupts it and the third kills it.
- **Process group cleanup**: after 30s following a Ctrl-C, or once a cancelled call exits, any remaining processes in its group are killed.
