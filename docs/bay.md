# Steps and workflows

This file lists every step of `internal/bay/step/` and every workflow of `internal/bay/workflow/`: what each does and where it runs. When this file and the code disagree, the code wins: fix this file in the same PR. `docs/cli/README.md` maps each command to its workflow and its file in `docs/cli/`. `docs/go.md` covers `pipeline.Step[T]` and how a step runs with `--dry-run`. `docs/pipelines.html` draws the same map in a browser: open it and select a command, a workflow or a step to see what it runs and what runs it. `internal/bay/workflow/pipelines_test.go` checks its JSON block against the workflows, so a PR that changes a workflow or a step updates the page too.

A workflow is a `pipeline.Pipeline[T]` that runs steps or other workflows in a fixed order, on a typed state struct `T`. Every step implements `pipeline.Step[T]`. The runner traces both: it logs `start`, `end` and `fail` of each at `debug`, and `cli.Run` hands the state to `pipeline.Debug` for the `.bay.env` of `--debug`. A step does its work in `Run`. A failing step returns a `bay.Error`, or a `config.Error` for the config, and the runner of `pipeline.Pipeline[T]` appends `Done:`, the labels of the steps with a side effect that finished: `worktree create` for `step.WorktreeCreate`. Both are grouped by resource through the prefix of their name (`Worktree`, `Cargo`, `Network`, ...), which covers the steps that change it and the ones that decide or check something about it.

`step.CargoRunBefore` and `step.CargoRunAfter` run the `before` and `after` commands of each item on dock, and `step.CargoRunBeforeUndock` and `step.CargoRunAfterUndock` those of `undock`: the only commands of the config that `bay` runs. They share `runHooks` and `planHooks` of `internal/bay/step/cargo_run_commands.go`.

## Glossary

Each term names a type or a value of the code. `docs/spec/README.md`, section Terms, defines the terms of behavior (main, worktree, dock, item, mode) for the user. This table says where each one lives in the code.

| Term       | Code                                                                                       | Meaning                                                                                                                                                                                                                                                                                                                                              |
| ---------- | ------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| repo       | `worktree.Repo`                                                                            | The git repo of the current directory, found through `git rev-parse --git-common-dir`. Every git command bay runs goes through it, without the variables of a git hook such as `GIT_DIR`                                                                                                                                                             |
| main       | `repo.Main`, `worktree.Checkout.Main`                                                      | The main checkout of the repo: the directory of its `.git`, or the top of the checkout that git gives in a submodule or with a separate git dir. A bare repo keeps the parent of its git dir. In a worktree of a separate git dir, git cannot tell, and bay asks to run from main. Always dock 0, the main dock, with the ports of the Compose files |
| worktree   | `worktree.Checkout`, `worktree.State`                                                      | A linked git worktree that bay created or adopted. bay knows it by its state file                                                                                                                                                                                                                                                                    |
| checkout   | `worktree.Checkout`                                                                        | Main or a worktree: path, branch, created, dock, offset, modes and base. `repo.Checkouts` finds one by branch, by `BAY_NAME` or by the current directory                                                                                                                                                                                             |
| state file | `worktree.State`                                                                           | `bay` in the git dir of a worktree: branch, dock, offset, modes and base. It goes away with the worktree                                                                                                                                                                                                                                             |
| dock       | `worktree.Checkout.Dock`, `compose.DockByHash`, `compose.DockByStep`                       | The number of a checkout: 0 for main, 1 to 99 for worktrees. With `ports.offset: step`, it also sets the offset                                                                                                                                                                                                                                      |
| offset     | `worktree.Checkout.Offset`, `bay.Stack.Offset`, `compose.DockByHash`, `compose.DockByStep` | How far a worktree moves every port of main, kept in its state file: a hash of the project and the name by default, `dock * step` with `ports.offset: step`. 0 on main                                                                                                                                                                               |
| project    | `bay.Stack.Project`, `worktree.Project`                                                    | The Compose project of a checkout: `<project>` on main, `<project>-<BAY_NAME>` on a worktree. Every container, volume and network bay touches carries its label                                                                                                                                                                                      |
| override   | `compose.Override`                                                                         | `docker-compose.override.yml` in a worktree: project name, shifted ports, `scale: 0` on services in `share` or `skip`, the network, the volumes in `share`                                                                                                                                                                                           |
| workspace  | `bay.Workspace`                                                                            | What one command works with and no checkout changes: repo, config, engine, env, log, out. The CLI builds one per command                                                                                                                                                                                                                             |
| stack      | `bay.Stack`                                                                                | The Compose stack of one checkout: the checkout, its workspace, and what follows from them, such as the project, the network, the URLs and the variables                                                                                                                                                                                             |
| engine     | `engine.Engine`, `engine.Docker`, `engine.Podman`, `engine.For`                            | The container engine, picked by `engine:` in the config through `engine.For`. The rest of bay calls only the methods of the interface `engine.Engine`, and each engine is a struct that implements it                                                                                                                                                |
| config     | `config.Config`                                                                            | `.bay.yaml` or `.bay.json` of main, or `~/.config/bay/<repo>.yaml`, parsed, checked and built by `config.Load`                                                                                                                                                                                                                                       |
| schema     | `config.Validate`                                                                          | The validator rules of one part of the config, in pure Go. `config.Load` runs them all and reports every error at once. `docs/cli/README.md` lists them                                                                                                                                                                                              |
| cargo      | `cargo.Item`, `cargo.Kind`, `cargo.FileCargo`, `cargo.VolumeCargo`, `cargo.ServiceCargo`   | One item of `files`, `volumes` or `services`, with its mode. Its `cargo.Kind`, one of the three, knows the modes and the names it accepts                                                                                                                                                                                                            |
| manifest   | `config.Manifest`, as `config.Config.Cargo`                                                | Every cargo of the config, files, volumes and services in that order. `bay.Stack.Cargo(list)` gives the cargo of one list with the mode of the checkout                                                                                                                                                                                              |
| step       | `pipeline.Step[T]`                                                                         | A step that does one thing: one change to one resource, or one check or print. It defines what it does under `--dry-run`                                                                                                                                                                                                                             |
| workflow   | `pipeline.Pipeline[T]`                                                                     | A pipeline that runs steps and other workflows in a fixed order. Each command runs one, except `bay env`, `bay exec`, `bay print-urls`, `bay inspect` and `bay version`                                                                                                                                                                              |
| state      | `T` of `pipeline.Pipeline[T]`                                                              | What one workflow carries from step to step, a struct per workflow: `Workspace`, `Stack`, the options, and what the steps decide. `docs/cli/README.md` lists its fields                                                                                                                                                                              |
| dry run    | `pipeline.Step[T].DryRun`                                                                  | `--dry-run`: each step runs its `DryRun` method instead of `Run`. A step with no `DryRun` only reads, so it runs `Run` as is                                                                                                                                                                                                                         |
| adopt      | `state.Adopt`                                                                              | `bay dock` on a branch that a git worktree already holds: bay writes the state file and the override there instead of creating a worktree                                                                                                                                                                                                            |

## The main types

From the CLI down to the workflows: what each type holds, and the group of `internal/` it lives in. The groups are those of `docs/go.md`. The steps stay out, since each command file of `docs/cli/` draws its own. An arrow with a filled diamond means the type holds the other for its whole life, a dotted arrow that it only reads or builds one.

```mermaid
classDiagram
  direction LR
  namespace cli {
    class CLI["internal/cli"] {
      +workspace()
      +stack(branch)
      +create(flow, branch)
      +report(state)
    }
    class Answers["cli.Answers"]
    class URLs["cli.URLs"]
  }
  namespace workflows_and_steps {
    class BaseWorkflow["pipeline.Pipeline[T]"]
    class Commands["workflows of commands"] {
      workflow.BaysDock, workflow.BaysRun, workflow.BaysReset, workflow.BaysResetKeepVolumes
      workflow.BaysStart, workflow.BaysUndock, workflow.BaysUndockReleased
      workflow.BaysPrune, workflow.BaysList, workflow.BaysLink, workflow.ContainersList
    }
    class BaseAction["pipeline.Step[T]"]
    class Context["state struct T"] {
      workspace, stack
      the options
      what the steps decide
    }
  }
  namespace records {
    class Workspace["bay.Workspace"] {
      repo, config, engine
      env, log, out
    }
    class Stack["bay.Stack"] {
      workspace, checkout, tree
      +Project()
      +Vars()
    }
    class Repo["worktree.Repo"]
    class Checkouts["worktree.Checkouts"]
    class Checkout["worktree.Checkout"] {
      path, branch, created, base
      dock, offset, modes
    }
    class State["worktree.State"]
  }
  namespace config {
    class Config["config.Config"]
    class Manifest["config.Manifest"]
  }
  namespace cargo {
    class Cargo["cargo.Item"] {
      kind, id, names, mode, dotenv, host
      ask, before, after, vars
      +Modes()
      +KeepBlocker(was, had, now)
    }
    class Kind["cargo.Kind"] {
      list, modes
      +Problem(name)
      +Clean(name)
    }
    class FileCargo["cargo.FileCargo"]
    class VolumeCargo["cargo.VolumeCargo"]
    class ServiceCargo["cargo.ServiceCargo"]
    class Files["cargo.Files"]
    class Rewrite["cargo.Render"]
  }
  namespace compose {
    class Compose["compose"]
    class Override["compose.Override"]
    class Ports["compose.Ports"]
  }
  namespace dock {
    class Dock["compose.DockByHash, compose.DockByStep"]
  }
  namespace engines {
    class BaseEngine["engine.Engine"]
    class Docker["engine.Docker"]
    class Podman["engine.Podman"]
  }
  namespace adapters {
    class Git["worktree.Git"]
    class Host["compose.Free"]
    class Bash["cargo.Shell"]
    class Exec["syscall.Exec"]
  }
  CLI ..> Workspace : opens
  Workspace ..> Stack : Stack, StackFor
  CLI ..> Commands : calls
  CLI ..> URLs : report prints the URLs
  CLI ..> Exec : bay exec
  CLI *-- Answers
  BaseWorkflow <|-- Commands
  BaseWorkflow *-- Context
  BaseWorkflow ..> BaseAction : runs in order
  BaseAction ..> Context : reads and writes
  Workspace *-- Repo
  Workspace *-- Config
  Workspace *-- BaseEngine
  Stack o-- Workspace
  Stack *-- Checkout
  Repo *-- Checkouts
  Repo *-- Git
  Checkouts ..> Checkout : finds
  Checkout ..> State : read from
  BaseAction ..> Dock : dock and offset, in step.StackPickDock
  Dock ..> Host : free ports, passed in by step.StackPickDock
  BaseAction ..> Bash : before and after commands, vars
  Config *-- Manifest
  Manifest *-- "*" Cargo
  Cargo --> Kind : its kind
  Kind <.. FileCargo : a value of
  Kind <.. VolumeCargo : a value of
  Kind <.. ServiceCargo : a value of
  BaseAction ..> Files : names and globs of files
  BaseAction ..> Rewrite : dotenv files
  BaseEngine <|-- Docker
  BaseEngine <|-- Podman
  BaseEngine ..> Compose : ComposeConfig
  Compose ..> Override
  Override ..> Ports
```

### How a command builds them

The same types, in the order a command builds them. Each numbered arrow is one call of `internal/cli/target.go` or of the workflow.

```mermaid
flowchart LR
  subgraph cli ["cli: talks to the person"]
    CLI["internal/cli"]
  end
  subgraph records ["records: what a command touches"]
    direction TB
    Workspace["bay.Workspace"]
    Repo["worktree.Repo"]
    Checkout["worktree.Checkout"]
    Stack["bay.Stack"]
  end
  subgraph config ["config: the .bay.yaml"]
    direction TB
    Config["config.Config"]
    Cargo["cargo.Item, per item"]
  end
  subgraph flow ["workflows and steps: the pipeline"]
    direction TB
    Workflow["a workflow of a command"]
    Action["its steps, in order"]
  end
  subgraph outside ["engines and adapters: the outside tools"]
    direction TB
    Docker["engine.Docker"]
    Git["worktree.Git"]
  end
  CLI -->|"1. finds the repo"| Repo
  CLI -->|"2. opens the workspace"| Workspace
  Repo -->|"3. main has the config"| Config
  Config --> Cargo
  Repo -->|"4. finds the checkout"| Checkout
  Workspace -->|"5. StackFor(checkout)"| Stack
  CLI -->|"6. calls with workspace and stack"| Workflow
  Workflow --> Action
  Action -->|"7. runs docker"| Docker
  Action -->|"7. runs git"| Git
  Workflow -->|"8. its state"| CLI
```

## The terms in each command

Each tree shows what one command builds, in the order it builds it, with the terms of the glossary. A child is built from its parent. The CLI opens the workspace once per run (`internal/cli/target.go`: the repo of the current directory, its config and the engine) and asks it for the stack with `workspace.Stack`. The examples use the orbit sandbox, whose Compose project is `orbit`.

`bay dock feat/warp-drive`: no stack at first. `workflow.WorktreePrepare` decides the dock, the offset and the modes, then `step.StackBuild` builds the stack of a checkout that does not exist yet. Every step after it works on that stack.

```text
bay dock feat/warp-drive
|- workspace                    repo, config, engine, env, log, out
   |- workflow                  workflow.BaysDock
      |- workflow               workflow.WorktreePrepare
      |  |- step                step.WorktreeFindTarget: state.Path, .worktrees/feat-warp-drive
      |  |- step                step.WorktreeCheckBranch, step.WorktreeFetchOrigin
      |  |- step                step.CargoResolveModes: state.Modes, such as db=share
      |  |- step                step.CargoResolveSources: state.Sources, the dock of each share@<dock>
      |  |- step                step.WorktreePickRef, step.WorktreeCheckRef
      |  |- step                step.CargoCheckSharedVolumes: main has each volume in mode share
      |  |- step                step.CargoCheckSharedServices
      |  |- step                step.StackPickDock: state.Dock 1, state.Offset
      |  |- step                step.StackBuild
      |     |- checkout feat/warp-drive  path, branch, dock, offset, modes, all from the state
      |        |- stack                  state.Stack
      |- workflow               workflow.WorktreeBuild: the worktree, the before commands, its files and its override
      |- workflow               workflow.NetworkUp: the network, and the services of main in mode share on it
      |- workflow               workflow.CargoCopy: the volumes in mode copy, then the after commands
```

Once `workflow.BaysDock` returns, the `report` of `internal/cli/lifecycle.go` prints the URLs.

`bay run feat/warp-drive`: `bay dock`, then the containers.

```text
bay run feat/warp-drive
|- workspace
   |- workflow                  workflow.BaysRun
      |- workflow               workflow.BaysDock: the tree above, up to state.Stack
      |- step                   step.ContainersStart: docker compose up -d --wait on that stack, up -d alone with --no-wait
```

`bay start feat/warp-drive`: the worktree exists, so the stack comes from its state file, as for `bay ps`.

```text
bay start feat/warp-drive
|- workspace
   |- checkout feat/warp-drive  repo.Checkouts.Find("feat/warp-drive"): dock, offset and modes of its state file
      |- stack
         |- workflow            workflow.BaysStart
            |- step             step.CargoCheckSharedVolumes: main has each volume in mode share
            |- step             step.CargoCheckSharedServices: each service in mode share runs where it comes from
            |- workflow         workflow.NetworkUp
            |  |- step          step.NetworkCreate: orbit-feat-warp-drive_bay, when a service is in mode share
            |  |- step          step.CargoConnectServices: the containers in mode share, of main or a source dock
            |- step             step.ContainersStart
```

Once `workflow.BaysStart` returns, the `report` of `internal/cli/lifecycle.go` prints the URLs.

`bay undock feat/warp-drive --remove-worktree`: the reverse of `bay dock`, on the stack of the state file.

```text
bay undock feat/warp-drive --remove-worktree
|- workspace
   |- checkout feat/warp-drive
      |- stack
         |- workflow            workflow.BaysUndock
            |- step             step.WorktreeCheckConsumers: no other dock shares an item from this one
            |- step             step.WorktreeCheckSafe: not main, no uncommitted changes, every commit on a remote
            |- step             step.CargoRunBeforeUndock: before.undock of each item
            |- workflow         workflow.ContainersRemove: docker compose down --remove-orphans
            |- workflow         workflow.CargoDrop: every volume of project orbit-feat-warp-drive
            |- workflow         workflow.NetworkDown: orbit-feat-warp-drive_bay
            |- step             step.CargoRunAfterUndock: after.undock of each item
            |- workflow         workflow.WorktreeRemove
               |- step          step.WorktreeRelease: the state file and the override
               |- step          step.WorktreeRemove: git worktree remove, then the branch
```

`bay ps feat/warp-drive`: one stack, the checkout of the branch.

```text
bay ps feat/warp-drive
|- repo                         worktree.FindRepo(cwd)
|- config                       config.For(repo.Main), which runs config.Load
|- engine                       engine.For(cfg.Engine)
|- workspace                    repo, config, engine, env, log, out
   |- checkout feat/warp-drive  repo.Checkouts.Find("feat/warp-drive")
      |- stack                  workspace.Stack("feat/warp-drive", cwd)
         |- workflow            workflow.ContainersList
            |- step             step.ContainersReadStates: the containers of project orbit-feat-warp-drive,
                                and with --share those of project orbit in mode share
         |- table               cli.ContainerTable of state.Containers
```

`bay print-urls`: no branch, so the checkout is the one of the current directory.

```text
bay print-urls
|- workspace                    repo, config, engine, env, log, out
   |- checkout                  repo.Checkouts.Find("", cwd)
      |- stack
         |- urls                cli.URLs: bay.Stack.Links, the TCP ports moved by the offset, with no workflow
```

`bay ls`: no stack. The step reads every checkout from the repo.

```text
bay ls
|- workspace
   |- workflow                  workflow.BaysList
      |- step                   step.ListReadCheckouts
      |  |- checkout main      main dock, offset 0
      |  |- checkout feat/a    dock 1, from its state file
      |  |- checkout feat/b    dock 2, from its state file
      |  |- checkout feat/c    no dock: git made it, no state file
      |- step                   step.ListWarnBroken: each worktree it skipped
      |- step                   step.ListWarnOrphans: each worktree with no state file but a project
   |- table                     cli.CheckoutTable of the state
```

`bay prune --yes`: no stack at first. Each candidate gets a stack of its own, and a `workflow.BaysUndock` runs on it.

```text
bay prune --yes
|- workspace
   |- workflow                  workflow.BaysPrune
      |- step                   step.PruneFindCandidates: repo.Checkouts.All, clean and merged
      |  |- checkout feat/a
      |  |- checkout feat/b
      |- step                   step.PruneListCandidates
      |- step                   step.PruneRemoveCandidates
         |- stack feat/a       workspace.StackFor(checkout)
         |  |- workflow        workflow.BaysUndock, as merged: the tree of bay undock --remove-worktree
         |- stack feat/b
            |- workflow        workflow.BaysUndock, as merged
```

Without `--yes`, `step.PruneRemoveCandidates` returns at once: the command lists the candidates and builds no stack.

## Steps with a side effect

Each makes one change to one resource of the checkout in `Stack` and implements `DryRun`. A resource bay creates and removes has one step for each, such as `step.NetworkCreate` and `step.NetworkRemove`.

| Step                         | Does                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Used in                                                   |
| ---------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| `step.WorktreeCreate`        | `git worktree add`, unless adopted, the state file with what it created, the exclude line of the override                                                                                                                                                                                                                                                                                                                                                                                          | `workflow.WorktreeBuild`                                  |
| `step.WorktreeWriteOverride` | Writes the Compose override: project, ports of the dock, scale 0 on services in `share` or `skip`, network, `share` volumes. Fails first on a port the offset moves outside 1 to 65535                                                                                                                                                                                                                                                                                                             | `workflow.WorktreeBuild`, `workflow.BaysResetKeepVolumes` |
| `step.WorktreeCheckOverride` | Checks that a plain `docker compose` in the worktree reads the override. Its `DryRun` does nothing                                                                                                                                                                                                                                                                                                                                                                                                 | `workflow.WorktreeBuild`, `workflow.BaysResetKeepVolumes` |
| `step.WorktreeWriteState`    | The modes of the stack into the state file, keeping the branch, dock, offset, base, owns and brought                                                                                                                                                                                                                                                                                                                                                                                               | `workflow.BaysResetKeepVolumes`                           |
| `step.WorktreeRelease`       | Removes the state file and the override, keeping the checkout and the hashes of `brought` in `bay-brought` next to the state file                                                                                                                                                                                                                                                                                                                                                                  | `workflow.WorktreeRemove`, `workflow.BaysReset`           |
| `step.CargoDropFiles`        | For `bay reset`, removes the files of `files` whose item changes mode, so `step.CargoBringFiles` brings them in the new mode                                                                                                                                                                                                                                                                                                                                                                       | `workflow.BaysReset`                                      |
| `step.WorktreeRemove`        | With `--remove-worktree`, or `Owned`, checks for work again and removes the worktree, then its branch: `-D` for a merged branch, one `bay dock` created, or `--force`, else `-d`. An `Owned` worktree with work stays, with a warning. A branch `bay dock` did not create stays. One `bay dock` created that the worktree left stays, with a warning                                                                                                                                               | `workflow.WorktreeRemove`, `workflow.BaysUndockReleased`  |
| `step.CargoBringFiles`       | Each entry of `cargo.files`: `share` links it to the file of main, `copy` copies it. A pair `{source, target}` writes `target`, which git must ignore: `share` links it to the `source` of main, `copy` copies the `source` of the worktree, or of main when the worktree has none. Records the sha256 of each copy in `brought` of the state file                                                                                                                                                 | `workflow.WorktreeBuild`, `workflow.BaysResetKeepVolumes` |
| `step.CargoRewriteFiles`     | Each entry of `cargo.files` with `dotenv: true`: the dotenv file (for a pair, its `source`) copied from the worktree or main, or created, its ports moved (with `host: true`, the host of each http URL too), `vars` set and the bay block appended. `step.CargoBringFiles` leaves these to it                                                                                                                                                                                                     | `workflow.WorktreeBuild`, `workflow.BaysResetKeepVolumes` |
| `step.CargoConnectServices`  | Connects each container in mode `share`, of main or of the dock it comes from, to the network, with the service name as alias. A service it starts first leaves each `_bay` network that no longer exists, and goes back on the network of each other dock that shares it, as in `step.CargoCheckSharedServices`                                                                                                                                                                                   | `workflow.NetworkUp`                                      |
| `step.CargoCopyVolumes`      | Creates and copies each volume in mode `copy` that main has, with the containers of main that use it stopped. A volume main lacks is skipped, so the worktree one starts empty. Its line counts the volumes it copied and the fresh ones that `docker compose up` creates: neither external, nor in mode `share`, nor there already. Then it names each one                                                                                                                                        | `workflow.CargoCopy`                                      |
| `step.CargoRunBefore`        | Runs the `before` commands of each cargo for `dock`, then for its mode, once the worktree exists and before any file                                                                                                                                                                                                                                                                                                                                                                               | `workflow.WorktreeBuild`                                  |
| `step.CargoRunAfter`         | Runs the `after` commands of each cargo for its mode, then for `dock`, once main is back up                                                                                                                                                                                                                                                                                                                                                                                                        | `workflow.CargoCopy`                                      |
| `step.CargoRunBeforeUndock`  | Runs the `before.undock` commands of each cargo before the containers go. A failure stops the command, a warning with `--force`                                                                                                                                                                                                                                                                                                                                                                    | `workflow.BaysUndock`, `workflow.BaysReset`               |
| `step.CargoRunAfterUndock`   | Runs the `after.undock` commands of each cargo once the project, its volumes and its network are gone. A failure is a warning                                                                                                                                                                                                                                                                                                                                                                      | `workflow.BaysUndock`, `workflow.BaysReset`               |
| `step.CargoDropVolumes`      | Removes every volume of the project, by name and by Compose label                                                                                                                                                                                                                                                                                                                                                                                                                                  | `workflow.CargoDrop`                                      |
| `step.NetworkCreate`         | Creates `<BAY_PROJECT>_bay` when a service is in mode `share`                                                                                                                                                                                                                                                                                                                                                                                                                                      | `workflow.NetworkUp`                                      |
| `step.NetworkRemove`         | Disconnects what is left on the network, running or stopped (`docker ps -a --filter network=`), then removes it                                                                                                                                                                                                                                                                                                                                                                                    | `workflow.NetworkDown`                                    |
| `step.ContainersStart`       | `docker compose up -d --wait`, through `engine.Engine.ComposeUp`, or `docker compose up -d` through `engine.Engine.ComposeUpNoWait` with `--no-wait` or `containers.wait: false` (`bay.State.NoWait`). In a worktree, without the variables of its `.env` (`bay.Stack.DotenvNames`). First takes its containers off each `_bay` network that no longer exists (`engine.Engine.MissingNetworks`). After the up, puts its running containers back on the network of each other dock that shares them | `workflow.BaysStart`, `workflow.BaysRun`                  |
| `step.ContainersStop`        | `docker compose stop`, which keeps the containers, after `engine.Engine.ContainerCount` counts them for its line. In a worktree, without the variables of its `.env`. Warns each dock that shares an item from it                                                                                                                                                                                                                                                                                  | `workflow.ContainersStop`                                 |
| `step.ContainersRemove`      | `docker compose down --remove-orphans`, or removal by label with `--force`, after `engine.Engine.ContainerCount` counts them for its line. In a worktree, without the variables of its `.env`                                                                                                                                                                                                                                                                                                      | `workflow.ContainersRemove`                               |

## Steps with no side effect

Each reads or checks, creates nothing, and implements no `DryRun`, so `Run` runs under `--dry-run`. Exception: `step.WorktreeFetchOrigin` updates the `origin/*` refs, which the plan needs.

| Step                            | Does                                                                                                                                                                                                                                                                                                                                                                        | Writes                        | Used in                                                                                                 |
| ------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------- | ------------------------------------------------------------------------------------------------------- |
| `step.WorktreeFindTarget`       | The directory of the worktree: the one that has the branch, wherever it is, or a new one in `.worktrees/`. Fails on a bad name or target, before the fetch and the questions                                                                                                                                                                                                | `state.Path`                  | `workflow.WorktreePrepare`                                                                              |
| `step.WorktreeFetchOrigin`      | `git fetch origin`                                                                                                                                                                                                                                                                                                                                                          | remote-tracking refs only     | `workflow.WorktreePrepare`                                                                              |
| `step.WorktreePickRef`          | The local branch, then the branch on origin, then a new branch from the base                                                                                                                                                                                                                                                                                                | `state.Ref`, `state.GitAdd`   | `workflow.WorktreePrepare`                                                                              |
| `step.WorktreeCheckBranch`      | The branch is free in every checkout but the one adopted                                                                                                                                                                                                                                                                                                                    | nothing                       | `workflow.WorktreePrepare`                                                                              |
| `step.WorktreeCheckRef`         | The ref does not commit the override                                                                                                                                                                                                                                                                                                                                        | nothing                       | `workflow.WorktreePrepare`                                                                              |
| `step.WorktreeCheckSafe`        | Refuses main. With `--remove-worktree` and without `--force`, refuses uncommitted changes and commits on no remote. With neither flag, marks a worktree `bay dock` created as `Owned`. Sets `KeepBranch` for a branch `bay dock` did not create, under any flag. `merged` makes the commits safe. With `--dry-run`, then says that nothing goes                             | nothing                       | `workflow.BaysUndock`                                                                                   |
| `step.WorktreeCheckConsumers`   | Refuses a dock that other docks share an item from, naming each one and its items. With `--force`, warns with the names instead. A dock in `state.Pruning` counts no more. `Kept`, for `--keep-volumes`, counts only an item that leaves `fresh`                                                                                                                            | nothing                       | `workflow.BaysUndock`, `workflow.BaysReset`                                                             |
| `step.CargoResolveModes`        | The mode of each cargo: `--inherit` and `--inherits`, then the question, then the config                                                                                                                                                                                                                                                                                    | `state.Modes`                 | `workflow.WorktreePrepare`                                                                              |
| `step.CargoResolveSources`      | The dock of each `<id>=share@<dock>`, followed once to the dock that runs the item `fresh` or to main. `bay reset` keeps the source of an item that stays in `share`                                                                                                                                                                                                        | `state.Sources`               | `workflow.WorktreePrepare`, `workflow.BaysReset`, `workflow.BaysResetKeepVolumes`                       |
| `step.CargoKeepModes`           | The modes of a worktree for the current config: `--inherit` and `--inherits`, then the state file, then the question or the config. Refuses a move that needs data or `before` or `after` commands                                                                                                                                                                          | `state.Modes`, `state.Stack`  | `workflow.BaysResetKeepVolumes`                                                                         |
| `step.WorktreeCheckReset`       | Refuses main and keeps the checkout in `Reset`, which `bay dock` adopts by its path, with its dock, offset, project and base                                                                                                                                                                                                                                                | `state.Reset`, `state.Branch` | `workflow.BaysReset`                                                                                    |
| `step.CargoConfirmDrop`         | Asks before it removes the containers and the volumes, once the checks of `bay dock` passed, and keeps the volumes it named. With `--dry-run`, says that nothing goes                                                                                                                                                                                                       | `state.DropVolumes`           | `workflow.BaysReset`                                                                                    |
| `step.CargoCheckSharedVolumes`  | Main has each volume in mode `share`, from `state.Modes` or the modes of the checkout. A volume that a service in mode `share` mounts in main counts as there                                                                                                                                                                                                               | nothing                       | `workflow.WorktreePrepare`, `workflow.BaysReset`, `workflow.BaysResetKeepVolumes`, `workflow.BaysStart` |
| `step.CargoCheckSharedServices` | Each service in mode `share` runs in main or in the dock it comes from, or starts there, before anything is made. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists, and after it puts them back on the network of each other dock that shares them. Without `state.Modes`, the modes and sources of the checkout | nothing                       | `workflow.WorktreePrepare`, `workflow.BaysReset`, `workflow.BaysResetKeepVolumes`                       |
| `step.StackPickDock`            | The lowest dock from 1 that no worktree uses, and the port offset: hashed or from the dock, with every port free                                                                                                                                                                                                                                                            | `state.Dock`, `state.Offset`  | `workflow.WorktreePrepare`                                                                              |
| `step.StackBuild`               | The `bay.Stack` of a new worktree. With `--dry-run`, exports the ref into `state.Export`, the directory `workflow.BaysDock` gives it                                                                                                                                                                                                                                        | `state.Stack`                 | `workflow.WorktreePrepare`                                                                              |
| `step.NetworkCheckLinkable`     | Refuses main, which has nothing to link                                                                                                                                                                                                                                                                                                                                     | nothing                       | `workflow.BaysLink`                                                                                     |

## Workflows of steps

| Workflow                    | Runs                                                                                                                                                                                                                                                                                               | Used in                                                        |
| --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `workflow.WorktreePrepare`  | `step.WorktreeFindTarget`, `step.WorktreeCheckBranch`, `step.WorktreeFetchOrigin`, `step.CargoResolveModes`, `step.CargoResolveSources`, `step.WorktreePickRef`, `step.WorktreeCheckRef`, `step.CargoCheckSharedVolumes`, `step.CargoCheckSharedServices`, `step.StackPickDock`, `step.StackBuild` | `workflow.BaysDock`                                            |
| `workflow.WorktreeBuild`    | `step.WorktreeCreate`, `step.CargoRunBefore`, `step.CargoBringFiles`, `step.CargoRewriteFiles`, `step.WorktreeWriteOverride`, `step.WorktreeCheckOverride`                                                                                                                                         | `workflow.BaysDock`                                            |
| `workflow.NetworkUp`        | `step.NetworkCreate`, `step.CargoConnectServices`                                                                                                                                                                                                                                                  | `workflow.BaysDock`, `workflow.BaysStart`, `workflow.BaysLink` |
| `workflow.CargoCopy`        | `step.CargoCopyVolumes`, `step.CargoRunAfter`                                                                                                                                                                                                                                                      | `workflow.BaysDock`                                            |
| `workflow.ContainersRemove` | `step.ContainersRemove`                                                                                                                                                                                                                                                                            | `workflow.BaysUndock`                                          |
| `workflow.ContainersStop`   | `step.ContainersStop`                                                                                                                                                                                                                                                                              | `workflow.BaysUndock`, `bay stop`                              |
| `workflow.CargoDrop`        | `step.CargoDropVolumes`                                                                                                                                                                                                                                                                            | `workflow.BaysUndock`                                          |
| `workflow.NetworkDown`      | `step.NetworkRemove`                                                                                                                                                                                                                                                                               | `workflow.BaysUndock`                                          |
| `workflow.WorktreeRemove`   | `step.WorktreeRelease`, `step.WorktreeRemove`                                                                                                                                                                                                                                                      | `workflow.BaysUndock`                                          |

## Steps of prune, ls and ps

| Step                         | Does                                                                                                                                                                                          | Writes                                                                   | Used in                   |
| ---------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | ------------------------- |
| `step.PruneFindCandidates`   | Clean worktrees whose branch is merged into the base, or squash merged with its upstream gone. Keeps, with a warning, a source of a dock that stays, and puts each consumer before its source | `state.Candidates`                                                       | `workflow.BaysPrune`      |
| `step.PruneListCandidates`   | Prints each candidate, or that there is nothing to prune                                                                                                                                      | nothing                                                                  | `workflow.BaysPrune`      |
| `step.PruneRemoveCandidates` | With `--yes`, runs `workflow.BaysUndock` on each candidate as merged. A failure goes to `err`, so the CLI exits 1                                                                             | `state.Failed`                                                           | `workflow.BaysPrune`      |
| `step.ListReadCheckouts`     | Main and the docked worktrees, with `--all` the others too, every container, and with `--volumes` the volume sizes, for `cli.CheckoutTable`                                                   | `state.Checkouts`, `state.Undocked`, `state.ContainersOf`, `state.Sizes` | `workflow.BaysList`       |
| `step.ListWarnBroken`        | Warns of each worktree the table skipped for a broken state file                                                                                                                              | nothing                                                                  | `workflow.BaysList`       |
| `step.ListWarnOrphans`       | Warns of each worktree with no state file whose Compose project, by the name bay would give it and owned by no docked checkout, has containers                                                | nothing                                                                  | `workflow.BaysList`       |
| `step.ContainersReadStates`  | Each container of the checkout, then with `share` those it shares, of main or of the dock of each source, for `cli.ContainerTable`                                                            | `state.Containers`                                                       | `workflow.ContainersList` |

## Workflows of commands

`bay env`, `bay exec`, `bay print-urls`, `bay inspect`, `bay init` and `bay version` run no workflow: the first three read the `bay.Stack`, `bay inspect` reads the state file, or on main the state files of every dock, and `bay init` reads `docker compose config` of main and writes `config.Draft`. `workflow.BaysDock` and `workflow.BaysRun` use `workflow.BaysCleanupHint`: once `workflow.WorktreeBuild` ran, an error keeps the worktree and says how to remove it.

| Workflow                        | Runs                                                                                                                                                                                                                                                                                                             | File                 |
| ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------- |
| `workflow.BaysDock`             | `workflow.WorktreePrepare`, `workflow.WorktreeBuild`, `workflow.NetworkUp`, `workflow.CargoCopy`                                                                                                                                                                                                                 | `docs/cli/dock.md`   |
| `workflow.BaysReset`            | `step.WorktreeCheckReset`, `step.WorktreeCheckConsumers`, `step.CargoRunBeforeUndock`, `workflow.ContainersRemove`, `workflow.CargoDrop`, `workflow.NetworkDown`, `step.CargoRunAfterUndock`, `step.WorktreeRelease`, `workflow.BaysDock`                                                                        | `docs/cli/reset.md`  |
| `workflow.BaysResetKeepVolumes` | `step.CargoKeepModes`, `step.WorktreeCheckConsumers`, `step.CargoResolveSources`, `step.CargoCheckSharedVolumes`, `step.CargoCheckSharedServices`, `step.CargoBringFiles`, `step.CargoRewriteFiles`, `step.WorktreeWriteOverride`, `step.WorktreeCheckOverride`, `step.WorktreeWriteState`, `workflow.NetworkUp` | `docs/cli/reset.md`  |
| `workflow.BaysRun`              | `workflow.BaysDock`, `step.ContainersStart`                                                                                                                                                                                                                                                                      | `docs/cli/run.md`    |
| `workflow.BaysStart`            | `step.CargoCheckSharedVolumes`, `step.CargoCheckSharedServices`, `workflow.NetworkUp`, `step.ContainersStart`                                                                                                                                                                                                    | `docs/cli/start.md`  |
| `workflow.BaysUndock`           | `step.WorktreeCheckConsumers`, `step.WorktreeCheckSafe`, `step.CargoRunBeforeUndock`, `workflow.ContainersRemove`, `workflow.CargoDrop`, `workflow.NetworkDown`, `step.CargoRunAfterUndock`, `workflow.WorktreeRemove`                                                                                           | `docs/cli/undock.md` |
| `workflow.BaysUndockReleased`   | `step.WorktreeCheckSafe`, `step.WorktreeRemove`, for `bay undock --remove-worktree` on a worktree that `bay undock` left                                                                                                                                                                                         | `docs/cli/undock.md` |
| `workflow.BaysPrune`            | `step.PruneFindCandidates`, `step.PruneListCandidates`, `step.PruneRemoveCandidates`                                                                                                                                                                                                                             | `docs/cli/prune.md`  |
| `workflow.BaysList`             | `step.ListReadCheckouts`, `step.ListWarnBroken`, `step.ListWarnOrphans`                                                                                                                                                                                                                                          | `docs/cli/ls.md`     |
| `workflow.ContainersList`       | `step.ContainersReadStates`                                                                                                                                                                                                                                                                                      | `docs/cli/ps.md`     |
| `workflow.BaysLink`             | `step.NetworkCheckLinkable`, `step.CargoCheckSharedServices`, `workflow.NetworkUp`                                                                                                                                                                                                                               | `docs/cli/link.md`   |

## How the config loads

Every command loads the config through `config.Load`, which runs no workflow: `config.Parse` parses the file, `config.Validate` checks it and returns every error at once, and `config.Build` builds the `config.Config` with the defaults of the optional keys. `docs/cli/README.md` says where.
