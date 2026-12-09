# bay spec

This directory holds the guarantees `bay` makes and the stable interface scripts rely on: commands, exit codes, messages, state file, environment variables and config. How the code does it lives in `docs/go.md` and `docs/bay.md`. When the code and this spec disagree, the code wins: fix the spec in the same PR.

`bay` creates a git worktree with its own Docker Compose stack, and removes the worktree with every Docker resource it created. Each repo describes what changes between worktrees in one config file.

| File                       | Covers                                                                |
| -------------------------- | --------------------------------------------------------------------- |
| [config.md](config.md)     | Config lookup, schema, top-level keys, `cargo`, dotenv, hooks, legacy |
| [ports.md](ports.md)       | Port offsets, Compose override, `share` services and network          |
| [runtime.md](runtime.md)   | Logging, `--debug`, environment variables, state file, actions        |
| [commands.md](commands.md) | CLI commands, flags, exit codes and `--dry-run` behavior              |
| [examples.md](examples.md) | Whole `.bay.yaml` examples (`bay` and `orbit`)                        |

## What bay does and what the repo does

`bay` handles only what is the same across every repo:

- the git worktree and its branch
- the dock, the Compose project name and the host
- the host ports of every published Compose port
- the removal of every Docker resource of the worktree

The repo config describes the rest: the files, volumes and services a worktree gets from main, and the commands that set up each item.

- A missing list or command turns that feature off.
- A missing optional top-level key takes its default from `docs/spec/config.md`.
- `bay` changes only local files and Docker resources.

## Terms

| Term     | Meaning                                                                                                        |
| -------- | -------------------------------------------------------------------------------------------------------------- |
| main     | The main worktree of the repo. Always dock 0, the main dock                                                    |
| worktree | A linked git worktree created by `bay dock`                                                                    |
| dock     | The number of a worktree: 0 for main, 1 to 99 for worktrees. With `ports.offset: step`, it also sets the ports |
| item     | One entry of `files`, `volumes` or `services`                                                                  |
| mode     | How a worktree gets an item, for example `copy`                                                                |
| action   | One resource of a worktree that `bay` brings up or takes down, such as the network. See `docs/spec/runtime.md` |

## Rules

1. Always set `COMPOSE_PROJECT_NAME` and pass `-p <BAY_PROJECT>` to Docker Compose: inherited shell values must never select the wrong project. Exception: the override verification check unsets `COMPOSE_PROJECT_NAME` and omits `-p` to test plain `docker compose`.
2. In a worktree, Compose, `before`/`after` commands and `bay exec` run without the variables set by the worktree's `.env` (`docs/spec/runtime.md`, "The `.env` of a worktree beats the shell").
3. Keep the main dock, base ports and project `<project>` on main: users not using `bay` see no change.
4. Never remove main or a volume of main.
5. Never commit or push.

## Open decisions

| Decision                                      | Status                                                                                                               | Alternative and cost                                                                                 |
| --------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| A repo that commits its Compose override file | Later. `bay dock` exits 1 (`docs/spec/ports.md`)                                                                     | `COMPOSE_FILE` in the env of `bay`: works only after `eval "$(bay env --export)"` in each shell      |
| `ask` presets                                 | Later. Add only if the same answers repeat                                                                           | `presets` in config and `bay dock --preset db`: fewer questions, one more key                        |
| Full mode changes in an existing worktree     | Yes. `bay reset` makes the stack again, `bay reset --keep-volumes` handles `share`/`skip` and new items without data | `bay mode <id> <mode>`: copies volumes and runs commands, but stops containers and mutates live data |
| Podman engine                                 | Stub (`engine: podman`). Needs a Compose compatibility spike                                                         | Implement `engine.Podman` against `engine.Engine`                                                    |
