# Config

This file defines where `bay` finds its config, every key and mode, dotenv rewriting, the `before`/`after` commands and the legacy shapes `bay` refuses or still reads.

## Where bay looks for the config

`bay` uses the first file it finds:

1. `.bay.yaml` or `.bay.json` in the repo root, committed.
2. `~/.config/bay/<repo>.yaml`, where `<repo>` is the directory name of main. Its scripts go in `~/.config/bay/<repo>/`. Use it when the repo must not get a commit for `bay`.

If neither exists, every command that reads config exits 2 with the searched paths and `Run bay init to write a draft from docker compose config`.

### YAML parsing and validation

- `bay` reads YAML 1.1 (`yes` is true, `1:00` is 3600) and only the first document of the file.
- It exits 2 on input that makes the file mean something other than its text:

| Input                                                                                          | Message                                                                 |
| ---------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| An alias or anchor, including a merge key `<<: *base`                                          | `<path>: YAML aliases are not allowed`                                  |
| A tag other than `!!str`, `!!int`, `!!float`, `!!bool`, `!!null`, `!!binary`, `!!map`, `!!seq` | `<path>: YAML tag <tag> is not allowed`                                 |
| A date or time with no quotes, such as `2024-01-01`                                            | `<path>: a date or time is not allowed, quote it as text: "2024-01-01"` |
| A value YAML reads as a number but that is not one, such as `!!float abc`                      | `<path>: "abc" is not a number`                                         |
| A key given twice in one map                                                                   | `<path>: duplicate key "<key>"`                                         |

- An unknown key or mode exits 2.
- `bay` reports every config error at once, one per line, in a fixed order:

```text
bay: .bay.yaml: version 2 is unknown, use one of 1
.bay.yaml: cargo.volumes[db_data]: ask must include mode share
.bay.yaml: cargo.services[db]: after.fresh must be a command or a non-empty list of commands
```

- A file that fails to parse, or whose root is not a map, stops at that single error.

### JSON Schema contract

- `schema/v1/config.json` is the JSON Schema for editors.
- Only `bay` checks rules across values: duplicate names or pair `target` values (within a list, across items, or after path cleaning, like `a` and `./a`), two ids that make the same `BAY_INHERIT_` variable, a name that is a directory in main, and a glob that matches a Compose override.
- The schema and `bay` also differ in these cases:

| Config                                                                          | Schema                                          | `bay`   |
| ------------------------------------------------------------------------------- | ----------------------------------------------- | ------- |
| A `files` path with a `..` segment that stays inside the repo, such as `a/../b` | Rejects                                         | Accepts |
| `version: 1.0`                                                                  | Accepts: JSON Schema counts it as the integer 1 | Rejects |
| A `services` id that is no valid name, like `db*`, on an entry with no `name`   | Accepts                                         | Rejects |

- `internal/bay/config/contract_test.go` validates the examples in `docs/spec/examples.md` and `README.md`, plus valid and invalid fixtures, against both the schema and `bay`.

## Top-level keys

| Key          | Type                       | Default                    | What it does                                                                                                                            |
| ------------ | -------------------------- | -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `version`    | integer                    | required                   | Config API version, currently `1` (dev version until v1 is final; after v1, breaking changes increment it and new optional keys do not) |
| `project`    | string                     | required                   | Prefix of the Compose project name and host. Must be a valid DNS label                                                                  |
| `base`       | string                     | `origin/HEAD`              | Base of each new branch, resolved as `origin/<base>`                                                                                    |
| `engine`     | `docker` or `podman`       | `docker`                   | Container engine. `podman` is accepted by config, but commands needing the engine exit 1 (stub)                                         |
| `verbosity`  | `info`, `error` or `debug` | `info`                     | Default log level. See `docs/spec/runtime.md`                                                                                           |
| `ports`      | object                     | `{offset: hash, step: 10}` | `offset`: `hash` or `step`; `step`: positive integer port increment per dock under `step`. See `docs/spec/ports.md`                     |
| `containers` | object                     | `{wait: true}`             | `wait`: whether `bay run` and `bay start` pass `--wait` to `docker compose up -d` (`--wait`/`--no-wait` override). See `commands.md`    |
| `cargo`      | object                     | `{}`                       | What each worktree inherits from main: maps `files`, `volumes` and `services`                                                           |

## `cargo`: `files`, `volumes` and `services`

- The maps under `cargo` declare what a worktree inherits from main beyond the tracked files `git worktree add` brings, and how.
- Each item sits under its id with a `mode`, an optional `ask` list, and an exported `BAY_INHERIT_<ID>`.
- An unlisted volume or service keeps default Compose behavior: the service starts in the worktree and the volume starts empty.

### Modes by cargo type

| List       | Each item is                                                                                         | Modes                                                                                                                                                                                        |
| ---------- | ---------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `files`    | A file outside git, or a glob, from the repo root. A pair `{source, target}` can read a tracked file | `copy`: independent copy<br>`share`: symlink to main's file<br>`copy` with `dotenv: true`: rewrites a dotenv file (see "Dotenv files")                                                       |
| `volumes`  | A Compose volume, without the project prefix (`terra_data`, not `orbit_terra_data`)                  | `copy`: copy main's data<br>`fresh`: empty volume, filled by an `after` command<br>`share`: use main's volume                                                                                |
| `services` | A Compose service                                                                                    | `fresh`: worktree starts its own container<br>`share`: worktree does not start it and uses main's (or a dock's)<br>`skip`: nobody runs it for the worktree (e.g. Storybook, queue dashboard) |

### Item fields

| Field             | Type                  | Default  | What it does                                                                                                                                                                             |
| ----------------- | --------------------- | -------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| id (key)          | string                | required | Name used in `--inherit` and `BAY_INHERIT_<ID>`, and default `name`. Non-string YAML keys (`1`, `true`) exit 2                                                                           |
| `name`            | string or pair        | the id   | Target item. In `files`, a file, glob (never a directory: `priv/localize/**/*`, not `priv/localize`), or `{source, target}`. A list exits 2 (`name is one string, a list goes in names`) |
| `names`           | list                  | none     | Multiple items managed together under one question, each formatted like `name`. Set `name` or `names`, never both                                                                        |
| `mode`            | string                | required | Mode from the table above. When `ask` is set, this is the default chosen by `--yes`                                                                                                      |
| `ask`             | list                  | none     | Two or more modes offered interactively. Must include `mode`                                                                                                                             |
| `before`, `after` | map of key to command | `{}`     | Command(s) running for a mode or for `dock`/`undock`. See "`before` and `after`"                                                                                                         |
| `dotenv`          | boolean               | `false`  | Only in `files`, with `mode: copy` and no `ask`. See "Dotenv files"                                                                                                                      |
| `host`            | boolean               | `false`  | Only in `files`, with `dotenv: true`. Moves `localhost` to the host `bay print-urls` gives the port of each http or websocket URL. See "Move the host of each URL"                       |
| `vars`            | map                   | `{}`     | Only in `files`, with `dotenv: true`. Variables `bay` adds or replaces. See "Dotenv files"                                                                                               |

### Cargo rules

1. **Never share a database volume**: two servers on one data directory corrupt the database. Put the service in `services` with `mode: share` instead.
2. **Unused volumes auto-skip**: a volume mounted only by `share` or `skip` services (found via `docker compose config`) gets mode `skip`: `bay` does not ask or copy.
3. **Copying volumes (`mode: copy`)**:
   - `bay` stops main's containers that use the volume, copies the data with `cp -a` inside a `busybox:1.36` container, and restarts those containers even on failure.
   - The new volume gets the labels `com.docker.compose.project` and `com.docker.compose.volume`.
   - A volume with a fixed `name:` shared between main and the worktree exits 1 before stopping main.
   - A volume main does not have yet is not copied (so `docker run` creates no empty volume in main): it counts as fresh and logs `[fresh] <volume>: not in main`.
   - A fresh volume is any volume in the worktree's Compose config that is not external, not `share`, not copied and not already in Docker, `skip` volumes included (Compose still creates them for `scale: 0` services).
   - `cargo copy volumes` prints a summary such as `6 copied from main, 5 fresh that compose up creates`, then each volume as `[copied] terra_data` or `[fresh] hangar_data`.
   - It prints `stop <n> containers of main during the copy` with each as `[stopped] <name>`, then `start <n> containers of main again` with each as `[running] <name>`.
   - With no copied and no fresh volume, the step skips with `no volume`.
   - `--dry-run` plans only the copies, since the worktree does not exist yet.
4. **Files and globs**:
   - An existing file in the worktree is kept for `share` and plain `copy`. `bay dock` and `bay reset` rewrite a `dotenv: true` file.
   - Globs resolve in main, match dotfiles, and exclude directories, `.git` and `.worktrees/`.
   - A name or glob that matches nothing in main is skipped with a log line.
   - `bay` writes, links and removes a file only inside the worktree: a path that leaves it through a symlink, such as a directory the branch versions as a link elsewhere, exits 1 with `files: cannot write <name> in the worktree`.
   - The same rule covers the Compose override `bay dock` writes, and the copies `bay dock`, `bay reset` and `bay undock` read in the worktree to tell a file bay brought from one the user changed.
5. **Sharing volumes (`mode: share`)**:
   - A `share` volume belongs to main: `bay undock` never removes it.
   - `bay dock`, `bay run`, `bay reset` and `bay start` check that the volume exists in main before they start any `share` service in main. If it is missing, they exit 1 before mutating anything: `volume <name> of main does not exist, so <id> cannot share it. Start main once (docker compose up in main), or give <id> the mode fresh`.
   - A volume mounted by a `share` service in main counts as present: `bay` starts that service and its `up` creates the volume.
6. **Skipping services (`mode: skip`)**:
   - The service gets `scale: 0` in the override like `share`, with no network to main and nothing started in main.
   - Worktree services with `depends_on` on a skipped service still start. To run the service in one worktree, give it `ask: [skip, fresh]` or pass `--inherit <id>=fresh`.

### Source and target

A `{source, target}` pair reads `source` and writes `target`, so a tracked file can become a git-ignored copy in the worktree:

```yaml
cargo:
  files:
    web-env:
      name: {source: frontend/web/.env.development, target: frontend/web/.env.development.local}
      mode: copy
      dotenv: true
```

| Value                                            | Meaning                                          |
| ------------------------------------------------ | ------------------------------------------------ |
| `name: <path>`                                   | One file, same name in main and in the worktree  |
| `names: [<path>, ...]`                           | Several files, each keeping its name             |
| `name: {source: <path>, target: <path>}`         | One file read from `source`, written to `target` |
| `names: [{source: <path>, target: <path>}, ...]` | Several files that change name                   |

A `names` list can mix both forms. Rules:

1. `source` resolves in the worktree first, then in main, so a tracked source comes from the worktree's branch and never goes stale.
2. `target` follows all file rules: never a directory, an existing target stays for plain `copy` and `share`, and duplicate `target` values across items exit 2.
3. Git must ignore `target` (with or without `dotenv: true`) or `bay` exits 2: an untracked file not ignored would make `bay undock` fail.
4. `share` symlinks `target` to main's `source`.
5. `source` always wins over a `target` in main: `bay` never reads main's `target`. Put personal overrides in `vars`.
6. Neither `source` nor `target` accepts globs (exit 2).
7. A pair requires exactly the keys `source` and `target`, both paths. `services` and `volumes` do not accept pairs.

### Answers for `ask`

| Situation                                                            | What `bay dock` does                                                                                                                                                                                                                                                                                                                  |
| -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Interactive terminal                                                 | Menu of modes titled `<id>: how does this dock get it?`, under a line with the kind, the names and the `mode` of the config, each mode with what the dock gets from it. The cursor starts on `mode` (or recorded mode and source under `bay reset`). Arrows and `j`/`k` move, Enter confirms. Ctrl-C exits 130 with `<id>: no answer` |
| `--inherit <id>=<mode>`, repeatable, or `--inherits <id>=<mode>,...` | Uses that mode without asking                                                                                                                                                                                                                                                                                                         |
| No terminal, or `--yes`                                              | Uses `mode` for each item                                                                                                                                                                                                                                                                                                             |

`bay` writes the chosen modes to the state file. `bay ls --modes` shows them.

#### Service `share` menu

For a service item, the menu expands `share` into `share from main` and then one `share from dock <n> · <branch>` entry per eligible dock, in dock order:

- A dock is eligible when it runs the item `fresh`, or shares it from a dock whose chain ends at a dock that still runs it `fresh` (shown with `→ dock <n>`).
- Picking a dock equals `--inherit <id>=share@<dock>`.
- Under `bay reset`, the cursor starts on the recorded source, `share from main` clears the recorded source, and `--yes` or no TTY keeps it. The menu leaves out the worktree being reset and every dock whose chain ends at it or passes through it.

```text
db: how does this dock get it?
service db · .bay.yaml says share

> share from main                               the containers of main
  share from dock 1 · feat/api                  the containers of dock 1
  share from dock 4 · feat/megazord → dock 1    the containers of dock 1
  fresh                                         containers of its own

↑ up • ↓ down • enter submit
```

- Every question of `bay` has this frame, the confirmation of `bay reset` and the menu of `bay switch` too.
- A menu of more than nine options, such as `bay switch` in a repo with many worktrees, also takes `/` to filter, and its help line says so.

## Dotenv files

A file with `dotenv: true` is copied from main (or created empty when main has none and the name is not a glob), then rewritten with the worktree's ports and `vars`. It requires `mode: copy` and forbids `ask`.

```yaml
cargo:
  files:
    dotenv:
      name: apps/*/.env
      mode: copy
      dotenv: true
      vars:
        APP_URL: http://$BAY_HOST:$BAY_PORT_SOL_3000
```

For each file, `bay`:

1. Exits 2 unless `git check-ignore` confirms git ignores the file.
2. Reads the worktree file (or main's file if absent in the worktree) and strips any prior `# bay:begin`..`# bay:end` block. For a pair, reads `source` the same way and never `target`.
3. Exits 1 on any line that is not a comment, blank line, `KEY=value` or `export KEY=value`, naming the offending line.
4. Rewrites `localhost:<port>`, `127.0.0.1:<port>`, `0.0.0.0:<port>` and `<name>.localhost:<port>` matching a published port of main to the worktree port. Ports of `share` or `skip` services keep main's port, except services shared from a dock, which get that dock's port (`docs/spec/ports.md`, "Services shared from a dock"). Internal Compose hosts (`db:5432`) never change.
5. Evaluates each `vars` value through `bash` with `docs/spec/runtime.md` variables (so `$((BAY_PORT_APP_4000 + 1))` expands), then replaces the first matching key or appends it. `vars` wins over step 4. Expansion keeps `bay`'s shell environment even for variables set by `.env`.
6. Appends `# bay:begin`..`# bay:end` with `COMPOSE_PROJECT_NAME`, `BAY_HOST` and each `BAY_PORT_*`.
7. Replaces a symlink instead of writing through it to main.
8. Gives the file the mode of the file it read in step 2, or `0600` when there is none, so a `0600` `.env` with a password stays `0600`.

- A key in `vars` cannot start with `BAY_` or be `COMPOSE_PROJECT_NAME`.
- Plain `copy` files without `dotenv: true` keep main's ports unchanged.

### Move the host of each URL

`host: true` rewrites `localhost` to the worktree's `bay print-urls` host in every URL whose port step 4 moves, for apps that compare request origins with their own URLs.

```yaml
cargo:
  files:
    dotenv:
      name: apps/*/.env
      mode: copy
      dotenv: true
      host: true
```

| In the file of main               | In the worktree                                          |
| --------------------------------- | -------------------------------------------------------- |
| `http://localhost:8080`           | `http://feat-smoke-host.orbit.localhost:19915`           |
| `https://user@localhost:8080/api` | `https://user@feat-smoke-host.orbit.localhost:19915/api` |
| `postgres://localhost:5432/db`    | `postgres://localhost:17267/db`                          |
| `localhost:8080`                  | `localhost:19915`                                        |

1. Only literal `localhost` in URLs with scheme `http`, `https`, `ws` or `wss` moves: database clients outside browsers may not resolve `*.localhost`, and `localhost` reaches the same port. `127.0.0.1`, `0.0.0.0` and other hosts (including main's `<project>.localhost`) stay unchanged.
2. An app server making server-side fetches (such as `API_URL`) must also resolve `*.localhost`. If its resolver does not, pin that variable back to `localhost` in `vars`, which wins over this rewrite: `API_URL: http://localhost:$BAY_PORT_API_8080`.
3. The replacement host matches `bay print-urls` for that port (`BAY_HOST` of the worktree, or of the dock a service is shared from). Ports of services shared from main do not move, so their URLs keep `localhost`.
4. Main's files stay untouched: `bay` writes only the worktree.
5. `bay reset` reads the worktree's existing dotenv file, whose ports already moved at dock time, so toggling `host` later does not change it. Delete the worktree file first, then run `bay reset`.
6. The step prints `bay block in <n> files`, then one item per file, the names in one column, each with:
   - each unique swap in first-seen order, by its ports alone when the host stays (`:18080 -> :26604`, with `×N` for repeats, like `:3000 -> :15913 ×5`) and whole when the host moves (`localhost:8080 -> feat-smoke-host.orbit.localhost:19915`)
   - then the vars it set (`5 vars`), or `bay block only`
   - a port counts once even under both `localhost:<port>` and `127.0.0.1:<port>`, its times added up in the step (`:8080 -> :20993 ×2`)
   - under `--dry-run`, one line per file (`would write <file>: bay block, 2 ports moved, 5 vars set`), each swap whole under it, and the set vars (`set LOG_LEVEL, ORBIT_URL`)
7. Off by default, so configs that omit it keep the prior behavior.

## `before` and `after`

- Each cargo item can declare `before` and `after` maps from a key to a command string or a non-empty list of strings.
- Valid keys are the item's modes and the events `dock` and `undock`. Any other key exits 2 with `before has <key>, which is neither a mode the item gets nor an event (dock, undock)`.
- An item in mode `skip` runs no hooks.

### When hooks run

| Key                | Runs on                                                                                                                                                   |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A mode of the item | `bay dock`, `bay run` and `bay reset` without `--keep-volumes`, when the item gets that mode                                                              |
| `dock`             | The same commands, for the item in any mode except `skip`                                                                                                 |
| `undock`           | `bay undock`, each worktree `bay prune` removes, and `bay reset` without `--keep-volumes` before re-docking, for an item docked in any mode except `skip` |

| Command         | Timing                                                                                     | Typical use                                                                                                                |
| --------------- | ------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------- |
| `before.<mode>` | After `git worktree add` and state file, before files, override, network and volume copies | Fail `bay dock` before touching main, such as when a required image cannot be built                                        |
| `after.<mode>`  | After files, override, network and volumes are in place, before containers start           | Fill or adjust item data: restore a snapshot into a `fresh` volume, point a copied replica at the worktree, run migrations |
| `before.dock`   | Right before the item's `before.<mode>`                                                    | Run setup needed by every mode first                                                                                       |
| `after.dock`    | Right after the item's `after.<mode>`                                                      | Register the dock with a service of main, such as a shared identity provider callback URL                                  |
| `before.undock` | Before containers are removed (after `bay stop` they are stopped, not gone)                | Undo what `after.dock` or `after.<mode>` registered before the stack is removed                                            |
| `after.undock`  | After the project, its volumes and its network are gone, before the worktree is removed    | Clean up resources that require containers to be gone                                                                      |

### Execution and ordering

- `bay` runs each command via `bash -c` from the worktree root with `docs/spec/runtime.md` variables. Variables set by the worktree `.env` are stripped from the environment (`docs/spec/runtime.md`, "The `.env` of a worktree beats the shell").
- All `before` commands run before any `after` command, ordered `files`, `volumes`, `services`, then config order within each map.
- `after` runs before containers start, so a command that needs a service starts it first (for example `docker compose up -d --wait terra`).
- Put mode-specific commands under that mode key (e.g. `after.fresh` for migrations, so `share` never migrates main). An event hook that applies to one mode checks `BAY_INHERIT_<ID>`.
- Call a repo script by relative path, or a config script via `"$BAY_CONFIG_DIR/<repo>/<script>"`.

### Failures, reset and dry-run

- The first failing command stops the list and the command, except for the `undock` warning cases below.
- A failed `before.undock` exits 1 before anything is removed. With `--force`, `bay` logs a warning and continues.
- A failed `after.undock` is always a warning: the stack is already gone, and a retry would run `before.undock` on nothing.
- `bay reset --keep-volumes`, `bay start` and `bay stop` run no hooks. `bay reset --skip-hooks` skips all hooks on `bay reset`.
- `bay reset --keep-volumes` runs no hooks, so it refuses to move an item that has `dock` hooks out of `skip` (or to add one), and refuses to move any docked item that has `undock` hooks.
- `bay reset` runs `undock` hooks with the old modes, then `dock` hooks with the new modes, so external providers see the old registration removed before the new one is added.
- Under `--dry-run`, each command prints `would run <id>.<before|after>:<key>` (for example `would run db.after:fresh`).

### Hook output

- At `info` and `debug`, the step prints one summary naming the items whose commands run, by event or mode, in run order (such as `fresh: db_data, db` or `dock: idp; fresh: db_data`).
- Each command then prints as a process of the step, `↳ <command>`, with its combined stdout and stderr under it in order.
- On a terminal:
  - While the command writes nothing, the live line shows `↳ <command>` and its time. A command that writes nothing gets its line with its time once it ends.
  - On its first write, the `↳ <command>` line prints with no time and the live line leaves the screen until the command ends, so what a user types at a prompt stays.
  - A step whose command wrote and that fails gets its `✗` on a line of its own, never in place: typed input takes rows the log cannot count.
  - Each output line prints at column 6 after a green `·`. Blank lines of the tool take no line.
  - A line with no newline and no carriage return that stalls for 250ms prints anyway, so a prompt shows before the user answers. A line written in parts more than 250ms apart prints as two.
- Off a terminal, the command prints as `$ <item>: <command>`, so a later log says whose command it was, and each output line prints as a step line.
- Carriage returns redraw the current line: only its final text stays.
- Commands inherit `bay`'s stdin but write to a pipe, not the terminal: tools that color only on a TTY print no color, and tools that prompt only on a TTY see none. A plain stdin prompt, such as `read -p`, works as above. A prompt on `/dev/tty`, as `sudo` writes, reaches the screen but the live line can draw over it.
- Under `--quiet`, commands write directly to `bay`'s stdout and stderr without step headers.

Example of a shared service registering each dock:

```yaml
version: 1
project: orbit
cargo:
  services:
    idp:
      mode: share
      ask: [share, fresh]
      after:
        share: just register-dock "http://$BAY_HOST:$BAY_PORT_APP_3000/auth/callback"
      before:
        undock: '[ "$BAY_INHERIT_IDP" != share ] || just unregister-dock "http://$BAY_HOST:$BAY_PORT_APP_3000/auth/callback"'
```

## Legacy config and state

| Legacy shape                           | Behavior                                                                                               |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------ |
| Top-level `files`/`volumes`/`services` | Exits 2: `<key> goes under cargo: now, as cargo.<key>`                                                 |
| Top-level `env_files`                  | Exits 2: `env_files goes under cargo.files now, with mode: copy and dotenv: true`                      |
| File with `mode: rewrite`              | Exits 2: `mode rewrite is now mode: copy with dotenv: true`                                            |
| `cargo.<list>` as a YAML list          | Exits 2: `cargo.<list> must be a map of id to entry, not a list: - id: x becomes x:`                   |
| Top-level `hooks`                      | Exits 2: `hooks goes to the before and after of each cargo item now` (`start` hook has no replacement) |
| State file with `slot` (0-based)       | Read as `dock = slot`                                                                                  |
| State file without `offset`            | Ports fall back to `dock * ports.step`                                                                 |
