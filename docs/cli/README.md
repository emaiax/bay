# Commands of bay

This directory has one file per command: how the CLI calls it, the workflows and steps it runs in order, and how it fails. This file covers what every command shares. Behavior lives in `docs/spec/commands.md`. The inventory of steps and workflows lives in `docs/bay.md`. When these files and the code disagree, the code wins: fix the file in the same PR.

| Command          | File            | Workflow                                              | Engine commands                                                                                                                                                                                                                                                                                                                                                                              |
| ---------------- | --------------- | ----------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bay dock`       | `dock.md`       | `workflow.BaysDock`                                   | `docker compose config`, `docker network create`, `docker network connect`. A volume in mode `copy`: `docker volume ls`, then `docker stop` and `docker start` of its users in main around `docker volume create` and `docker run busybox:1.36 cp -a`. A service of main in mode `share` that is down: `docker compose up -d --wait <services>` in main. No container of the worktree starts |
| `bay run`        | `run.md`        | `workflow.BaysRun`                                    | Those of `bay dock`, then `docker compose up -d --wait`, or `up -d` with `--no-wait`                                                                                                                                                                                                                                                                                                         |
| `bay reset`      | `reset.md`      | `workflow.BaysReset`, `workflow.BaysResetKeepVolumes` | Those of `bay undock` without `--remove-worktree`, then those of `bay dock`. With `--keep-volumes`: `docker compose config`, `docker network create`, `docker network connect`, and a service of main in mode `share` that is down: `docker compose up -d --wait <services>` in main. No container of the worktree starts                                                                    |
| `bay start`      | `start.md`      | `workflow.BaysStart`                                  | `docker network create`, `docker network connect`, `docker compose up -d --wait`, or `up -d` with `--no-wait`. A service of main in mode `share` that is down: `docker compose up -d --wait <services>` in main                                                                                                                                                                              |
| `bay stop`       | `stop.md`       | `workflow.ContainersStop`                             | `docker compose stop`                                                                                                                                                                                                                                                                                                                                                                        |
| `bay link`       | `link.md`       | `workflow.BaysLink`                                   | `docker network create`, `docker network connect`. A service of main in mode `share` that is down: `docker compose up -d --wait <services>` in main                                                                                                                                                                                                                                          |
| `bay undock`     | `undock.md`     | `workflow.BaysUndock`, `workflow.BaysUndockReleased`  | `docker compose down --remove-orphans`, or with `--force` on a broken project `docker rm -f -v` by label. `docker volume ls` and `docker volume rm`, `docker network disconnect`, `docker network rm`                                                                                                                                                                                        |
| `bay prune`      | `prune.md`      | `workflow.BaysPrune`                                  | Those of `bay undock --remove-worktree`, for each worktree it removes                                                                                                                                                                                                                                                                                                                        |
| `bay ls`         | `ls.md`         | `workflow.BaysList`                                   | `docker ps -a`. With `--volumes`, `docker system df -v`                                                                                                                                                                                                                                                                                                                                      |
| `bay switch`     | `switch.md`     | none                                                  | none, it reads git and the state files                                                                                                                                                                                                                                                                                                                                                       |
| `bay ps`         | `ps.md`         | `workflow.ContainersList`                             | `docker ps -a` by the label of the project                                                                                                                                                                                                                                                                                                                                                   |
| `bay print-urls` | `print-urls.md` | none                                                  | `docker compose config`                                                                                                                                                                                                                                                                                                                                                                      |
| `bay env`        | `env.md`        | none                                                  | `docker compose config`, for `BAY_PORT_*`                                                                                                                                                                                                                                                                                                                                                    |
| `bay inspect`    | `inspect.md`    | none                                                  | none, it reads the state file                                                                                                                                                                                                                                                                                                                                                                |
| `bay version`    | none            | none                                                  | none, the release and commit come from the build                                                                                                                                                                                                                                                                                                                                             |
| `bay exec`       | `exec.md`       | none                                                  | `docker compose config`, for `BAY_PORT_*`                                                                                                                                                                                                                                                                                                                                                    |
| `bay events`     | `events.md`     | none                                                  | `docker events` for the host, which bay filters by project                                                                                                                                                                                                                                                                                                                                   |

The engine commands are those of `engine: docker`, the only engine that works today: `engine.Podman` stops with `engine podman is not supported yet, use docker`. Each `docker compose` call passes `-p` with the project of the checkout it acts on and runs in that checkout, main included. The exception is the plain `docker compose config` of `step.WorktreeCheckOverride`, with no `-p`, which checks what a `docker compose` typed in the worktree reads. `--dry-run` runs only the commands that read, and prints each one that would change something as a `would ...` line.

## The orbit examples

Each command file has a section "Example with orbit": the commands ran in this order on 2026-11-27, with Docker 29.9.3 and Docker Compose v5.7.1, and the output is what they printed. The sandbox is `scenario/orbit` as a git repo of its own, which `just orbit-init` makes in place: branch `develop`, `origin` pointing at the repo itself, and `scenario/orbit/.bay.yaml` as the config. `scenario/orbit/README.md`, section "Run bay on orbit", has the steps. Every path starts at `~/code/bay/scenario/orbit`, the checkout of `bay` where they ran.

Before the first command, `just orbit-reset` made the repo from scratch, with `apps/*/.env` in main, and `docker compose -p orbit up -d` started main: 29 containers running, and `probe`, a job, exited 0. `just migrate` did not run in main. `just orbit-docs` runs them again and rewrites these sections: `tests/orbit/README.md`, section "Recorder of docs/cli".

| Order | Command                                                                                                                                             | File                                                  |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| 1     | `bay dock feat/warp-drive --yes`, after its `--dry-run`                                                                                             | `dock.md`                                             |
| 2     | `bay start feat/warp-drive`, `bay ps feat/warp-drive`, `bay ps feat/warp-drive --share`, `bay print-urls feat/warp-drive`, `bay print-urls develop` | `start.md`, `ps.md`, `print-urls.md`                  |
| 3     | `bay inspect feat/warp-drive`, `bay env feat/warp-drive`, `bay exec feat/warp-drive`                                                                | `inspect.md`, `env.md`, `exec.md`                     |
| 4     | `bay link feat/warp-drive`, `bay ls --modes --volumes`, `bay ls --path`, `bay switch feat/warp-drive`, `bay switch 0`, `bay ls --containers`        | `link.md`, `ls.md`, `switch.md`                       |
| 5     | `bay stop feat/warp-drive`, `bay events feat/warp-drive --since 30s --until 0s`, `bay ls`, `bay switch feat/sketch`, `bay ps feat/warp-drive`       | `stop.md`, `events.md`, `ls.md`, `ps.md`, `switch.md` |
| 6     | `bay run feat/colony-ship --inherits db=fresh,db_data=copy --yes`                                                                                   | `run.md`                                              |
| 7     | `bay dock feat/star-map --yes` on a worktree git made, `bay ps feat/star-map`                                                                       | `dock.md`, `ps.md`                                    |
| 8     | `bay stop develop`, `bay start develop`                                                                                                             | `stop.md`, `start.md`                                 |
| 9     | `bay undock feat/star-map`, `bay undock feat/warp-drive --remove-worktree`                                                                          | `undock.md`                                           |
| 10    | `bay prune`, after an empty commit on `feat/colony-ship`, its `git push -u` and a `git merge --no-ff` into `develop`                                | `prune.md`                                            |

Run them yourself after `just orbit-reset`: each path then starts at your checkout of `bay`.

## The life of a worktree

Which command moves a worktree from one state to the next. `bay prune` removes like `bay undock --remove-worktree`, `bay reset` takes a worktree through `bay undock` and `bay dock` back to its containers down, and `bay reset --keep-volumes` keeps the state it finds.

```mermaid
stateDiagram-v2
  direction LR
  state "no worktree" as none
  state "worktree, containers down" as built
  state "containers up" as up
  state "containers stopped" as stopped
  state "checkout kept, out of bay ls" as released
  [*] --> none
  none --> built: bay dock
  none --> up: bay run
  built --> up: bay start
  up --> stopped: bay stop
  stopped --> up: bay start
  built --> released: bay undock of an adopted worktree, or --keep-worktree
  up --> released: bay undock of an adopted worktree, or --keep-worktree
  stopped --> released: bay undock of an adopted worktree, or --keep-worktree
  built --> none: bay undock of a worktree bay dock created, or --remove-worktree
  up --> none: bay undock of a worktree bay dock created, or --remove-worktree
  stopped --> none: bay undock of a worktree bay dock created, or --remove-worktree
  released --> built: bay dock adopts it
  built --> built: bay reset
  up --> built: bay reset
  stopped --> built: bay reset
  released --> none: bay undock --remove-worktree
```


## How every command starts

1. `cmd/bay/main.go` calls `cli.Run` with the arguments. `bay help` with no command prints `cli.Usage`, a few commands to try, after the commands and options of Cobra. It builds the dependencies (`Cwd`, `Home`, `Engine`, `Log`, `Env`, `Out`, `Err`, `Input`), turns `bay <command> --help` into `bay help <command>`, and for `exec` splits the command off at `--`.
2. Cobra runs the command of `internal/cli` that matches the name.
3. The command function (`runDock`, `runPs`, and so on, in `internal/cli/*.go`) asks the runner for the workspace: the `workspace` method of `internal/cli/target.go` builds it once per run. It finds the repo with `worktree.FindRepo` from `Cwd` and loads the config with `config.For`, from `worktree.Repo.Main` and `Home`, which runs `config.Locate`, then `config.Load`.
4. `config.Load` parses the file with `config.Parse`, checks it with the validator rules below, and builds the `config.Config` with `config.Build`. It runs no workflow.
5. `workspace` then sets the log level with `cli.LogLevel` (`--verbose`, `--debug` or `--quiet`, else `verbosity` of the config), picks the engine with `engine.For` from `engine` of the config unless the tests pass one in the dependencies, and builds the `bay.Workspace`.
6. A command on one checkout runs the `stack` method of `internal/cli/target.go`, which takes the branch from the arguments and calls `bay.Workspace.Stack` with the branch and `Cwd`: `worktree.Checkouts.Find` reads the state file of the worktree into a `worktree.Checkout`, and `bay.Workspace.StackFor` wraps it in a `bay.Stack`. The steps that need the stack of another checkout call `StackFor` too: `step.StackBuild`, `step.StackPickDock`, `step.PruneRemoveCandidates`. With no branch, it takes the checkout of `cwd`. This uses `worktree.Repo`, `worktree.Checkouts`, `worktree.Checkout` and `worktree.State`, which the command files do not list again.
7. The command function builds a `*bay.State` over the workspace with `newState` (`internal/cli/target.go`), which keeps it for the `.bay.env` of `--debug`, sets the options of its command on it, and calls `Run` on its workflow. `dock` and `run` go through the `create` method of `internal/cli/lifecycle.go`, which builds the `cli.Answers` and `Confirm` first; `reset` does the same in `runReset` of `internal/cli/maintenance.go`. `prune` returns an error once its workflow ran when a removal failed, so it exits 1. `env` and `exec` run no workflow.

Exit codes, from `cli.ExitCode` once `cli.Run` gets the error: 0 for success, 2 for a `config.Error` or wrong usage, 1 for any other error, such as a `bay.Error`. Both print `bay: <message>` on stderr.

## From the CLI to the steps

Each layer holds what lives as long as it does: what no checkout changes in `bay.Workspace`, what belongs to one checkout in `bay.Stack`, and what one workflow receives or decides in its state `T`.

| Layer           | Holds                                                                                                                                                                                                             | Lives for             |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------- |
| Cobra           | `argv` and the options                                                                                                                                                                                            | one call              |
| `internal/cli`  | picks the workflow and builds the two below                                                                                                                                                                       | one command           |
| `bay.Workspace` | `Repo`, `Config`, `Engine`, `Env`, `Log`, `Out`, and what follows from main: `ComposeFiles`, and `MainCompose`, read on the first call                                                                            | one command           |
| `bay.Stack`     | `Workspace`, `Checkout`, `Tree`, and what follows: `Project`, `Network`, `Compose`, `Vars`                                                                                                                        | one checkout          |
| state `T`       | `Workspace`, `Stack`, the options (`Branch`, `Answers`, `DryRun`, `Force`, `Merged`, `Yes`, `Err`), what the steps decide (`Path`, `Modes`, `Ref`, `GitAdd`, `Dock`, `Export`, `Candidates`, `Failed`) and `Done` | one run of a workflow |

### What makes two Workspaces differ

Each command is a new process with one `bay.Workspace`. The tests are the exception: each `cli.Run` they call builds its own. The branch never goes in the `bay.Workspace`: it goes in the state as `Branch`, then in the `bay.Stack` as `Checkout`. So `bay dock feat-a` and `bay dock feat-b` get the same repo, config and engine.

| Field        | Comes from                                                                  | Differs when                                                                                                                                                                                                                                              |
| ------------ | --------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Repo`       | `worktree.FindRepo` from `Cwd`, through `git rev-parse --git-common-dir`    | bay runs in another repo. A worktree gives the same repo as main, since its common dir is the `.git` of main. In a submodule or with a separate git dir, git gives main as the top of the checkout, but for a worktree of a separate git dir, which fails |
| `Config`     | `.bay.yaml` or `.bay.json` in main, or `~/.config/bay/<repo>.yaml`          | the config changes between two commands                                                                                                                                                                                                                   |
| `Engine`     | `engine` of the config                                                      | the config changes                                                                                                                                                                                                                                        |
| `Env`        | the environment of the process                                              | bay runs with other variables, such as after `eval "$(bay env --export)"`                                                                                                                                                                                 |
| `Log`, `Out` | `cli.Run`, at the level of `--verbose`, `--debug`, `--quiet` or `verbosity` | another flag, or another output                                                                                                                                                                                                                           |

When the checkout is known decides the order:

| Command                           | Order                                                                                                                                          |
| --------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `start`, `stop`, `link`, `undock` | Cobra, `cli`, `bay.Workspace`, checkout, `bay.Stack`, workflow                                                                                 |
| `env`, `exec`                     | Cobra, `cli`, `bay.Workspace`, checkout, `bay.Stack`, no workflow                                                                              |
| `dock`, `run`                     | Cobra, `cli`, `bay.Workspace`, `workflow.BaysDock`, `workflow.WorktreePrepare` decides the checkout, `step.StackBuild`, `bay.Stack`, the steps |
| `ls`, `prune`                     | Cobra, `cli`, `bay.Workspace`, workflow, no `bay.Stack`. `prune` builds one `bay.Stack` per candidate for `workflow.BaysUndock`                |
| `switch`                          | Cobra, `cli`, `worktree.Checkouts`, no config, no `bay.Workspace`, no workflow                                                                 |

## Validator rules of the config

Every command but `bay switch` and `bay shell-init` loads the config, so they all run these. `config.Load` runs `config.Validate`, from the rule `Root`, and reports every error at once, one per line, each with the path of the file.

| Rule       | Checks                                                                                                                                                             |
| ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `Base`     | The base: unknown keys, commands, names                                                                                                                            |
| `Root`     | The top-level keys, `version`, `project`, `base`, `verbosity`, `ports`, and runs the rules below on what each key holds                                            |
| `Engine`   | `engine` is a name that `engine.Engine` knows                                                                                                                      |
| `Ports`    | `ports`: `offset`, `hash` or `step`, and `step`, a positive integer                                                                                                |
| `Cargo`    | Each entry of `cargo.files`, `cargo.volumes` and `cargo.services`: the id, `name` or `names`, `mode`, `ask`, `before`, `after`, and `dotenv` and `vars` for a file |
| `Manifest` | `cargo`: runs `Cargo` on each entry, then across them: a name in one cargo only, once cleaned, one `BAY_INHERIT_*` per id                                          |

## Steps and --dry-run

Every step implements `pipeline.Step[T]`. The `Dry run` column of each command file says what it runs under `--dry-run`.

| Dry run  | Step                                          | Under `--dry-run`                                                 |
| -------- | --------------------------------------------- | ----------------------------------------------------------------- |
| `DryRun` | Has a side effect and implements `DryRun`     | Runs `DryRun` in place of `Run`, which prints what `Run` would do |
| `Run`    | Has no side effect and implements no `DryRun` | Runs `Run`, which reads or checks and creates nothing             |

- A step with nothing to do prints `[<step>] skip: <reason>` in both modes, such as `[network create] skip: isolated`.
- When a step fails, `pipeline.Pipeline[T]` appends `Done:` with the steps with a side effect that already finished, so the error names what changed.
