# Commands

This file defines every `bay` command, its flags, exit codes and `--dry-run` behavior.

## Common CLI behavior

### Target resolution

Commands that target a worktree accept a branch, `BAY_NAME` or dock number, defaulting to the current directory's worktree.

- A dock number is digits with no leading zero (`0` is main; `01` is a branch).
- A number with no worktree on that dock falls back to the docked worktree whose branch has that name, if any.
- If a dock and a worktree with that branch both exist and refer to different worktrees, `bay` exits 2 (run the command from inside the worktree instead).

### Exit codes

| Code  | Meaning                       |
| ----- | ----------------------------- |
| `0`   | Success                       |
| `1`   | Operational error             |
| `2`   | Wrong usage or invalid config |
| `130` | Interrupted (Ctrl-C)          |

### Global flags and boolean syntax

- Every command accepts `--verbose`, `--quiet` and `--debug` (`docs/spec/runtime.md`).
- Any argument before `--` that is not valid UTF-8 is wrong usage (exit 2).
- A boolean flag like `--yes` is enabled by `--yes` and disabled by `--no-yes` or `--skip-yes` (accepting `-` or `_` between words).
- A value after `=` or as the next argument overrides all three forms: `true`, `TRUE`, `t` or `T` enable it; `false`, `FALSE`, `f` or `F` disable it (so `bay prune --yes false` asks). Any other value after `=` is wrong usage (exit 2). The last form wins.

### Command overview

| Command          | Actions                                                                                                                                           |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bay dock`       | All `up` actions in `docs/spec/runtime.md` order except `containers`                                                                              |
| `bay run`        | `bay dock`, then `containers` up                                                                                                                  |
| `bay reset`      | `bay undock` keeping the worktree, then `bay dock` on it. With `--keep-volumes`: `files`, `overrides`, state file, `network` up and `services` up |
| `bay start`      | `network` up, `services` up, `containers` up                                                                                                      |
| `bay stop`       | `docker compose stop` (containers stay)                                                                                                           |
| `bay undock`     | All `down` actions in reverse order: `containers`, `volumes`, `network`, `worktree`                                                               |
| `bay prune`      | Runs `bay undock --remove-worktree` on clean merged worktrees (with `--yes`)                                                                      |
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

`bay completion <bash|zsh|fish|powershell>` prints the shell completion script. It is hidden from `bay help`. Completion reads git and the config only, so it never waits on Docker or the network.

| Completes                              | With                                                                   |
| -------------------------------------- | ---------------------------------------------------------------------- |
| A command                              | The 19 commands and their descriptions                                 |
| A branch or dock argument              | The branch and dock of main and of each docked worktree                |
| The argument of `bay switch`           | The same, followed by the branch of each undocked worktree             |
| The branch of `bay dock` and `bay run` | Local branches and `origin` branches                                   |
| `--inherit` and `--inherits`           | `<id>=<mode>` of each `ask` item (after the last `,` for `--inherits`) |
| `bay help`                             | The 19 commands                                                        |

Completion parses the line the same way `bay` executes it:

- A leading option (such as `bay --debug dock <TAB>`) runs `bay help`, so it completes command names, then nothing. Put options after the command (`bay dock --debug <TAB>`).
- Leading `--version` completes as `bay version`.
- A help flag (`-h`, `-?`, `--help`, `-D`) completes as `bay help`.
- A line `bay` would reject (unknown option, or `--` outside `bay exec`) completes nothing, never a branch or file.

## `bay dock <branch> [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--yes] [--dry-run]`

Creates the worktree and its Compose stack without starting containers.

### Mode flags

`bay dock`, `bay run` and `bay reset` share `--inherit` and `--inherits`:

- `--inherit` takes one `<id>=<mode>` and repeats.
- `--inherits` takes comma-separated `<id>=<mode>` entries and also repeats. Both flags can be combined (`--inherit` entries apply first, then `--inherits`).
- Exit 2 on duplicate item (`db is set twice: fresh in --inherit and share in --inherits`), empty part (`db=fresh,,idp=fresh`), missing `=`, unknown id, or disallowed mode.
- A service item in mode `share` accepts a source dock (`<id>=share@<branch>` or `<id>=share@<dock>`): see `docs/spec/ports.md`, "Services shared from a dock". On a terminal, interactive `ask` menus offer those docks too (`docs/spec/config.md`, "Answers for `ask`").

### Steps

1. Validate config and locate main's Compose file (exit 2 on config error).
2. Validate branch name (`git check-ref-format --branch`, exit 1 on failure). If another non-main worktree already has the branch checked out, adopt it instead of running `git worktree add` (exit 1 if it already belongs to `bay` or has its own override/symlink). Otherwise exit 1 if `.worktrees/<BAY_PROJECT>` exists or main has the branch checked out.
3. Run `git fetch origin`.
4. Read main's `docker compose config` and resolve each `ask` item (flag, prompt, or default `mode`).
5. Pick the ref: local branch, else `origin/<branch>`, else new branch from `origin/<base>`.
6. Exit 1 if the ref commits the override file. Exit 1 if main lacks a `share` volume (`docs/spec/config.md`, rule 5), then ensure main's `share` services are running (`docs/spec/ports.md`).
7. Pick the lowest free dock from 1 and a collision-free port offset (`docs/spec/ports.md`).
8. Run all `up` actions except `containers`, including `before` and `after` commands.
9. Print URLs (`bay print-urls` format).

### Failure and dry-run

- **Failure in step 8**: keeps the worktree for diagnosis and prints the cleanup command (`bay undock <branch> --remove-worktree --force`, or `bay undock <branch>` if adopted).
- **`--dry-run`**: runs steps 1 to 7 (including `git fetch origin`) and prints what step 8 would do without creating anything or running hooks. To preview the override, Compose reads only tracked files of the ref without resolving untracked env files. Still exits 1 on a fixed-name volume collision with main.

## `bay run <branch> [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--yes] [--dry-run] [--wait | --no-wait]`

Runs `bay dock`, then `containers` up, printing URLs after startup. Failure keeps the worktree and prints the cleanup command.

- **`--wait` / `--no-wait`**: `--wait` is on by default unless `containers.wait` is `false` (`docs/spec/config.md`). `--no-wait` (or `--skip-wait`) runs `docker compose up -d` without `--wait`, returning before healthchecks pass; `--wait` overrides `containers.wait: false`.
- **Without `--wait`**: `bay` cannot distinguish one-shot exit 0 from failed services, so it counts no containers and notes that it did not wait (`docs/spec/runtime.md`). Main's `share` services always start with `--wait` (`docs/spec/ports.md`). `bay dock` and `bay reset` do not start worktree containers and do not accept `--wait`/`--no-wait`.
- **`--dry-run`**: appends `would run docker compose -p <BAY_PROJECT> up -d --wait`, or `up -d` without `--wait` when waiting is disabled.

## `bay reset [<branch> | <dock>] [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--keep-volumes] [--skip-hooks] [--force] [--yes] [--dry-run]`

Rebuilds a worktree's stack from the current config. Without `--keep-volumes`, it removes the worktree's containers and volumes and re-prompts every mode. With `--keep-volumes`, volumes stay and only non-destructive mode changes are allowed.

### Full reset (default)

1. Exit 1 on main, or while another dock shares an item from this worktree (same check as `bay undock`). `--force` turns that refusal into a warning, turns a failed `before.undock` hook into a warning, and falls back to removing containers by Compose project label if Compose cannot read the worktree.
2. Run `bay dock` checks against the existing worktree (adopting by path, skipping `git fetch origin` to keep the current commit): resolve modes from flags, prompt or `mode` (ignoring old state file modes, though an item staying in `share` keeps its recorded source unless `--inherit <id>=share` resets it to main), verify the override is not committed, check main's `share` volumes and services, and validate `files` pair targets. Any failure exits before removing anything.
3. Prompt `bay reset removes the containers of <branch> and its volumes <volumes>, then makes them again. Go on?`, with `No, stop here` and `Yes, go on` and the cursor on No, so Enter alone declines. `--yes` confirms; non-TTY declines; declining exits 1 with `nothing removed`.
4. Run `bay undock` `down` actions except `worktree`, running `before.undock` and `after.undock` for the old modes: removes containers, volumes, network, state file and override. Files switching between `share` and `copy` are removed when the new mode finds its source; files for newly added config items stay. The worktree and branch stay.
5. Run the remaining `bay dock` actions on the worktree. Dock, port offset, project and `base` are preserved (even on a renamed branch or detached HEAD), unless a port in the new config collides, in which case new ports are assigned. Runs `before` and `after` hooks for the new modes.
6. Print URLs (`bay start` starts the containers).

Notes for full reset:

- **Failure after step 4**: prints `bay dock <branch>` (or `git switch <branch> in <path>, then bay dock <branch>` on a detached HEAD) since the state file was already removed.
- **`--skip-hooks`**: skips all `before` and `after` hooks in steps 4 and 5 (external registrations stay as they were). Negation of `--hooks` (default on); `--no-hooks` does the same. Under `--dry-run`, each hook step prints `skip: --skip-hooks`.
- **`--dry-run`**: resolves modes, skips the step 3 confirmation, prints planned actions for steps 4 and 5, and changes nothing.

### Keep-volumes reset (`--keep-volumes`)

Copies no volumes, runs no hooks and starts no containers (`bay start` applies the result). Because containers stay up, only an item leaving `fresh` triggers the shared-consumer refusal (overridable with `--force`).

1. Exit 1 on main.
2. Resolve modes: `--inherit`/`--inherits`, then state file, then prompt or `mode` for new `ask` items, then `mode`. Removed items drop from the state file. An item keeping `share` from the state file keeps its source without re-walking the chain.
3. Exit 1 before writing anything if a change requires data or hooks: a volume moving to `copy`/`fresh`, a new `copy` volume, a file changing mode, an item whose new mode has `before`/`after` hooks, or an item move requiring `dock`/`undock` hooks (suggesting `bay reset <branch>` without `--keep-volumes`). Moving a volume to `share` or `skip` is allowed.
4. Exit 1 if main lacks a `share` volume (`docs/spec/config.md`, rule 5), then ensure main's `share` services are running (`docs/spec/ports.md`).
5. Bring new `files`, rewrite dotenv files, Compose override and state file (preserving branch, dock, offset and base).
6. Run `network` up and `services` up (services leaving `share` stay attached until `bay undock`).
7. Print URLs.

`--dry-run` runs steps 1 to 4 and prints what steps 5 and 6 would write.

## `bay start [<branch> | <dock>] [--wait | --no-wait]`

Connects shared services and starts the worktree's containers, then prints URLs.

- Exits 1 if main lacks a `share` volume (`docs/spec/config.md`, rule 5).
- Starts down `share` services in main or in their source dock without prompting, then runs `network` up, `services` up and `containers` up.
- If a recorded source dock is no longer docked or no longer runs the item `fresh`, exits 1: `db shares from feat/api, which is no longer docked. Run bay reset with another source for db`.
- `--no-wait` and `containers.wait` work as in `bay run`.

## `bay stop [<branch> | <dock>]`

Runs `docker compose stop`, keeping containers, networks and volumes.

- On main: warns `the worktrees lose <services> of main until bay start in main dock` if any worktree shares those services.
- On a worktree: warns `<dock> loses <items> until bay start <branch>` for each dock sharing items from it, then stops anyway (`bay start` restores them).

## `bay undock [<branch> | <dock>] [--remove-worktree | --keep-worktree] [--force] [--dry-run]`

Removes the stack's Docker resources, state file and Compose override. It also removes the worktree and the branch that `bay dock` created, and keeps what was there before: bay steps into a worktree that exists and out of it cleanly, and a worktree it made is its own to remove.

The state file records what `bay dock` created, as `"owns": {"worktree": <bool>, "branch": <bool>}`, and the hash of each file the cargo copied, as `"brought": {"<path>": "sha256:<hex>"}`. `bay reset` carries `owns` over and records `brought` again, keeping the hash of a copy it keeps. A state file without `owns`, from before it existed, keeps the worktree and the branch. bay never deletes a branch the state file says `bay dock` did not create, under any flag and in `bay prune` too.

| Before `bay dock <branch>`                  | `bay dock` creates                       | `bay undock <branch>` removes                                                          |
| ------------------------------------------- | ---------------------------------------- | -------------------------------------------------------------------------------------- |
| The branch exists nowhere                   | The worktree and the branch, from main   | The worktree, and the branch when `git branch -d` takes it                             |
| The branch exists only on `origin`          | The worktree and a local tracking branch | The worktree, and the local branch when `git branch -d` takes it                       |
| The branch exists locally, with no worktree | The worktree                             | The worktree. The branch stays: `[kept] branch <branch>: it was there before bay dock` |
| A worktree has the branch                   | Nothing: it adopts the worktree          | Nothing: the worktree and the branch stay                                              |

### Steps

0. Exit 1 if another dock records this dock as `from` for any item, printing one line per consumer: `feat/mid shares db from this dock. Undock or reset it first, or pass --force`. (Intermediate `via` docks do not block.)
1. Exit 1 on main.
2. With `--remove-worktree`, exit 1 if the worktree holds uncommitted changes (listing files): a tracked file that changed, or an untracked file that is not as the cargo brought it. An untracked file that still links to its source, or a copy whose bytes match the hash the state file records for it, is bay's own, even when the file in main changed after the dock. One the user edited, or made where main had none, is work. A copy that holds what its source in main holds now is bay's too. A state file with no hashes, from before them, compares with main alone. A worktree an earlier `bay undock` kept keeps its hashes in `bay-brought` next to where the state file was, for `--remove-worktree`. Files git ignores are no work: `git worktree remove` takes them.
3. With `--remove-worktree`, exit 1 if commits since `base` that no remote has exist (listing commits).
4. Run `before.undock` hooks (`docs/spec/config.md`). Failure exits 1 before removing anything.
5. Run `containers`, `volumes` and `network` down (disconnecting source containers from the network and leaving them running), then `after.undock` hooks (failures warn), then `worktree` down, which checks steps 2 and 3 again, since the hooks and the containers may have written files. A branch `bay dock` created goes with `git branch -D`, since step 3 found its commits on a remote. Another branch goes with `git branch -d`: if it refuses, keep the branch, print the reason and `git branch -D`, and exit 0. A branch the worktree was switched to after `bay dock` stays (`[kept] branch <branch>: bay dock created <created>, not it`), and a detached HEAD has no branch to delete. The branch `bay dock` created stays too, as it may hold work, with a warning: `kept branch <created>, which bay dock created: the worktree was on <branch>. Delete it with git branch -d <created>` (`a detached HEAD` in place of the branch).
6. On a worktree that `bay dock` created, without either flag, steps 2 and 3 do not exit: `worktree` down keeps a worktree with work, and its branch, and warns `<branch> keeps its worktree, which has uncommitted changes. Once that work is safe, run bay undock <branch> --remove-worktree` (or `commits on no remote`). When the branch would stay anyway, or HEAD is detached, the warning names `git worktree remove --force <path>` instead: the kept worktree has no state file, so a later `bay undock` no longer knows whose branch it was.

### Flags and edge cases

- **`--remove-worktree`**: removes the worktree and its branch whoever created them, after steps 2 and 3. `--worktree` is its old name, still taken and left out of `bay help`.
- **`--keep-worktree`**: keeps the worktree and its branch, even ones `bay dock` created. `--no-worktree` is its old form. Given with `--remove-worktree`, exits 2.
- **`--force`**: turns step 0 into a warning (`feat/mid loses db. Run bay link feat/mid once this dock runs it again, or bay reset feat/mid`), skips steps 2 and 3 under `--remove-worktree` (never step 1, and never step 6: without `--remove-worktree`, a worktree with work stays), turns `before.undock` failures or Compose read errors blocking hooks into warnings, uses `git branch -D`, and falls back to removing containers and networks by Compose project label if Compose cannot read the worktree.
- **`--dry-run`**: runs steps 0 to 3 and prints `dry run: nothing removed` plus planned commands and removals for steps 4 and 5.
- **Run from inside the worktree**: when `bay undock` or `bay prune` removes the worktree the shell is in, the function of `bay shell-init` `cd`s to main. Without it, bay warns `the shell is in the worktree bay removed. Run cd <main>`.
- **Leftover worktree (no state file)**: `bay ls` omits it without `--all` and `bay prune` skips it. `bay undock <branch> --remove-worktree` still removes it if it sits under `.worktrees/` with a branch checked out (steps 1 to 3, then worktree and branch only); without `--remove-worktree` or a branch it exits 1 with `no worktree for`. `bay dock` can re-adopt it.

## `bay prune [--yes]`

Removes clean worktrees whose branch is merged.

1. Run `git fetch --prune origin`.
2. Find clean worktrees whose branch is merged into `origin/<base>` (requiring its own upstream and a commit after `base`) or whose upstream is `[gone]` (for squash merges, requiring every changed file to match `origin/<base>`). A state file without `base` matches only `[gone]`. Exit 1 if the base cannot be read.
3. Exclude any candidate that another kept docked worktree shares an item from, logging `bay prune keeps <branch>: <dock> shares <items> from it` on stderr, repeating until none remain. A consumer also being pruned does not block its source.
4. Without `--yes`, print the list. With `--yes`, run `bay undock --remove-worktree` on each (running `undock` hooks, skipping the unpushed check, using `git branch -D`). A branch the state file says `bay dock` did not create stays. Continue past individual failures and exit 1 if any failed.

## `bay ps [<branch> | <dock>] [--share]`

Lists containers of the worktree, sorted by service: service, `<BAY_PROJECT>`, state and Docker status (appending `, out of memory` on OOM kill). Always exits 0.

- Prints `<BAY_PROJECT> has no container` when empty.
- `--share` appends shared containers: main's, then any dock-shared containers under their source `<BAY_PROJECT>` (no-op on main). A missing or non-`fresh` source prints a warning mentioning `bay reset`.

## `bay print-urls [<branch> | <dock>]`

Prints `dock: <branch>, host: <BAY_HOST>` (`<branch> (main)` on main), a blank line, and one row per published TCP port (service on its first port only, container port, `http://<BAY_HOST>:<port>`).

- Reads Compose files and dock state directly, so containers can be down.
- Omits `skip` services and services shared from main; services shared from a dock print using the source dock's URL (`http://<source BAY_HOST>:<source port>`).
- On a terminal without `NO_COLOR`, `dock:`, `host:` and each `:port` are gray, the branch (with ` (main)`) and the host are bold, and each URL is blue (matching the URLs printed after `bay dock`, `bay run`, `bay start` and `bay reset`). Off a terminal, output carries no color.

## `bay link [<branch> | <dock>]`

Reconnects shared services to a worktree's network (for example after a container recreate in main or a source dock).

- Exits 1 on main, or if a recorded source dock no longer serves the item (same error as `bay start`).
- Starts down `share` services in main or their source dock without prompting, then runs `network` up and `services` up (already-connected containers are not an error).
- Without `share` services, logs `network create` and `cargo connect services` as skipped (`isolated`) and exits 0.

## `bay env [<branch> | <dock>] [--export]`

Prints `docs/spec/runtime.md` variables as `VAR=value`, or as `export` lines for `eval "$(bay env --export)"` with `--export`. On a terminal without `NO_COLOR`, each `VAR` in `VAR=value` is blue; `--export` never carries color since `eval` reads it.

## `bay inspect [<branch> | <dock>] [--json]`

Prints the state of a docked worktree from its state file, or of main, without calling Docker or Compose.

### Output

- **Summary table**: aligned `branch`, `dock`, `offset` (`none, the ports follow the dock` for legacy state files without offsets), `project`, `host`, `path`, `base` (`-` if absent) and `state` (`path` and `state` use `~` for home).
- **Items table** (when items exist, after a blank line): `ITEM`, `MODE`, and `FROM` for `share` items (`main` or source branch, plus `via <branch>, ...` for intermediate docks), in state file order.
- **`--json`**: prints the raw state file from disk (including legacy `slot`) with a trailing newline.
- **Main** (`bay inspect 0`, or the branch of main, such as `bay inspect main`): main has no state file. The summary table shows its branch, `dock` `0 (main)`, `offset` `none`, `project`, `host`, `path`, `base` `-` and `state` `-`. In place of the items table, `ITEM` and `SHARED WITH`: each item a dock shares straight from main, in the order the docks list it, with those docks. An item a dock shares from another dock is left out. With none, the table is left out. `--json` prints an object of `branch`, `dock`, `project`, `host`, `path` and `shared` (item to list of docks, items sorted by name).

### Errors

- Broken state file: treated as not found (same as every command; `bay ls` reports the error).
- Undocked worktree: exits 1 with `<branch> has no state file. Run bay dock <branch> to dock it`.

## `bay exec [<branch> | <dock>] -- <command>`

Replaces the `bay` process with `<command>` run from the worktree root with `docs/spec/runtime.md` variables. In a worktree, variables set by its root `.env` are stripped from the environment (`docs/spec/runtime.md`, "The `.env` of a worktree beats the shell").

## `bay events [<branch> | <dock>] [--since <time>] [--until <time>]`

Streams Docker events for the worktree's containers, volumes and networks, one line per event: local time, type, action, name, and `exit <code>` or `signal <n>` when present.

- **Scope**: containers match by `com.docker.compose.project` label; volumes and networks match by `<BAY_PROJECT>_` prefix (volumes with a custom `name:` are excluded). Healthcheck `exec_*` events are filtered out.
- **Time window**: `--since` and `--until` pass through to `docker events` (date or duration). Without `--until`, streams until Ctrl-C (exit 130) or closed output. Empty `--since=` or `--until=` exits 2.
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

- **Current worktree**: prefixed with `*` (green on a terminal); all other rows start with two spaces.
- **Detached HEAD**: undocked shows `(detached <7-char commit>) <folder>` (sorted after branched undocked worktrees, by folder); docked shows `<branch> (detached <7-char commit>)`.
- **Sharing columns**: shown only when at least one docked worktree shares from or through another dock:
  - `SHARES FROM`: `<item> ← <dock> via <dock>` (or `<item> ← main via <dock>`). A missing source shows its branch instead of dock number.
  - `SHARED BY`: count of consumers (`1 dock`, `2 docks`).
- **Skipped and orphan warnings**: prunable worktrees and broken state files are skipped (broken ones with a warning). With or without `--all`, an undocked worktree whose expected Compose project has containers (not owned by another dock) warns: `bay: <branch> runs <project> but has no state file. Run bay dock <branch> to adopt it, or docker compose -p <project> down -v to remove it` (only when on a branch, not renamed/detached).

## `bay switch [<branch> | <dock>] [--all]`

Prints the absolute path of a worktree on stdout (and nothing else) for `bay shell-init` to `cd` into. Reads only git and state files, never config, Docker or the network.

| Call                              | Behavior                                                                                                                                                                     |
| --------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bay switch <branch>` or `<dock>` | Prints that worktree's path (`bay switch 0` is main). Exits 1 if not found. `--all` has no effect                                                                            |
| `bay switch` on a terminal        | Interactive menu of main and docked worktrees (by dock, showing dock, branch, `~` path; cursor on current worktree). Prints picked path. Ctrl-C prints nothing and exits 130 |
| `bay switch --all` on a terminal  | Same menu, adding undocked worktrees sorted by branch with `-` for dock                                                                                                      |
| `bay switch` with non-TTY stdin   | Exits 2: `bay switch needs a branch or a dock when stdin is not a terminal`                                                                                                  |

The interactive menu draws on stderr so shell capture reads only stdout. When stdout is a terminal (no shell wrapper capturing it), `bay switch` prints a hint on stderr: `bay switch prints the path. Run eval "$(bay shell-init zsh)" in your shell rc to cd there` (adapting for `bash` or `bay shell-init fish | source`).

## `bay shell-init <bash|zsh|fish>`

Prints a `bay` shell function for `eval "$(bay shell-init zsh)"` (or `bay shell-init fish | source`). Hidden from `bay help`.

- Intercepts `bay switch` (when `switch` is the first argument, so `bay --debug switch 1` skips `cd`), runs `command bay`, and `cd`s into the output when exit code is 0 and stdout is a directory.
- Intercepts `bay undock` and `bay prune` the same way: asks `bay switch 0` for the path of main first, runs `command bay` with `BAY_SHELL_INIT=1` when it got one, and when the current directory is gone after it, `cd`s there. Keeps the exit code. Without a path of main, bay prints its own hint.
- Passes non-directory output (such as `bay switch --help`) and all other commands straight through.
- Unknown shell exits 2.

## `bay init [--global] [--dry-run]`

Generates a draft config (`.bay.yaml` in main, or `~/.config/bay/<repo>.yaml` with `--global`) before any config exists.

### Steps

1. Exit 1 if any config from `docs/spec/config.md` ("Where bay looks for the config") already exists: `a config exists already: <path>. bay init writes only the first one`.
2. Read `docker compose config` in main. Exit 1 if its project name is not a valid DNS label (such as `my_shop`: set `name:` in the Compose file first).
3. Write the draft and print `wrote <path>: <n> services and <n> volumes in mode fresh. Set the mode of each one, then run bay dock <branch>`. With `--dry-run`, print the draft to stdout without writing.

### Draft contents

| Key        | Value                                                                                                                                     |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------- |
| first line | `# yaml-language-server: $schema=<URL of schema/v1/config.json>`                                                                          |
| `version`  | `1`                                                                                                                                       |
| `project`  | Main's Compose project name                                                                                                               |
| `base`     | Branch of `origin/HEAD` (omitted if git cannot read it)                                                                                   |
| `cargo`    | One `services` entry per service and one `volumes` entry per named volume, all `mode: fresh`, with comments. No `files`, `before`/`after` |

Naming rules in the draft:

- Item ids default to the service or volume name (`name` is emitted only when different from id).
- If a volume id collides with a service's `BAY_INHERIT_` variable, `_volume` is appended (e.g. `redis_volume` with `name: redis`); colliding service ids get `_service`.
- Volumes with a fixed `name:` (such as external volumes) are omitted and listed in a comment.
- Every item starts `fresh` (the heaviest stack); switch shareable items to `share` before the first `bay dock`.

## `bay help [<command>]`, `bay --help`, `bay`

With no command, prints two command groups (in the order of `specs()` in `internal/cli/commands.go`), followed by `Options` and `Usage`. `bay help` and `bay --help` print to stdout and exit 0; bare `bay` prints to stderr and exits 2.

| Group             | Commands                                                                                                                                                                         |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Bay commands`    | What `bay` does on its own, and what it reads back: `init`, `dock`, `undock`, `run`, `reset`, `prune`, `link`, `ls`, `switch`, `env`, `print-urls`, `inspect`, `version`, `help` |
| `Engine commands` | What runs the containers of one worktree, or a command beside them: `start`, `stop`, `ps`, `events`, `exec`                                                                      |

- Descriptions longer than the terminal width are truncated with `...`.
- `bay help <command>` prints usage, options and description for that command.
- Commands match only by exact name or method (e.g. `print_urls`), never by prefix or empty string. Unknown names print `Could not find command "<name>".` (with `Did you mean?` suggestions if any) and exit 2.

## `bay version`, `bay --version`

Prints `<release>+<commit>` and exits 0 (inside a repo or not), such as `v0.1.0+4f0782a`. `<release>` defaults to `v0.0.0`; `<commit>` is the short build commit (with `-dirty` for uncommitted flake builds, or omitted if unknown).
