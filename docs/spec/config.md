# Config

This file defines where `bay` loads its config, every key and mode, dotenv rewriting, `before`/`after` commands and legacy migration errors.

## Where bay looks for the config

`bay` uses the first file it finds:

1. `.bay.yaml` or `.bay.json` in the repo root, committed.
2. `~/.config/bay/<repo>.yaml`, where `<repo>` is the directory name of main. Its scripts go in `~/.config/bay/<repo>/`. Use it for a repo that must not get a commit for `bay`.

With neither, every command that reads the config exits 2 with the paths it looked for and `Run bay init to write a draft from docker compose config`.

`bay` reads YAML 1.1, so `yes` is true and `1:00` is 3600, and only the first document of the file. It refuses, with exit 2, what would make the file mean something other than its text:

| Input                                                                                          | Message                                                                 |
| ---------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| An alias or anchor, including a merge key `<<: *base`                                          | `<path>: YAML aliases are not allowed`                                  |
| A tag other than `!!str`, `!!int`, `!!float`, `!!bool`, `!!null`, `!!binary`, `!!map`, `!!seq` | `<path>: YAML tag <tag> is not allowed`                                 |
| A date or time with no quotes, such as `2024-01-01`                                            | `<path>: a date or time is not allowed, quote it as text: "2024-01-01"` |
| A value YAML reads as a number but that is not one, such as `!!float abc`                      | `<path>: "abc" is not a number`                                         |
| A key given twice in one map                                                                   | `<path>: duplicate key "<key>"`                                         |

An unknown key or mode exits 2. `bay` reports every problem of the config at once, one per line, in a fixed order:

```
bay: .bay.yaml: version 2 is unknown, use one of 1
.bay.yaml: cargo.volumes[db_data]: ask must include mode share
.bay.yaml: cargo.services[db]: after.fresh must be a command or a non-empty list of commands
```

A file that does not parse, or is not a map, stops at that one error.

`schema/v1/config.json` is the JSON Schema for editors. Only `bay` checks rules across values: a name or a pair `target` repeated in one list, in two items, or once cleaned (`a` and `./a`); two ids with the same `BAY_INHERIT_` variable; a name that is a directory in main; a glob matching a Compose override. The schema and `bay` also differ here:

| Config                                                                          | Schema                                          | `bay`   |
| ------------------------------------------------------------------------------- | ----------------------------------------------- | ------- |
| A `files` path with a `..` segment that stays inside the repo, such as `a/../b` | Rejects                                         | Accepts |
| `version: 1.0`                                                                  | Accepts: JSON Schema counts it as the integer 1 | Rejects |

`internal/config/contract_test.go` checks the config examples of `docs/spec/examples.md` and `README.md`, plus valid and invalid fixtures, against both the schema and `bay`.

## Top-level keys

| Key          | Type                       | Default                    | What it does                                                                                                                                                                                                                   |
| ------------ | -------------------------- | -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `version`    | integer                    | required                   | Version of the config API, now `1`. Until v1 is final, `1` is a dev version: a change can break old configs and keep the number. From then on, a change that breaks old configs increments it, and a new optional key does not |
| `project`    | string                     | required                   | Prefix of the Compose project name and of the host. A DNS label                                                                                                                                                                |
| `base`       | string                     | `origin/HEAD`              | Base of each new branch, as `origin/<base>`                                                                                                                                                                                    |
| `engine`     | `docker` or `podman`       | `docker`                   | The container engine. `podman` is a stub: the config accepts it, and each command that needs the engine exits 1                                                                                                                |
| `verbosity`  | `info`, `error` or `debug` | `info`                     | What `bay` logs. See `docs/spec/runtime.md`                                                                                                                                                                                    |
| `ports`      | object                     | `{offset: hash, step: 10}` | `offset`: `hash` or `step`, how a new worktree moves the ports of main<br>`step`: how far each dock moves them under `step`, a positive integer. See `docs/spec/ports.md`                                                      |
| `containers` | object                     | `{wait: true}`             | `wait`: `true` or `false`, whether `bay run` and `bay start` run `docker compose up -d` with `--wait`. `--wait` and `--no-wait` win over it. See `docs/spec/commands.md`                                                       |
| `cargo`      | object                     | `{}`                       | What each worktree inherits from main: the maps `files`, `volumes` and `services`                                                                                                                                              |

## `cargo`: `files`, `volumes` and `services`

`git worktree add` brings only tracked files. The maps under `cargo` declare what else the worktree gets from main and how: each item sits under its id with a `mode`, an optional `ask` list, and an exported `BAY_INHERIT_<ID>`. A volume or service not listed keeps the default Compose behavior: the service starts in the worktree and the volume starts empty.

| List       | Each item is                                                                                         | Modes                                                                                                                                                                                                |
| ---------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `files`    | A file outside git, or a glob, from the repo root. A pair `{source, target}` can read a tracked file | `copy`: independent copy<br>`share`: symlink to main's file<br>`copy` with `dotenv: true`: rewrites a dotenv file (see Dotenv files)                                                                 |
| `volumes`  | A Compose volume, without the project prefix: `terra_data`, not `orbit_terra_data`                   | `copy`: copy main's data<br>`fresh`: empty volume, an `after` command fills it<br>`share`: use main's volume                                                                                         |
| `services` | A Compose service                                                                                    | `fresh`: the worktree starts its own container<br>`share`: the worktree does not start it and uses main's<br>`skip`: nobody runs it for the worktree (e.g. a component catalog or a queue dashboard) |

| Field       | Type                  | Default  | What it does                                                                                                                                                                                                                   |
| ----------- | --------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| id, the key | string                | required | Name in `--inherit` and `BAY_INHERIT_<ID>`, and default `name`. Non-string YAML keys such as `1` or `true` exit 2                                                                                                              |
| `name`      | string or pair        | the id   | The item. In `files`, a file or glob, never a directory: `priv/localize/**/*`, not `priv/localize`, or a pair `{source, target}` (see Source and target below). A list exits 2 with `name is one string, a list goes in names` |
| `names`     | list                  | none     | Several items that change together with one question, each as `name`. Set `name` or `names`, never both                                                                                                                        |
| `mode`      | string                | required | A mode from the table above. With `ask`, the default that `--yes` takes                                                                                                                                                        |
| `ask`       | list                  | none     | Two or more modes offered in a question. Must include `mode`                                                                                                                                                                   |
| `before`    | map of key to command | `{}`     | Command that runs when the item gets that mode, or on the event `dock` or `undock`. See `before` and `after` below                                                                                                             |
| `after`     | map of key to command | `{}`     | Command that runs when the item gets that mode, or on the event `dock` or `undock`. See `before` and `after` below                                                                                                             |
| `dotenv`    | boolean               | `false`  | Only in `files`, with `mode: copy` and no `ask`. See Dotenv files below                                                                                                                                                        |
| `host`      | boolean               | `false`  | Only in `files`, with `dotenv: true`. Moves `localhost` to the host `bay print-urls` gives the port of each http or websocket URL, see Dotenv files below                                                                      |
| `vars`      | map                   | `{}`     | Only in `files`, with `dotenv: true`. Variables `bay` adds or replaces, see Dotenv files below                                                                                                                                 |

Rules:

1. Never use `share` on a database volume: two servers on one data directory corrupt the database. Put the service in `services` with `mode: share` instead.
2. A volume used only by `share` or `skip` services is skipped: `bay` does not ask or copy, and sets its mode to `skip` (discovered via `docker compose config`).
3. For a volume in mode `copy`, `bay` stops main's containers that use it, copies it with `cp -a` in a `busybox:1.36` container, and restarts those containers even on failure. The new volume gets `com.docker.compose.project` and `com.docker.compose.volume` labels. A volume with a fixed `name:` shared by main and the worktree exits 1 before main stops. A volume main does not have is not copied, since `docker run` would create it empty in main: it counts as fresh, with the line `<volume>, fresh: not in main`. The line of `cargo copy volumes` counts the volumes it copied and the fresh ones that `docker compose up` creates, as `6 copied from main, 5 fresh that compose up creates`, then names each one: `terra_data from main`, `hangar_data, fresh`. A fresh volume is one of the Compose config of the worktree that is not external, not in mode `share`, not copied and not in Docker already; a volume in mode `skip` counts, since Compose creates it even when every service that mounts it has scale 0. With neither kind, the step skips with `no volume`. `--dry-run` plans only the copies: the worktree it would read the config of does not exist yet.
4. A file in mode `share` or `copy` that already exists in the worktree stays. A dotenv file is rewritten by `bay dock` and `bay reset`. A glob resolves in main, matches dotfiles, and excludes directories, `.git` and `.worktrees/`. A name or glob matching nothing in main is skipped with a log line.
5. A `share` volume belongs to main; `bay undock` never removes it. `bay dock`, `bay run`, `bay reset` and `bay start` exit 1 before they change anything when main does not have it yet, with `volume <name> of main does not exist, so <id> cannot share it. Start main once (docker compose up in main), or give <id> the mode fresh`: the override marks it `external`, so Compose would fail only at the up, after `bay` made the worktree. A volume that a service in mode `share` mounts in main counts as there, since `bay` starts that service and its up makes the volume. The check runs before `bay` starts any `share` service in main.
6. A service in mode `skip` gets `scale: 0` in the override like `share`, but creates no network to main and starts nothing in main. Worktree services that `depends_on` it still start. Use `ask: [skip, fresh]` or `--inherit <id>=fresh` to run it in one worktree.

### Source and target

An item of `files` brings each file under the name it has in main. A pair `{source, target}` reads `source` and writes `target`, so a tracked file can reach the worktree as a copy that git ignores:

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

A list of `names` can mix both forms. Rules:

1. `source` resolves in the worktree first, then in main. A tracked source comes from the branch of the worktree, so it never goes stale.
2. `target` follows every rule of a name: it is never a directory, and an existing target in the worktree stays for plain `copy` and `share`. Two items with the same `target` exit 2.
3. Git must ignore `target`, with or without `dotenv: true`, or `bay` exits 2: a file that git could commit makes `bay undock` refuse the worktree.
4. `share` links `target` to the `source` of main.
5. `source` always wins over a target that main has: `bay` never reads the `target` of main. Put personal values in `vars`.
6. `source` and `target` take no glob, since mapping `apps/*/.env` to `apps/*/.env.local` needs a substitution syntax. A glob in either exits 2.
7. A pair needs exactly the keys `source` and `target`, both paths. `services` and `volumes` take no pair: their `name` and `names` stay strings.

### Answers for `ask`

| Situation                                                            | What `bay dock` does                                                                                                                                                                       |
| -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Interactive terminal                                                 | Menu of modes with cursor on `mode`, or on the recorded mode and source under `bay reset`. Arrows, `j` and `k` move, numbers pick, Enter confirms. Ctrl-C exits 130 with `<id>: no answer` |
| `--inherit <id>=<mode>`, repeatable, or `--inherits <id>=<mode>,...` | Uses that mode without asking                                                                                                                                                              |
| No terminal, or `--yes`                                              | Uses `mode` for each item.                                                                                                                                                                 |

`bay` writes the selected modes to the state file. `bay ls --modes` shows them.

For a service item, `share` reads `share from main`, then one `share from dock <n> · <branch>` follows for each docked worktree that runs the item `fresh` or shares it from a dock, in dock order. A dock that shares it shows where its chain ends, and is offered only while that end runs the item `fresh`. Picking a dock is `--inherit <id>=share@<dock>`, and `share from main` drops a source `bay reset` recorded; with `--yes` or no terminal, `bay reset` keeps it. `bay reset` never offers the worktree it makes again, nor a dock whose chain ends at it or goes through it, and starts the cursor on the dock the recorded source was named by.

```text
db
> share from main
  share from dock 1 · feat/api
  share from dock 4 · feat/megazord → dock 1
  fresh
```

## Dotenv files

A file with `dotenv: true` is copied from main (or created empty if main has none and the name is not a glob), then its ports and `vars` are updated for the worktree. It requires `mode: copy` and forbids `ask`.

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

1. Exits 2 unless `git check-ignore` says git ignores the file.
2. Reads the worktree file, or main's file when the worktree has none, and drops any previous `# bay:begin`..`# bay:end` block. For a pair, it reads `source` the same way and never the `target`.
3. Exits 1 on any line that is not a comment, blank line, `KEY=value` or `export KEY=value`, naming the line.
4. Replaces each `localhost:<port>`, `127.0.0.1:<port>`, `0.0.0.0:<port>` and `<name>.localhost:<port>` matching a published port of main with the worktree port. Ports of `share` or `skip` services keep main's port, except a service shared from a dock, which gets the port of that dock (`docs/spec/ports.md`, "Services shared from a dock"); internal Compose hosts such as `db:5432` never change.
5. Evaluates each value in `vars` through `bash` with `docs/spec/runtime.md` variables (so `$((BAY_PORT_APP_4000 + 1))` expands), then replaces the first matching key or appends it. `vars` wins over step 4. The expansion keeps the shell of `bay`, even for a variable the `.env` sets.
6. Appends `# bay:begin`..`# bay:end` with `COMPOSE_PROJECT_NAME`, `BAY_HOST` and each `BAY_PORT_*`.
7. Replaces a symlink instead of writing through it to main.

A var cannot start with `BAY_` or be `COMPOSE_PROJECT_NAME`. Plain `copy` files without `dotenv: true` keep main's ports unchanged.

### Move the host of each URL

Step 4 keeps `localhost`, but `bay print-urls` gives the worktree a host of its own. An app that compares where a request came from with its own URLs needs that host in them. `host: true` moves it too, in each URL whose port step 4 moves:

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

1. Only the literal `localhost` in a URL whose scheme is `http`, `https`, `ws` or `wss` moves: a database client outside a browser may not resolve `*.localhost`, and `localhost` reaches the same port. `127.0.0.1`, `0.0.0.0` and any other host stay, `<project>.localhost` of main included.
2. An app server that calls one of these URLs itself, such as a server-side fetch of `API_URL`, must resolve `*.localhost` too, and not every resolver does. Put that one URL back on `localhost` in `vars`, which wins over this rewrite: `API_URL: http://localhost:$BAY_PORT_API_8080`.
3. The host is the one `bay print-urls` prints for that port: `BAY_HOST` of the worktree, or of the dock a service is shared from. A port of a service shared from main does not move, so its URL keeps `localhost`.
4. Main keeps its files: `bay` writes only the worktree.
5. `bay reset` reads the dotenv file the worktree already has, whose ports moved at the dock, so turning `host` on or off later changes nothing there. Delete the file in the worktree, then run `bay reset`.
6. The lines of the step and the `--dry-run` plan show the new host in each swap: `localhost:8080 -> feat-smoke-host.orbit.localhost:19915`. The step and the plan give each file a line of what it got, `<file>: bay block only` or `<file>: bay block, 2 ports moved, 5 vars set`, then each swap on a line under it; the plan adds a line that names the vars, `set LOG_LEVEL, ORBIT_URL`. A port counts once, even when it shows as `localhost:8080` and as `127.0.0.1:8080`. A swap the file makes several times shows once, in the order it first comes, as `localhost:3000 -> localhost:15913 ×5`.
7. Off by default, so a config that does not set it gets the files it got before.

## `before` and `after`

Each cargo item can declare `before` and `after` as maps from a key to a command string or non-empty list of strings. A key is a valid mode of that item or an event, `dock` or `undock`. Any other key exits 2 with `before has <key>, which is neither a mode the item gets nor an event (dock, undock)`. An item in mode `skip` runs none.

| Key                | Runs on                                                                                                                                                               |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A mode of the item | `bay dock`, `bay run` and `bay reset` without `--keep-volumes`, when the item gets that mode                                                                          |
| `dock`             | The same commands, for the item in any mode but `skip`                                                                                                                |
| `undock`           | `bay undock`, each worktree `bay prune` removes, and `bay reset` without `--keep-volumes` before it docks again, for an item the worktree docked in a mode but `skip` |

`bay` runs each command with `bash -c` from the worktree root with `docs/spec/runtime.md` variables. In a worktree, a variable that its `.env` sets is not in the environment of the command, even when the shell of `bay` has it (`docs/spec/runtime.md`, "The `.env` of a worktree beats the shell"). The first error stops the list and the command, but for the `undock` failures below that are warnings. `bay reset --keep-volumes`, `bay start` and `bay stop` run none, and `bay reset --skip-hooks` runs none of any key.

| Command         | Runs                                                                                           | Use it to                                                                                                                  |
| --------------- | ---------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `before.<mode>` | After `git worktree add` and the state file, before files, override, network and volume copies | Fail `bay dock` before touching main, such as when a required image cannot be built                                        |
| `after.<mode>`  | Once files, override, network and volumes are in place, before containers start                | Fill or adjust item data: restore a snapshot into a `fresh` volume, point a copied replica at the worktree, run migrations |
| `before.dock`   | Right before the `before.<mode>` of the item                                                   | Do what every mode needs first                                                                                             |
| `after.dock`    | Right after the `after.<mode>` of the item                                                     | Register the dock with a service of main, such as the callback URL of a shared identity provider                           |
| `before.undock` | Before the containers are removed. After `bay stop` they are stopped, not gone                 | Remove what `after.dock` or `after.<mode>` registered, before the stack goes                                               |
| `after.undock`  | Once the project, its volumes and its network are gone, before the worktree                    | Clean up what needs the containers gone                                                                                    |

- All `before` commands run before any `after` command, ordered `files`, `volumes`, `services`, then config order inside each list.
- Because `after` runs before containers start, a command needing a service starts it first, e.g. `docker compose up -d --wait terra`.
- Put mode-specific commands under that mode key (e.g. `after.fresh` for migrations so `share` never migrates main). An event command that applies to one mode only reads `BAY_INHERIT_<ID>`.
- A failed `before.undock` exits 1 before anything is removed. With `--force`, `bay` logs it as a warning and goes on. A failed `after.undock` is always a warning: the stack is gone, and a retry would run `before.undock` on nothing.
- `bay reset --keep-volumes` runs no command, so it refuses a move out of `skip` or of nothing for an item with `dock` commands, and any move of a docked item with `undock` commands.
- `bay reset` runs `undock` with the modes the worktree had, then `dock` with the new ones, so a provider sees the old registration removed before the new one.
- Under `--dry-run` each command prints as a `would run <id>.<before|after>:<key>` line, as `would run db.after:fresh`.
- The output of the commands prints under their step at `info` and `debug`. The step prints `<id>.<before|after>:<key>` for each list, as `db.after:fresh`, then each command as `$ <command>`, then what the command writes to stdout and stderr, one stream, in order. On a terminal each line goes after the gutter `    │ `; elsewhere each line is a line of the step. A carriage return redraws a line, so only its last text stays. The commands read stdin of `bay` but write to a pipe, not the terminal: a tool that colors only on a terminal prints no color, and a command cannot ask a question on the terminal. Under `--quiet` the commands write to the stdout and stderr of `bay` as they are, with no line of the step.
- Call a repo script by relative path, or a config script with `"$BAY_CONFIG_DIR/<repo>/<script>"`.

A share service that registers each dock:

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
