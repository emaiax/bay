# Commands

This file defines every `bay` command, its flags, exit codes and `--dry-run` behavior.

## Common CLI behavior

### Target resolution

Commands that target a worktree take a branch, `BAY_NAME` or dock number, and default to the worktree of the current directory.

- A dock number is digits with no leading zero: `0` is main, `01` is a branch.
- A number with no worktree on that dock falls back to the docked worktree whose branch has that name, if any.
- A dock and a branch that both exist and name different worktrees exit 2: run the command from inside the worktree instead.

### Exit codes

| Code  | Meaning                       |
| ----- | ----------------------------- |
| `0`   | Success                       |
| `1`   | Operational error             |
| `2`   | Wrong usage or invalid config |
| `130` | Interrupted (Ctrl-C)          |

### Global flags and boolean syntax

- Every command takes `--verbose`, `--quiet` and `--debug` (`docs/spec/runtime.md`).
- An argument before `--` that is not valid UTF-8 exits 2.
- A boolean flag such as `--yes` is enabled by `--yes` and disabled by `--no-yes` or `--skip-yes`, with `-` or `_` between words.
- A value after `=` or as the next argument overrides all three forms: `true`, `TRUE`, `t`, `T` enable; `false`, `FALSE`, `f`, `F` disable (`bay prune --yes false` asks). Any other value after `=` exits 2. The last form wins.

### Command overview

| Command          | Actions                                                                                                                                           |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bay dock`       | All `up` actions in `docs/spec/runtime.md` order except `containers`                                                                              |
| `bay run`        | `bay dock`, then `containers` up                                                                                                                  |
| `bay reset`      | `bay undock` keeping the worktree, then `bay dock` on it. With `--keep-volumes`: `files`, `overrides`, state file, `network` up and `services` up |
| `bay start`      | `network` up, `services` up, `containers` up                                                                                                      |
| `bay stop`       | `docker compose stop` (containers stay)                                                                                                           |
| `bay undock`     | All `down` actions in reverse order: `containers`, `volumes`, `network`, `worktree`                                                               |
| `bay prune`      | `bay undock --remove-worktree` on clean merged worktrees (with `--yes`)                                                                           |
| `bay link`       | `network` up, `services` up                                                                                                                       |
| `bay ps`         | None, reads containers                                                                                                                            |
| `bay ls`         | None, reads worktrees and containers                                                                                                              |
| `bay switch`     | None, reads worktrees and prints the path of one                                                                                                  |
| `bay print-urls` | None, reads Compose files                                                                                                                         |
| `bay env`        | None, prints `docs/spec/runtime.md` variables                                                                                                     |
| `bay inspect`    | None, reads the state file, or on main the state files of every dock                                                                              |
| `bay exec`       | None, runs a command with `docs/spec/runtime.md` variables                                                                                        |
| `bay events`     | None, reads `docker events`                                                                                                                       |
| `bay init`       | None, reads `docker compose config` and writes a draft config                                                                                     |
| `bay version`    | None, prints the version                                                                                                                          |

### Shell completion

`bay completion <bash|zsh|fish|powershell>` prints the completion script. Hidden from `bay help`. Completion reads only git and the config, never Docker or the network.

| Completes                              | With                                                                   |
| -------------------------------------- | ---------------------------------------------------------------------- |
| A command                              | The 19 commands and their descriptions                                 |
| A branch or dock argument              | The branch and dock of main and of each docked worktree                |
| The argument of `bay switch`           | The same, followed by the branch of each undocked worktree             |
| The branch of `bay dock` and `bay run` | Local branches and `origin` branches                                   |
| `--inherit` and `--inherits`           | `<id>=<mode>` of each `ask` item (after the last `,` for `--inherits`) |
| `bay help`                             | The 19 commands                                                        |

Completion parses the line as `bay` executes it:

- A leading option (`bay --debug dock <TAB>`) runs `bay help`, so it completes command names, then nothing. Put options after the command (`bay dock --debug <TAB>`).
- A leading `--version` completes as `bay version`.
- A help flag (`-h`, `-?`, `--help`, `-D`) completes as `bay help`.
- A line `bay` would reject (unknown option, or `--` outside `bay exec`) completes nothing, never a branch or file.

## `bay dock <branch> [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--yes] [--dry-run]`

Creates the worktree and its Compose stack without starting containers.

### Mode flags

`bay dock`, `bay run` and `bay reset` share `--inherit` and `--inherits`:

- `--inherit` takes one `<id>=<mode>` and repeats.
- `--inherits` takes comma-separated `<id>=<mode>` entries and repeats. Both flags combine: `--inherit` entries apply first, then `--inherits`.
- Exit 2 on a duplicate item (`db is set twice: fresh in --inherit and share in --inherits`), an empty part (`db=fresh,,idp=fresh`), a missing `=`, an unknown id, or a disallowed mode.
- A service item in mode `share` takes a source dock: `<id>=share@<branch>` or `<id>=share@<dock>` (`docs/spec/ports.md`, "Services shared from a dock"). On a terminal, `ask` menus offer those docks too (`docs/spec/config.md`, "Answers for `ask`").

### Steps

1. Validate the config and locate main's Compose file (exit 2 on config error).
2. Validate the branch name with `git check-ref-format --branch` (exit 1). If another non-main worktree has the branch checked out, adopt it instead of running `git worktree add` (exit 1 if it already belongs to `bay` or has its own override or symlink). Otherwise exit 1 if `.worktrees/<BAY_PROJECT>` exists or main has the branch checked out.
3. Run `git fetch origin`.
4. Read main's `docker compose config` and resolve each `ask` item: flag, prompt, or default `mode`.
5. Pick the ref: local branch, else `origin/<branch>`, else a new branch from `origin/<base>`.
6. Exit 1 if the ref commits the override file. Exit 1 if main lacks a `share` volume (`docs/spec/config.md`, rule 5), then ensure main's `share` services run (`docs/spec/ports.md`).
7. Pick the lowest free dock from 1 and a collision-free port offset (`docs/spec/ports.md`).
8. Run all `up` actions except `containers`, with the `before` and `after` commands.
9. Print URLs (`bay print-urls` format).

### Failure and dry-run

- **Failure in step 8**: keeps the worktree for diagnosis and prints the cleanup command: `bay undock <branch> --remove-worktree --force`, or `bay undock <branch>` if adopted.
- **`--dry-run`**: runs steps 1 to 7 (`git fetch origin` included) and prints what step 8 would do, creating nothing and running no hook. The override preview has Compose read only tracked files of the ref, without resolving untracked env files. A fixed-name volume collision with main still exits 1.

## `bay run <branch> [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--yes] [--dry-run] [--wait | --no-wait]`

Runs `bay dock`, then `containers` up, and prints URLs after startup. Failure keeps the worktree and prints the cleanup command.

- `--wait` is on by default unless `containers.wait` is `false` (`docs/spec/config.md`); `--wait` overrides `containers.wait: false`.
- `--no-wait` (or `--skip-wait`) runs `docker compose up -d` without `--wait`, returning before healthchecks pass.
- Without `--wait`, `bay` cannot tell a one-shot exit 0 from a failed service, so it counts no containers and notes that it did not wait (`docs/spec/runtime.md`).
- Main's `share` services always start with `--wait` (`docs/spec/ports.md`).
- `bay dock` and `bay reset` start no worktree containers and reject `--wait` and `--no-wait`.
- **`--dry-run`**: appends `would run docker compose -p <BAY_PROJECT> up -d --wait`, or `up -d` when waiting is off.

## `bay reset [<branch> | <dock>] [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--keep-volumes] [--skip-hooks] [--force] [--yes] [--dry-run]`

Rebuilds a worktree's stack from the current config. Without `--keep-volumes`, it removes the worktree's containers and volumes and re-prompts every mode. With `--keep-volumes`, volumes stay and only non-destructive mode changes pass.

### Full reset (default)

1. Exit 1 on main, or while another dock shares an item from this worktree (the step 0 check of `bay undock`). `--force` turns that refusal and a failed `before.undock` hook into warnings, and removes containers by Compose project label if Compose cannot read the worktree.
2. Run the `bay dock` checks on the existing worktree, adopting it by path and skipping `git fetch origin` to keep the current commit: resolve modes from flags, prompt or `mode` (old state file modes are ignored, but an item staying in `share` keeps its recorded source unless `--inherit <id>=share` resets it to main), verify the override is not committed, check main's `share` volumes and services, and validate `files` pair targets. Any failure exits before removing anything.
3. Prompt `bay reset removes the containers of <branch> and its volumes <volumes>, then makes them again. Go on?` with `No, stop here` and `Yes, go on`, cursor on No, so Enter alone declines. `--yes` confirms. Non-TTY declines. Declining exits 1 with `nothing removed`.
4. Run the `bay undock` `down` actions except `worktree`, with `before.undock` and `after.undock` for the old modes: removes containers, volumes, network, state file and override. Files switching between `share` and `copy` are removed once the new mode finds its source. Files of newly added config items stay. The worktree and branch stay.
5. Run the remaining `bay dock` actions on the worktree, with `before` and `after` hooks for the new modes. Dock, port offset, project and `base` stay (even on a renamed branch or detached HEAD) unless a port in the new config collides, which assigns new ports.
6. Print URLs (`bay start` starts the containers).

- **Failure after step 4**: prints `bay dock <branch>`, or `git switch <branch> in <path>, then bay dock <branch>` on a detached HEAD, since the state file is gone.
- **`--skip-hooks`**: skips every `before` and `after` hook in steps 4 and 5; external registrations stay as they were. It negates `--hooks` (default on); `--no-hooks` does the same. Under `--dry-run`, each hook step prints `skip: --skip-hooks`.
- **`--dry-run`**: resolves modes, skips the step 3 prompt, prints the planned actions of steps 4 and 5, and changes nothing.

### Keep-volumes reset (`--keep-volumes`)

Copies no volume, runs no hook and starts no container (`bay start` applies the result). Containers stay up, so only an item leaving `fresh` triggers the shared-consumer refusal (overridable with `--force`).

1. Exit 1 on main.
2. Resolve modes: `--inherit` and `--inherits`, then the state file, then prompt or `mode` for new `ask` items, then `mode`. Removed items drop from the state file. An item keeping `share` from the state file keeps its source without re-walking the chain.
3. Exit 1 before writing anything if a change needs data or hooks: a volume moving to `copy` or `fresh`, a new `copy` volume, a file changing mode, an item whose new mode has `before` or `after` hooks, or a move needing `dock` or `undock` hooks. The error suggests `bay reset <branch>` without `--keep-volumes`. A volume may move to `share` or `skip`.
4. Exit 1 if main lacks a `share` volume (`docs/spec/config.md`, rule 5), then ensure main's `share` services run (`docs/spec/ports.md`).
5. Bring new `files`, rewrite dotenv files, the Compose override and the state file (keeping branch, dock, offset and base).
6. Run `network` up and `services` up. Services leaving `share` stay attached until `bay undock`.
7. Print URLs.

`--dry-run` runs steps 1 to 4 and prints what steps 5 and 6 would write.

## `bay start [<branch> | <dock>] [--wait | --no-wait]`

Connects shared services, starts the worktree's containers, then prints URLs.

- Exits 1 if main lacks a `share` volume (`docs/spec/config.md`, rule 5).
- Starts down `share` services in main or in their source dock without prompting, then runs `network` up, `services` up and `containers` up.
- A recorded source dock that is no longer docked or no longer runs the item `fresh` exits 1: `db shares from feat/api, which is no longer docked. Run bay reset with another source for db`.
- `--no-wait` and `containers.wait` work as in `bay run`.

## `bay stop [<branch> | <dock>]`

Runs `docker compose stop`, keeping containers, networks and volumes.

- On main: warns `the worktrees lose <services> of main until bay start in main dock` if any worktree shares those services.
- On a worktree: warns `<dock> loses <items> until bay start <branch>` for each dock sharing items from it, then stops anyway.

## `bay undock [<branch> | <dock>] [--remove-worktree | --keep-worktree] [--force] [--dry-run]`

Removes the stack's Docker resources, state file and Compose override, and the worktree and branch that `bay dock` created. What existed before `bay dock` stays: bay owns only what it made.

- The state file records `"owns": {"worktree": <bool>, "branch": <bool>}` and the hash of each file the cargo copied, as `"brought": {"<path>": "sha256:<hex>"}`.
- `bay reset` carries `owns` over and records `brought` again, keeping the hash of a copy it keeps.
- A state file without `owns` (older format) keeps the worktree and the branch.
- bay never deletes a branch the state file says `bay dock` did not create, under any flag, `bay prune` included.

| Before `bay dock <branch>`                  | `bay dock` creates                       | `bay undock <branch>` removes                                                          |
| ------------------------------------------- | ---------------------------------------- | -------------------------------------------------------------------------------------- |
| The branch exists nowhere                   | The worktree and the branch, from main   | The worktree, and the branch when `git branch -d` takes it                             |
| The branch exists only on `origin`          | The worktree and a local tracking branch | The worktree, and the local branch when `git branch -d` takes it                       |
| The branch exists locally, with no worktree | The worktree                             | The worktree. The branch stays: `[kept] branch <branch>: it was there before bay dock` |
| A worktree has the branch                   | Nothing: it adopts the worktree          | Nothing: the worktree and the branch stay                                              |

### Steps

0. Exit 1 if another dock records this dock as `from` for any item, with one line per consumer: `feat/mid shares db from this dock. Undock or reset it first, or pass --force`. Intermediate `via` docks do not block.
1. Exit 1 on main.
2. With `--remove-worktree`, exit 1 if the worktree holds uncommitted changes, listing the files: a changed tracked file, or an untracked file that is not as the cargo brought it.
   - bay's own, never work: an untracked file that still links to its source; a copy whose bytes match its hash in the state file, even if the file in main changed after the dock; a copy that holds what its source in main holds now.
   - Work: an untracked file the user edited, or made where main had none.
   - A state file with no hashes (older format) compares with main alone.
   - A worktree an earlier `bay undock` kept keeps its hashes in `bay-brought` next to where the state file was, for `--remove-worktree`.
   - Files git ignores are not work: `git worktree remove` takes them.
3. With `--remove-worktree`, exit 1 if there are commits since `base` that no remote has, listing them.
4. Run `before.undock` hooks (`docs/spec/config.md`). A failure exits 1 before removing anything.
5. Run `containers`, `volumes` and `network` down (source containers are disconnected from the network and keep running), then `after.undock` hooks (failures warn), then `worktree` down, which checks steps 2 and 3 again since hooks and containers may have written files. Then the branch:
   - A branch `bay dock` created goes with `git branch -D`, since step 3 found its commits on a remote.
   - Another branch goes with `git branch -d`. If it refuses, keep the branch, print the reason and `git branch -D`, and exit 0.
   - A branch the worktree was switched to after `bay dock` stays: `[kept] branch <branch>: bay dock created <created>, not it`. A detached HEAD has no branch to delete.
   - In both cases the branch `bay dock` created stays too, as it may hold work, with `kept branch <created>, which bay dock created: the worktree was on <branch>. Delete it with git branch -d <created>` (`a detached HEAD` in place of the branch).
6. On a worktree `bay dock` created, with neither flag, steps 2 and 3 do not exit: `worktree` down keeps a worktree with work, and its branch, and warns `<branch> keeps its worktree, which has uncommitted changes. Once that work is safe, run bay undock <branch> --remove-worktree` (or `commits on no remote`). When the branch would stay anyway, or HEAD is detached, the warning names `git worktree remove --force <path>` instead, because the kept worktree has no state file to say whose branch it was.

### Flags and edge cases

- **`--remove-worktree`**: removes the worktree and its branch whoever created them, after steps 2 and 3. The old name `--worktree` is still accepted and left out of `bay help`.
- **`--keep-worktree`**: keeps the worktree and its branch, even ones `bay dock` created. The old form `--no-worktree` is still accepted. With `--remove-worktree`, exits 2.
- **`--force`**:
  - turns step 0 into a warning: `feat/mid loses db. Run bay link feat/mid once this dock runs it again, or bay reset feat/mid`;
  - skips steps 2 and 3 under `--remove-worktree`, never step 1, and never step 6 (without `--remove-worktree`, a worktree with work stays);
  - turns `before.undock` failures, and Compose read errors that block hooks, into warnings;
  - uses `git branch -D`;
  - removes containers and networks by Compose project label if Compose cannot read the worktree.
- **`--dry-run`**: runs steps 0 to 3 and prints `dry run: nothing removed` plus the planned commands and removals of steps 4 and 5.
- **Shell inside the removed worktree**: when `bay undock` or `bay prune` removes the worktree the shell is in, the `bay shell-init` function `cd`s to main. Without it, bay warns `the shell is in the worktree bay removed. Run cd <main>`.
- **Leftover worktree (no state file)**: `bay ls` omits it without `--all` and `bay prune` skips it. `bay undock <branch> --remove-worktree` still removes it if it sits under `.worktrees/` with a branch checked out (steps 1 to 3, then worktree and branch only). Without `--remove-worktree` or without a branch it exits 1 with `no worktree for`. `bay dock` can re-adopt it.

## `bay prune [--yes]`

Removes clean worktrees whose branch is merged.

1. Run `git fetch --prune origin`.
2. Find clean worktrees whose branch is merged into `origin/<base>` (it needs its own upstream and a commit after `base`), or whose upstream is `[gone]` (squash merges: every changed file must match `origin/<base>`). A state file without `base` matches only `[gone]`. Exit 1 if the base cannot be read.
3. Exclude every candidate that another kept docked worktree shares an item from, logging `bay prune keeps <branch>: <dock> shares <items> from it` on stderr, until none remain. A consumer also being pruned does not block its source.
4. Without `--yes`, print the list. With `--yes`, run `bay undock --remove-worktree` on each: `undock` hooks run, the unpushed check is skipped, `git branch -D` is used. A branch the state file says `bay dock` did not create stays. Continue past individual failures and exit 1 if any failed.

## `bay ps [<branch> | <dock>] [--share]`

Lists the worktree's containers sorted by service: service, `<BAY_PROJECT>`, state and Docker status (with `, out of memory` appended on an OOM kill). Always exits 0.

- With no container, prints `<BAY_PROJECT> has no container`.
- `--share` appends shared containers: main's, then dock-shared ones under their source `<BAY_PROJECT>`. No-op on main. A missing or non-`fresh` source prints a warning naming `bay reset`.

## `bay print-urls [<branch> | <dock>]`

Prints `dock: <branch>, host: <BAY_HOST>` (`<branch> (main)` on main), a blank line, and one row per published TCP port: service (on its first port only), container port, `http://<BAY_HOST>:<port>`.

- Reads Compose files and dock state directly, so containers can be down.
- Omits `skip` services and services shared from main. Services shared from a dock print the source dock's URL: `http://<source BAY_HOST>:<source port>`.
- With no published TCP port, logs `<BAY_PROJECT> publishes no TCP port`.
- On a terminal without `NO_COLOR`: `dock:`, `host:` and each `:port` are gray, the branch (with ` (main)`) and the host are bold, each URL is blue. The URLs printed after `bay dock`, `bay run`, `bay start` and `bay reset` match. Off a terminal, no color.

## `bay link [<branch> | <dock>]`

Reconnects shared services to a worktree's network, such as after a container is recreated in main or a source dock.

- Exits 1 on main, or if a recorded source dock no longer serves the item (the `bay start` error).
- Starts down `share` services in main or their source dock without prompting, then runs `network` up and `services` up. Already-connected containers are not an error.
- Without `share` services, logs `network create` and `cargo connect services` as skipped (`isolated`) and exits 0.

## `bay env [<branch> | <dock>] [--export]`

Prints the `docs/spec/runtime.md` variables as `VAR=value`, or with `--export` as `export` lines for `eval "$(bay env --export)"`.

- On a terminal without `NO_COLOR`, each `VAR` in `VAR=value` is blue.
- `--export` never carries color, since `eval` reads it.

## `bay inspect [<branch> | <dock>] [--json]`

Prints the state of a docked worktree from its state file, or of main, without calling Docker or Compose.

### Output

- **Summary table**: aligned `branch`, `dock`, `offset` (`none, the ports follow the dock` for legacy state files without offsets), `project`, `host`, `path`, `base` (`-` if absent) and `state`. `path` and `state` use `~` for home.
- **Items table**, after a blank line when items exist: `ITEM`, `MODE`, and `FROM` for `share` items (`main` or the source branch, plus `via <branch>, ...` for intermediate docks), in state file order.
- **`--json`**: prints the raw state file from disk (legacy `slot` included) with a trailing newline.
- **Main** (`bay inspect 0`, or its branch, such as `bay inspect main`) has no state file:
  - The summary table shows its branch, `dock` `0 (main)`, `offset` `none`, `project`, `host`, `path`, `base` `-` and `state` `-`.
  - In place of the items table, `ITEM` and `SHARED WITH`: each item a dock shares straight from main, in the order the docks list it, with those docks. Items shared from another dock are left out. With none, no table.
  - `--json` prints an object of `branch`, `dock`, `project`, `host`, `path` and `shared` (item to list of docks, items sorted by name).

### Errors

- A broken state file counts as not found, as in every command; `bay ls` reports the error.
- An undocked worktree exits 1 with `<branch> has no state file. Run bay dock <branch> to dock it`.

## `bay exec [<branch> | <dock>] -- <command>`

Replaces the `bay` process with `<command>`, run from the worktree root with the `docs/spec/runtime.md` variables.

- In a worktree, variables its root `.env` sets are stripped from the environment (`docs/spec/runtime.md`, "The `.env` of a worktree beats the shell").
- No `--` exits 2 with `exec needs -- before the command`.
- Nothing after `--` exits 2 with `exec needs a command after --`.
- A file with no `#!` line runs with `/bin/sh`, as `execvp` does.
- A command that cannot start exits 1 with `<command>: <reason> - <program>`, such as `nope: No such file or directory - nope`.

## `bay events [<branch> | <dock>] [--since <time>] [--until <time>]`

Streams Docker events of the worktree's containers, volumes and networks, one line per event: local time, type, action, name, and `exit <code>` or `signal <n>` when present.

- **Scope**: containers match by the `com.docker.compose.project` label; volumes and networks by the `<BAY_PROJECT>_` prefix, so volumes with a custom `name:` are left out. Healthcheck `exec_*` events are filtered out.
- **Time window**: `--since` and `--until` pass through to `docker events` (date or duration). Without `--until`, streams until Ctrl-C (exit 130) or closed output. An empty `--since=` or `--until=` exits 2.
- Docker keeps only recent events and does not report who triggered them, so `--since` cannot reach far back.

## `bay ls [--volumes] [--modes] [--path] [--containers] [--all]`

Lists main and each docked worktree from `git worktree list`, ordered by dock: dock, branch, `<BAY_HOST>` and running/total containers.

### Flags

| Flag           | Adds                                                                                         |
| -------------- | -------------------------------------------------------------------------------------------- |
| `--volumes`    | Volume sizes (off by default because `docker system df -v` is slow)                          |
| `--modes`      | Mode of each cargo item                                                                      |
| `--path`       | Worktree path with `~` for home                                                              |
| `--containers` | Per-service container rows with state/exit code (omitted for undocked worktrees)             |
| `--all`        | Undocked worktrees (no state file), sorted by branch after docked ones, with `-` for missing |

### Formatting and warnings

- **Current worktree**: prefixed with `*` (green on a terminal); every other row starts with two spaces.
- **Detached HEAD**: undocked shows `(detached <7-char commit>) <folder>`, sorted by folder after undocked worktrees on a branch; docked shows `<branch> (detached <7-char commit>)`.
- **Sharing columns**, shown only when at least one docked worktree shares from or through another dock:
  - `SHARES FROM`: `<item> ← <dock> via <dock>` (or `<item> ← main via <dock>`). A missing source shows its branch instead of its dock number.
  - `SHARED BY`: count of consumers (`1 dock`, `2 docks`).
- **Skipped worktrees**: prunable worktrees and broken state files are skipped, broken ones with a warning.
- **Orphan stack**: with or without `--all`, an undocked worktree on a branch (not renamed or detached) whose expected Compose project has containers not owned by another dock warns `bay: <branch> runs <project> but has no state file. Run bay dock <branch> to adopt it, or docker compose -p <project> down -v to remove it`.

## `bay switch [<branch> | <dock>] [--all]`

Prints the absolute path of a worktree on stdout, and nothing else, for `bay shell-init` to `cd` into. Reads only git and state files, never config, Docker or the network.

| Call                              | Behavior                                                                                                                                                                     |
| --------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bay switch <branch>` or `<dock>` | Prints that worktree's path (`bay switch 0` is main). Exits 1 if not found. `--all` has no effect                                                                            |
| `bay switch` on a terminal        | Interactive menu of main and docked worktrees (by dock, showing dock, branch, `~` path; cursor on current worktree). Prints picked path. Ctrl-C prints nothing and exits 130 |
| `bay switch --all` on a terminal  | Same menu, adding undocked worktrees sorted by branch with `-` for dock                                                                                                      |
| `bay switch` with non-TTY stdin   | Exits 2: `bay switch needs a branch or a dock when stdin is not a terminal`                                                                                                  |

- The menu draws on stderr, so shell capture reads only stdout.
- When stdout is a terminal (no shell wrapper capturing it), prints on stderr `bay switch prints the path. Run eval "$(bay shell-init zsh)" in your shell rc to cd there`, adapted for `bash` or `bay shell-init fish | source`.

## `bay shell-init <bash|zsh|fish>`

Prints a `bay` shell function for `eval "$(bay shell-init zsh)"` or `bay shell-init fish | source`. Hidden from `bay help`.

- Intercepts `bay switch` only when `switch` is the first argument (`bay --debug switch 1` skips `cd`): runs `command bay`, and `cd`s into the output when the exit code is 0 and stdout is a directory.
- Intercepts `bay undock` and `bay prune` the same way: asks `bay switch 0` for main's path first, runs `command bay` with `BAY_SHELL_INIT=1` when it got one, and `cd`s there if the current directory is gone afterwards. Keeps the exit code. Without main's path, bay prints its own hint.
- Passes non-directory output (such as `bay switch --help`) and every other command straight through.
- An unknown shell exits 2.

## `bay init [--global] [--dry-run]`

Writes a draft config, `.bay.yaml` in main or `~/.config/bay/<repo>.yaml` with `--global`, before any config exists.

### Steps

1. Exit 1 if any config from `docs/spec/config.md` ("Where bay looks for the config") exists: `a config exists already: <path>. bay init writes only the first one`.
2. Read `docker compose config` in main. Exit 1 if its project name is not a valid DNS label (such as `my_shop`: set `name:` in the Compose file first).
3. Write the draft and print `wrote <path>: <n> services and <n> volumes in mode fresh. Set the mode of each one, then run bay dock <branch>`. With `--dry-run`, print the draft to stdout and write nothing.

### Draft contents

| Key        | Value                                                                                                                                     |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| first line | `# yaml-language-server: $schema=<URL of schema/v1/config.json>`                                                                          |
| `version`  | `1`                                                                                                                                       |
| `project`  | Main's Compose project name                                                                                                               |
| `base`     | Branch of `origin/HEAD` (omitted if git cannot read it)                                                                                   |
| `cargo`    | One `services` entry per service and one `volumes` entry per named volume, all `mode: fresh`, with comments. No `files`, `before`/`after` |

- Item ids default to the service or volume name; `name` is written only when it differs from the id.
- A volume id that collides with a service's `BAY_INHERIT_` variable gets `_volume` (`redis_volume` with `name: redis`); a colliding service id gets `_service`.
- Volumes with a fixed `name:` (such as external volumes) are left out and listed in a comment.
- Every item starts `fresh`, the heaviest stack; switch shareable items to `share` before the first `bay dock`.

## `bay help [<command>]`, `bay --help`, `bay`

With no command, prints two command groups in the order of `specs()` in `internal/cli/commands.go`, then `Options` and `Usage`. `bay help` and `bay --help` print to stdout and exit 0; bare `bay` prints to stderr and exits 2.

| Group             | Commands                                                                                                                                                                         |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Bay commands`    | What `bay` does on its own, and what it reads back: `init`, `dock`, `undock`, `run`, `reset`, `prune`, `link`, `ls`, `switch`, `env`, `print-urls`, `inspect`, `version`, `help` |
| `Engine commands` | What runs the containers of one worktree, or a command beside them: `start`, `stop`, `ps`, `events`, `exec`                                                                      |

- Descriptions longer than the terminal width are truncated with `...`.
- `bay help <command>` prints that command's usage, options and description.
- Commands match only by exact name or method name (`print_urls`), never by prefix or empty string. An unknown name prints `Could not find command "<name>".`, with `Did you mean?` suggestions if any, and exits 2.

## `bay version`, `bay --version`

Prints `<release>+<commit>`, such as `v0.1.0+4f0782a`, and exits 0, inside a repo or not. `<release>` defaults to `v0.0.0`. `<commit>` is the short build commit, with `-dirty` for uncommitted flake builds, or left out if unknown.
