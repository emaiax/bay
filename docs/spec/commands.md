# Commands

This file defines every `bay` command, its flags, exit codes and `--dry-run` behavior.

Commands accept a branch, `BAY_NAME` or dock number, defaulting to the current directory's checkout. A dock number is digits with no leading zero, and `0` is main: `01` is a branch. A number with no checkout on its dock names the docked worktree of that branch, if any. When a dock and a worktree with that branch both exist and differ, the command exits 2: run it from inside the worktree instead. Exit codes: 0 success, 1 error, 2 wrong usage or invalid config, 130 interrupted (Ctrl-C). Every command accepts `--verbose`, `--quiet` and `--debug` (`docs/spec/runtime.md`). An argument before `--` that is not valid UTF-8 is wrong usage.

A boolean option such as `--yes` is on as `--yes` and off as `--no-yes` or `--skip-yes`, with `-` or `_` between words. A value after `=` or as the next argument decides it in any of the three forms: `true`, `TRUE`, `t` or `T` turn it on, `false`, `FALSE`, `f` or `F` turn it off, so `bay prune --yes false` asks. Any other value after `=` is wrong usage. The last of the forms wins.

| Command          | Actions                                                                                                                                           |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bay dock`       | All `up` actions in `docs/spec/runtime.md` order except `containers`                                                                              |
| `bay run`        | `bay dock`, then `containers` up                                                                                                                  |
| `bay reset`      | `bay undock` keeping the checkout, then `bay dock` on it. With `--keep-volumes`: `files`, `overrides`, state file, `network` up and `services` up |
| `bay start`      | `network` up, `services` up, `containers` up                                                                                                      |
| `bay stop`       | `docker compose stop` (containers stay)                                                                                                           |
| `bay undock`     | All `down` actions in reverse order: `containers`, `volumes`, `network`, `worktree`                                                               |
| `bay prune`      | Runs `bay undock --worktree` on clean merged worktrees (with `--yes`)                                                                             |
| `bay link`       | `network` up, `services` up                                                                                                                       |
| `bay ps`         | None, reads containers                                                                                                                            |
| `bay ls`         | None, reads checkouts and containers                                                                                                              |
| `bay switch`     | None, reads checkouts and prints the path of one                                                                                                  |
| `bay print-urls` | None, reads Compose files                                                                                                                         |
| `bay env`        | None, prints `docs/spec/runtime.md` variables                                                                                                     |
| `bay inspect`    | None, reads the state file                                                                                                                        |
| `bay exec`       | None, runs a command with `docs/spec/runtime.md` variables                                                                                        |
| `bay events`     | None, reads `docker events`                                                                                                                       |
| `bay init`       | None, reads `docker compose config` and writes a draft config                                                                                     |
| `bay version`    | None, prints the version                                                                                                                          |


`bay completion <bash|zsh|fish|powershell>` prints the completion script of a shell. It is hidden: `bay help` does not list it. Completion reads git and the config only, so it never waits on Docker or the network:

| Completes                              | With                                                                  |
| -------------------------------------- | --------------------------------------------------------------------- |
| A command                              | The 17 commands and their descriptions                                |
| A branch or dock argument              | The branch and the dock of main and of each docked worktree           |
| The argument of `bay switch`           | The same, then the branch of each undocked worktree                   |
| The branch of `bay dock` and `bay run` | The local branches and those of `origin`                              |
| `--inherit` and `--inherits`           | `<id>=<mode>` of each `ask` item, after the last `,` for `--inherits` |
| `bay help`                             | The 17 commands                                                       |

Completion reads the line as `bay` runs it. A first word that is an option, such as `bay --debug dock <TAB>`, runs `bay help` with every word, so it completes as `bay help`: the commands, then nothing. `--version` first completes as `bay version`. A help flag (`-h`, `-?`, `--help`, `-D`) runs `bay help` alone, and a line `bay` would refuse, with an unknown option or a `--` outside `bay exec`, completes nothing, never a branch or a file. Put an option after the command, as in `bay dock --debug <TAB>`.

## `bay dock <branch> [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--yes] [--dry-run]`

Creates the worktree and its stack without starting containers.

`--inherit` takes one `<id>=<mode>` and repeats. `--inherits` takes several split at `,`, and repeats too. Both can appear in one command: the items of `--inherit` come first, then those of `--inherits`. Exit 2 for an item set twice in either flag (`db is set twice: fresh in --inherit and share in --inherits`), an empty part of `--inherits` (`db=fresh,,idp=fresh`), a part with no `=`, an unknown id or a mode the item cannot take. A service item in mode `share` can name the dock it shares from, `<id>=share@<branch>` or `<id>=share@<dock>`, in place of main: `docs/spec/ports.md`, section "Services shared from a dock". On a terminal, the question for an `ask` item offers those docks too: `docs/spec/config.md`, section "Answers for `ask`". `bay run` and `bay reset` take both flags the same way.

1. Validate config and locate main's Compose file (exit 2 on config error).
2. Validate branch name (`git check-ref-format --branch`, exit 1 on failure). If another non-main worktree already has the branch checked out, adopt it instead of running `git worktree add` (exit 1 if it already belongs to `bay` or has its own override/symlink). Otherwise exit 1 if `.worktrees/<BAY_PROJECT>` exists or main has the branch checked out.
3. Run `git fetch origin`.
4. Read main's `docker compose config` and resolve each `ask` item (flag, prompt, or `mode`).
5. Pick the ref: local branch, else `origin/<branch>`, else new branch from `origin/<base>`.
6. Exit 1 if the ref commits the override file. Exit 1 if main lacks a `share` volume (`docs/spec/config.md`, rule 5), then ensure main's `share` services are running (`docs/spec/ports.md`).
7. Pick the lowest free dock from 1 and a collision-free port offset (`docs/spec/ports.md`).
8. Run all `up` actions except `containers`, including `before` and `after` commands.
9. Print URLs (`bay print-urls` format) and `Variables: bay env <branch>`.

If step 8 fails, `bay` keeps the worktree for diagnosis and prints the cleanup command (`bay undock <branch> --worktree --force`, or `bay undock <branch>` if adopted).

`--dry-run` runs steps 1 to 7 (including `git fetch origin`) and prints what step 8 would do without creating anything or running `before`/`after` commands. To preview the override, Compose reads only the ref's tracked files without resolving untracked env files. It still exits 1 on a fixed-name volume collision with main.

## `bay run <branch> [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--yes] [--dry-run] [--wait | --no-wait]`

Runs `bay dock`, then `containers` up, printing URLs after startup. Failure keeps the worktree and prints the cleanup command. `--dry-run` appends `would run docker compose -p <BAY_PROJECT> up -d --wait`, or `up -d` without `--wait` under `--no-wait`, or under `containers.wait: false` with no `--wait`.

`--no-wait` runs `docker compose up -d` without `--wait`, which returns once Compose started the containers, before any healthcheck passes. `--wait` is on by default unless `containers.wait` of the config is `false` (`docs/spec/config.md`). `--no-wait` turns it off, and so does `--skip-wait`. `--wait` turns it back on over the config. Without `--wait`, `bay` cannot tell a one-shot job that exited 0 from a service that failed, so it counts no containers: the `containers` up summary says it did not wait (`docs/spec/runtime.md`). The services of main in mode `share` start with `--wait` whatever the flag says (`docs/spec/ports.md`). `bay dock` and `bay reset` start no container of the worktree, so neither takes the flag.

## `bay reset [<branch> | <dock>] [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--keep-volumes] [--skip-hooks] [--force] [--yes] [--dry-run]`

Makes the stack of a worktree again from the current config. Without `--keep-volumes` it removes the data of the worktree and asks every mode again. With `--keep-volumes` the volumes stay, and only moves that need no data pass.

Without `--keep-volumes`:

1. Exit 1 on main, and while another dock shares an item from the worktree, as `bay undock` does. `--force` turns that refusal into its warning, turns a failed `before.undock` command into a warning, and falls back to removing the containers by Compose project label if Compose cannot read the worktree, as in `bay undock`.
2. Run the checks of `bay dock` on the checkout, which it adopts by its path, but `git fetch origin`, since it keeps the commit the checkout has: the modes from `--inherit`, then the prompt or `mode`, never from the old state file, though an item that stays in `share` keeps the dock it shares from unless `--inherit <id>=share` takes it back to main, the override not committed at the commit the checkout has, main's `share` volumes there, main's `share` services running, and the targets of the pairs of `files`. A failed check exits before anything is removed.
3. Ask `bay reset removes the containers of <branch> and its volumes <volumes>, then makes them again. Go on?`. `--yes` answers yes. No terminal answers no, and a no exits 1 with `nothing removed`.
4. Run the `down` actions of `bay undock` but `worktree`, with its `before.undock` and `after.undock` commands for the modes the worktree had: the containers, the volumes and the network go. A file of `files` whose item moves between `share` and `copy` goes too, when the new mode finds its source, so a link becomes a copy and the other way round. A file of an item new in the config stays. Then the state file and the override go. The checkout and its branch stay.
5. Run the rest of `bay dock` on the checkout. The dock and the port offset stay, so the URLs stay, unless a port of the current config is taken: then the worktree gets other ports. The project and the `base` of the state file stay, also on a renamed branch or a detached HEAD. `before` and `after` commands run as in `bay dock`, for the new modes.
6. Print URLs. `bay start` starts the containers.

A failure after step 4 removed the state file prints `bay dock <branch>`, which makes the stack again: bay no longer sees the worktree. On a detached HEAD it prints `git switch <branch> in <path>, then bay dock <branch>`. `--dry-run` asks the modes, skips the question of step 3, prints the plan of steps 4 and 5 and changes nothing.

`--skip-hooks` runs no `before` or `after` command in steps 4 and 5, of any mode or event: the provider a hook registers with keeps the old registration. It is the negation of `--hooks`, on by default, and `--no-hooks` does the same. Under `--dry-run`, each hook step prints `skip: --skip-hooks`.

With `--keep-volumes`, it copies no volume, runs no `before`/`after` command and starts no container (`bay start` applies the result). No container goes down, so only an item that leaves `fresh` counts for the docks that share from the worktree, refused as in `bay undock` unless `--force`:

1. Exit 1 on main.
2. Resolve modes: `--inherit` and `--inherits`, then state file, then prompt or `mode` for new `ask` items, then `mode`. Removed items leave the state file. An item that keeps `share` from the state file keeps its source too, without following its chain again.
3. Exit 1 before writing anything if a change requires data or commands: a volume moving to `copy`/`fresh`, a new `copy` volume, a file changing mode, or any item whose new mode has `before`/`after` commands, or whose move needs its `dock` or `undock` commands (suggesting `bay reset <branch>` without `--keep-volumes`). Moving a volume to `share` or `skip` is allowed.
4. Exit 1 if main lacks a `share` volume (`docs/spec/config.md`, rule 5), then ensure main's `share` services are running (`docs/spec/ports.md`).
5. Bring new `files`, rewrite dotenv files, override and state file (keeping branch, dock, offset and base).
6. Run `network` up and `services` up (services that left `share` stay attached until `bay undock`).
7. Print URLs.

`--dry-run` runs steps 1 to 4 and prints what steps 5 and 6 would write.

## `bay start [<branch> | <dock>] [--wait | --no-wait]`

Exits 1 if main lacks a volume the worktree has in mode `share` (`docs/spec/config.md`, rule 5), starts main's `share` services that are down, and those an item shares from a dock in that dock, with no question, runs `network` up, `services` up and `containers` up, and prints URLs. `--no-wait` and `containers.wait` act as in `bay run`: without `--wait`, `containers` up runs `docker compose up -d` and returns once Compose started the containers. A source the state file records that is no longer docked, or no longer runs the item `fresh`, exits 1: `db shares from feat/api, which is no longer docked. Run bay reset with another source for db`.

## `bay stop [<branch> | <dock>]`

Runs `docker compose stop`, keeping containers, networks and volumes. On main, warns `the worktrees lose <services> of main until bay start in main dock` if any worktree shares those services. In a worktree, warns `<dock> loses <items> until bay start <branch>` for each dock that shares items from it, and stops it anyway: `bay start` undoes it.

## `bay undock [<branch> | <dock>] [--worktree] [--force] [--dry-run]`

Removes the stack's Docker resources, state file and override, keeping the checkout and branch. `--worktree` also removes the worktree and branch.

1. Exit 1 on main.
2. With `--worktree`, exit 1 if there are uncommitted changes (printing the files).
3. With `--worktree`, exit 1 if there are unpushed commits (printing the commits).
4. Run the `before.undock` commands of each item (`docs/spec/config.md`). A failure exits 1 before anything is removed.
5. Run `containers`, `volumes` and `network` down, then the `after.undock` commands, where a failure is a warning, then `worktree` down. If `git branch -d` refuses, keep the branch, print the reason and `git branch -D`, and exit 0.

- Before step 1, exit 1 while another dock shares an item from this one, one line per dock: `feat/mid shares db from this dock. Undock or reset it first, or pass --force`. A dock is a source when a consumer records it as `from`: a dock its chain only passed through is not. `--force` warns `feat/mid loses db. Run bay link feat/mid once this dock runs it again, or bay reset feat/mid` and goes on. The consumer keeps its state file, and its item stays down until the source runs it again and `bay link` reconnects it, or the consumer is reset.
- Undocking a dock that shares an item from another disconnects that dock's containers from its network in step 5, as main's, and leaves them running.
- `--dry-run` runs steps 1 to 3 and prints `dry run: nothing removed` plus the planned commands of steps 4 and 5 and their removals.
- `--force` skips steps 2 and 3 (never step 1), turns a failed `before.undock` command, or a Compose error that keeps those commands from running, into a warning, uses `git branch -D`, and falls back to removing containers and networks by Compose project label if Compose cannot read the worktree.
- A worktree left behind by `bay undock` without `--worktree` has no state file: `bay ls` lists it with no dock, `bay prune` skips it. `bay undock <branch> --worktree` still removes it if it sits under `.worktrees/` with a branch checked out (steps 1 to 3, then worktree and branch only); without `--worktree` or a branch it exits 1 with `no worktree for`. `bay dock` can re-adopt it.

## `bay prune [--yes]`

Removes worktrees of merged branches.

1. Run `git fetch --prune origin`.
2. Find clean worktrees whose branch is merged into `origin/<base>` (requiring its own upstream and a commit after its starting commit) or whose upstream is `[gone]` (for squash merges, requiring every changed file to match `origin/<base>`). A state file without a starting commit only matches `[gone]`. Exit 1 if the base cannot be read.
3. Keep a candidate that a docked worktree prune keeps shares an item from, with `bay prune keeps <branch>: <dock> shares <items> from it` on stderr, until no such candidate is left. A consumer that prune removes too does not keep its source.
4. Without `--yes`, print the list. With `--yes`, run `bay undock --worktree` on each, with its `undock` commands (skipping the unpushed check and using `git branch -D`). Failures are printed without stopping the rest; exit 1 if any failed.

## `bay ps [<branch> | <dock>] [--share]`

Prints one row per container of the checkout (service, `<BAY_PROJECT>`, state, Docker status, appending `, out of memory` on OOM kill), sorted by service. `--share` adds the `share` containers: main's, then for an item shared from a dock, that dock's, under its `<BAY_PROJECT>` (no-op on main). An item whose source is no longer docked, or no longer runs it `fresh`, gets a warning that names `bay reset` instead. Prints `<BAY_PROJECT> has no container` when empty. Always exits 0.

## `bay print-urls [<branch> | <dock>]`

Prints `<branch>, dock <n>, <BAY_HOST>` (`<branch> (main)` on main), a blank line, and one row per published TCP port (service on its first port only, container port, `http://<BAY_HOST>:<port>`). Reads Compose files and dock directly, so containers can be down. `share` and `skip` services are omitted, but a service shared from a dock, printed with the URL of that dock: `http://<BAY_HOST of the source>:<its port>`. On a terminal without `NO_COLOR`, the branch is bold, ` (main)`, the dock, the host and each `:port` are gray, and each URL is cyan, as in the URLs that `bay dock`, `bay run`, `bay start` and `bay reset` print after their steps. Off a terminal the bytes carry no color.

## `bay link [<branch> | <dock>]`

Exit 1 on main. Starts main's `share` services that are down, and those an item shares from a dock in that dock, with no question, then runs `network` up and `services` up (reconnecting containers after a recreate in main or in the source dock; already-connected containers are not an error). A source that no longer serves the item exits 1, as in `bay start`. Without `share` services, logs `network create` and `cargo connect services` as skipped, `isolated`, and exits 0.

## `bay env [<branch> | <dock>] [--export]`

Prints `docs/spec/runtime.md` variables as `VAR=value`, or as `export` lines for `eval "$(bay env --export)"` with `--export`. On a terminal without `NO_COLOR`, each `VAR` of the `VAR=value` lines is cyan. The `--export` line never carries color, since `eval` reads it.

## `bay inspect [<branch> | <dock>] [--json]`

Prints the state of a docked worktree, read from its state file, with no Docker or Compose call. First an aligned table of `branch`, `dock`, `offset` (`none, the ports follow the dock` for a state file from before offsets), `project`, `host`, `path` and the path of the state file as `state`, both with `~` for the home directory, and `base` (`-` when the file has none). Then, when the worktree has items, a blank line and one row per item in the order of the state file: `ITEM`, `MODE`, and `FROM` for an item in mode `share`, `main` or the dock it shares from by branch, with `via <branch>, ...` for the docks its chain passed through. `--json` prints the state file as it is on disk, the legacy `slot` included, with a newline at the end. A worktree whose state file is broken is not found, as in every command: `bay ls` prints its error. Main has no state file: exit 1 with `main has no state file: bay inspect reads the state of a docked worktree`. A worktree with no state file exits 1 with `<branch> has no state file. Run bay dock <branch> to dock it`.

## `bay exec [<branch> | <dock>] -- <command>`

Runs `<command>` from the worktree root with `docs/spec/runtime.md` variables. In a worktree, a variable that its `.env` sets is not in the environment of `<command>`, even when the shell has it: a program that loads `.env` itself reads the worktree's value, and one that reads only its environment gets none (`docs/spec/runtime.md`, "The `.env` of a worktree beats the shell").

## `bay events [<branch> | <dock>] [--since <time>] [--until <time>]`

Prints each event Docker reports for the containers, volumes and networks of the checkout, one line each: local time, type, action, name, and `exit <code>` or `signal <n>` when the event has one. A container belongs to the checkout by its `com.docker.compose.project` label, a volume or a network by the `<BAY_PROJECT>_` prefix of its name, so a volume with a `name:` of its own is left out. The `exec_*` events of healthchecks, three per probe, are left out too. `--since` and `--until` go to `docker events` as they are: a date or a duration back from now. Without `--until` it waits for more until Ctrl-C, which exits 130, or until its output closes. An empty `--since=` or `--until=` exits 2. Docker does not report who asked for an event, and it keeps only its recent events, so `--since` cannot reach far back.

## `bay ls [--volumes] [--modes] [--path] [--containers] [--all]`

Prints main and each docked worktree of `git worktree list`: dock, branch, `<BAY_HOST>`, and running/total containers, by dock. A worktree with no state file, made by `git worktree add` or left by `bay undock`, shows only with `--all`, after the docked ones, by branch with `-` for dock, host, containers, volumes and modes. A checkout on a detached HEAD shows `(detached <commit>) <folder>` in place of its branch, the commit short to 7 characters and the folder the last part of its path. A docked one keeps its branch first: `feat/x (detached <commit>)`. An undocked one sorts after the undocked ones with a branch, by folder. The row of the checkout that holds the current directory, the one a command with no branch acts on, starts with `*`, green on a terminal, and every other line starts with two spaces. Optional flags add volume sizes (`--volumes`, off by default because `docker system df -v` is slow), item modes (`--modes`), checkout path with `~` (`--path`), per-service container rows with state/exit code (`--containers`, none for a worktree with no state file), and the worktrees with no state file (`--all`). Worktrees with a broken state file, and prunable ones, are skipped, the broken ones with a warning. With or without `--all`, a worktree with no state file whose Compose project, by the name `bay` would give it, has containers gets a warning, unless a docked checkout owns that project: `bay: <branch> runs <project> but has no state file. Run bay dock <branch> to adopt it, or docker compose -p <project> down -v to remove it`. The name comes from the current branch, so a worktree renamed or detached after it lost its state file gets no warning.

Once a docked worktree shares an item from or through another dock, two columns follow the others. `SHARES FROM` names each such item, the dock of its source and the docks its chain went through: `db ← 2 via 3`. An item that reaches main through a dock reads `db ← main via 3`. `SHARED BY` counts the docks that share an item from that one: `1 dock`, `2 docks`. A source no longer docked shows its branch in place of its dock. Without such a worktree, the columns are not there, so `bay ls` prints as before.

## `bay switch [<branch> | <dock>] [--all]`

Prints the absolute path of a checkout on stdout, and nothing else there, for a shell function to `cd` into: a command cannot change the directory of the shell that runs it. `bay shell-init` prints that function. It reads git and the state files only, never the config, Docker or the network, so it runs at once.

| Call                                    | What it prints                                                                                                                                                                       |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `bay switch <branch>` or `<dock>`       | The path of that checkout, found as every command finds one: `bay switch 0` is main. One that does not exist exits 1                                                                 |
| `bay switch` on a terminal              | A menu of main and the docked worktrees, by dock, with dock, branch and path with `~`, and the cursor on the current checkout. The pick is printed. Ctrl-C prints nothing, exits 130 |
| `bay switch --all` on a terminal        | The same menu with every checkout of `git worktree list`: the undocked ones follow by branch, with `-` for dock, so `bay dock` can run in one after the switch                       |
| `bay switch` with no terminal for stdin | Exits 2: `bay switch needs a branch or a dock when stdin is not a terminal`                                                                                                          |

With a branch or a dock, `--all` changes nothing. The menu draws on stderr, so it shows while the function reads stdout. When stdout is a terminal, no function reads it: after the path, `bay switch` prints `bay switch prints the path. Run eval "$(bay shell-init zsh)" in your shell rc to cd there` on stderr, with `bash` for a `$SHELL` of bash and `bay shell-init fish | source` for fish.

## `bay shell-init <bash|zsh|fish>`

Prints a function named `bay` for that shell, for `eval "$(bay shell-init zsh)"` in the shell rc, or `bay shell-init fish | source` in fish. On `bay switch`, the function runs the binary with `command bay` and changes to the path it printed, when the command exits 0 and the output is a directory. Any other output, such as the help of `bay switch --help`, prints as it came. Any other command goes to the binary as it is. The function looks only at the first word, so a global option before `switch`, as in `bay --debug switch 1`, runs the binary without a `cd`. A shell bay has no function for exits 2. It is hidden: `bay help` does not list it.

## `bay init [--global] [--dry-run]`

Writes the first config of the repo, a draft for the operator to finish: `.bay.yaml` in main, or `~/.config/bay/<repo>.yaml` with `--global`. It reads no config, so it runs before there is one.

1. Exit 1 if any config of `docs/spec/config.md` "Where bay looks for the config" exists: `a config exists already: <path>. bay init writes only the first one`.
2. Read `docker compose config` in main, as a user runs it there. Exit 1 if its project name is no DNS label.
3. Write the draft, and print `wrote <path>: <n> services and <n> volumes in mode fresh. Set the mode of each one, then run bay dock <branch>`. `--dry-run` prints the draft instead and writes nothing.

The draft holds:

| Key        | Value                                                                                                                                                                                                           |
| ---------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| first line | `# yaml-language-server: $schema=<URL of schema/v1/config.json>`, for the editor                                                                                                                                |
| `version`  | `1`                                                                                                                                                                                                             |
| `project`  | The Compose project name of main, as `bay` runs main with `-p <project>`. Exit 1 when it is no DNS label, such as `my_shop`: set `name:` in the Compose file first                                              |
| `base`     | The branch of `origin/HEAD`, left out when git cannot read it                                                                                                                                                   |
| `cargo`    | One `services` item per service and one `volumes` item per named volume, each `mode: fresh`, with `name` only when it is not the id. A comment above each list names its modes. No `files`, `before` or `after` |

An item id is the name of its service or volume. A volume whose id would set the same `BAY_INHERIT_` variable as a service gets `_volume` added, as `redis_volume` with `name: redis`. A volume with a name of its own, such as an external one, would be the same volume in every worktree: it is left out, named in a comment. A service id gets `_service` added the same way. A draft with every item `fresh` docks the heaviest stack: set `share` on what the worktree can use from main before the first `bay dock`.

## `bay help [<command>]`, `bay --help`, `bay`

With no command, prints two groups of commands, each in the order of `specs()` in `internal/cli/commands.go`, then `Options` and `Usage`. `bay help` and `bay --help` print it on stdout and exit 0. `bay` alone prints it on stderr and exits 2, as wrong usage:

| Group             | Commands                                                                                                                                                                         |
| ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Bay commands`    | What `bay` does on its own, and what it reads back: `init`, `dock`, `undock`, `run`, `reset`, `prune`, `link`, `ls`, `switch`, `env`, `print-urls`, `inspect`, `version`, `help` |
| `Engine commands` | What runs the containers of one checkout, or a command beside them: `start`, `stop`, `ps`, `exec`                                                                                |

A description longer than the terminal is cut with `...`. `bay help <command>` prints the usage, the options and the description of that command.

Only the exact name of a command, or its method such as `print_urls`, runs it: no prefix, and no empty name. Any other name prints `Could not find command "<name>".`, with the closest commands under `Did you mean?` when there are any, and exits 2. `bay help <name>` does the same.

## `bay version`, `bay --version`

Prints `<release>+<commit>` and exits 0, inside a repo or not: `v0.1.0+4f0782a`. `<release>` is the release bay was built from, `v0.0.0` without one. `<commit>` is the short commit of the build, with `-dirty` when the flake built a tree with uncommitted changes. Without a known commit, bay prints `<release>` alone.
