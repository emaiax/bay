# Steps and workflows

This file lists every step of `internal/workflow/step/` and every workflow of `internal/workflow/`: what each does and where it runs. When this file and the code disagree, the code wins: fix this file in the same PR. `docs/cli/README.md` maps each command to its workflow and its file in `docs/cli/`. `docs/go.md` covers `pipeline.Step[T]` and how a step runs with `--dry-run`. `docs/pipelines.html` draws the same map in a browser: open it and select a command, a workflow or a step to see what it runs and what runs it. `internal/workflow/pipelines_test.go` checks its JSON block against the workflows, so a PR that changes a workflow or a step updates the page too.

A workflow is a `pipeline.WorkflowConfig[T]`, a value like a step, that runs steps or other workflows in a fixed order, on a typed state struct `T`. In `internal/workflow` each one is a `run.Workflow` variable, all of them in `workflows.go`. Every step implements `pipeline.Step[T]`. The runner traces both: it logs `start`, `end` and `fail` of each at `debug`, and `cli.Run` hands the state to `pipeline.Debug` for the `.bay.env` of `--debug`. A step does its work in `Run`. A failing step returns a `bay.Error`, or a `config.Error` for the config, and the runner of `pipeline.WorkflowConfig[T]` appends `Done:`, the labels of the steps with a side effect that finished: `worktree create` for `worktree.Create`. Steps are grouped by resource, one package each under `internal/workflow/step` (`worktree`, `cargo`, `network`, ...), which holds the steps that change it and the ones that decide or check something about it. Workflows keep the resource as the prefix of their name (`WorktreePrepare`, `CargoCopy`, `NetworkUp`).

`cargo.RunBefore` and `cargo.RunAfter` run the `before` and `after` commands of each item on dock, and `cargo.RunBeforeUndock` and `cargo.RunAfterUndock` those of `undock`: the only commands of the config that `bay` runs. They share `runHooks` and `planHooks` of `internal/workflow/step/cargo/run_commands.go`.

## Glossary

Each term names a type or a value of the code. `docs/spec/README.md`, section Terms, defines the terms of behavior (main, worktree, dock, item, mode) for the user. This table says where each one lives in the code.

| Term     | Code                                                                                     | Meaning                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| -------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| repo     | `git.Repo`, `bay.Repo`                                                                   | The git repo of the current directory, found through `git rev-parse --git-common-dir`. `git.Repo` runs every git command on the whole repo, without the variables of a git hook such as `GIT_DIR`. `bay.Repo` adds what bay reads from it: its docks and its Compose files                                                                                                                                                                                                                                 |
| main     | `git.Repo.MainPath`, `bay.Repo.MainDock`                                                 | The main worktree of the repo: the directory of its `.git`, or the top of the worktree that git gives in a submodule or with a separate git dir. A bare repo keeps the parent of its git dir. In a worktree of a separate git dir, git cannot tell, and bay asks to run from main. Always dock 0, the main dock, with the ports of the Compose files                                                                                                                                                       |
| worktree | `git.Worktree`                                                                           | A git worktree, main or linked, as `git worktree list` shows it: path, branch, commit, detached HEAD. A worktree with no state file is only a worktree: `bay ls --all` lists it, and `bay dock` adopts it                                                                                                                                                                                                                                                                                                  |
| dock     | `bay.Dock`                                                                               | A worktree that bay docked: the `git.Worktree` and the record of its state file, with created, slot, offset, modes, sources and base. Main is dock 0, with no state file. `bay.Repo.Find` finds one by branch, by `BAY_NAME`, by dock number or by the current directory                                                                                                                                                                                                                                   |
| state    | `run.State`, the `T` of `pipeline.WorkflowConfig[T]`                                     | What one workflow carries from step to step: `Hangar`, `Cargo`, `Hooks`, `Force`, and one group per resource the steps work on: the CLI sets the fields of its flags and the steps write the rest: the worktree steps `Worktree`, the cargo steps `Items`, the container steps `Containers`, and the dock steps `Ports`, `Prune` and `Listing`. `run.NewState` makes one, and the state points to the hangar, which outlives it: `bay prune` runs one per candidate. `docs/cli/README.md` lists its fields |
| slot     | `bay.Dock.Slot`, `dock.SlotByHash`, `dock.SlotByStep`                                    | The number of a dock: 0 for main, 1 to 99 for worktrees. Logs print it as `dock <n>`, and `dock write state` as `docked at slot <n>`. The state file keeps it as `dock`. With `ports.offset: step`, it also sets the offset                                                                                                                                                                                                                                                                                |
| offset   | `bay.Dock.Offset`, `bay.Cargo.Offset`, `dock.SlotByHash`, `dock.SlotByStep`              | How far a worktree moves every port of main, kept in its state file: a hash of the project and the name by default, `dock * step` with `ports.offset: step`. 0 on main                                                                                                                                                                                                                                                                                                                                     |
| project  | `bay.Cargo.Project`, `bay.Dock.Project`                                                  | The Compose project of a worktree: `<project>` on main, `<project>-<BAY_NAME>` on a worktree. Every container, volume and network bay touches carries its label                                                                                                                                                                                                                                                                                                                                            |
| override | `dock.Override`                                                                          | `docker-compose.override.yml` in a worktree: project name, shifted ports, `scale: 0` on services in `share` or `skip`, the network, the volumes in `share`                                                                                                                                                                                                                                                                                                                                                 |
| hangar   | `bay.Hangar`                                                                             | What every dock of the repo shares, and no worktree changes: repo, config, engine, env, console. The CLI builds one per command                                                                                                                                                                                                                                                                                                                                                                            |
| cargo    | `bay.Cargo`                                                                              | The cargo of a dock: the items of the manifest with the modes of the dock, and the Compose project they run in, with its network, ports, URLs and variables. `bay.Hangar.Load` gives the one of a dock. Under `bay dock --dry-run`, it reads the files of the ref from a preview, as the worktree does not exist yet                                                                                                                                                                                       |
| engine   | `engine.Engine`, `engine.Docker`, `engine.Podman`, `engine.For`                          | The container engine, picked by `engine:` in the config through `engine.For`. The rest of bay calls only the methods of the interface `engine.Engine`, and each engine is a struct that implements it                                                                                                                                                                                                                                                                                                      |
| config   | `config.Config`                                                                          | `.bay.yaml` or `.bay.json` of main, or `~/.config/bay/<repo>.yaml`, parsed, checked and built by `config.Load`                                                                                                                                                                                                                                                                                                                                                                                             |
| schema   | `config.validateFile`                                                                    | The validator rules of one part of the config, in pure Go. `config.Load` runs them all and reports every error at once. `docs/cli/README.md` lists them                                                                                                                                                                                                                                                                                                                                                    |
| item     | `cargo.Item`, `cargo.Kind`, `cargo.FileCargo`, `cargo.VolumeCargo`, `cargo.ServiceCargo` | One item of `files`, `volumes` or `services`, with its mode. Its `cargo.Kind`, one of the three, knows the modes and the names it accepts                                                                                                                                                                                                                                                                                                                                                                  |
| manifest | `config.CargoManifest`, as `config.Config.Cargo`                                         | Every cargo of the config, files, volumes and services in that order. `bay.Cargo.Cargo(list)` gives the cargo of one list with the mode of the dock                                                                                                                                                                                                                                                                                                                                                        |
| step     | `pipeline.StepConfig[T]`                                                                 | A step that does one thing: one change to one resource, or one check or print. It defines what it does under `--dry-run`                                                                                                                                                                                                                                                                                                                                                                                   |
| workflow | `pipeline.WorkflowConfig[T]`                                                             | A pipeline that runs steps and other workflows in a fixed order. Each command runs one, except `bay init`, `bay switch`, `bay env`, `bay print-urls`, `bay inspect`, `bay version`, `bay help`, `bay events` and `bay exec`                                                                                                                                                                                                                                                                                |
| dry run  | `pipeline.StepConfig[T].Plan`                                                            | `--dry-run`: each step runs its `Plan` instead of `Run`. A step with `ReadOnly` only reads, so it runs `Run` as is                                                                                                                                                                                                                                                                                                                                                                                         |
| adopt    | `state.Worktree.Adopt`                                                                   | `bay dock` on a branch that a git worktree already holds: bay writes the state file and the override there instead of creating a worktree                                                                                                                                                                                                                                                                                                                                                                  |

## The main types

From the CLI down to the workflows: what each type holds, and the group of `internal/` it lives in. The groups are those of `docs/go.md`. The steps stay out, since each command file of `docs/cli/` draws its own. An arrow with a filled diamond means the type holds the other for its whole life, a dotted arrow that it only reads or builds one.

```mermaid
classDiagram
  direction LR
  namespace cli {
    class CLI["internal/cli"] {
      +openHangar()
      +cargo(branch)
      +create(flow, branch)
      +report(state)
    }
    class URLs["cli.urls"]
  }
  namespace workflows_and_steps {
    class BaseWorkflow["pipeline.WorkflowConfig[T]"]
    class Commands["workflows of commands"] {
      workflow.DockCreate, workflow.DockRun, workflow.DockReset, workflow.DockResetKeepVolumes
      workflow.DockStart, workflow.DockRemove, workflow.DockRemoveReleased
      workflow.DockPrune, workflow.DockList, workflow.DockLink, workflow.ContainerList, workflow.ContainerStop
    }
    class BaseAction["pipeline.Step[T]"]
    class Context["run.State"] {
      hangar, cargo, console, hooks, force
      worktree, items, ports
      containers, prune, listing
    }
  }
  namespace records {
    class Hangar["bay.Hangar"] {
      repo, config, engine
      env, console
    }
    class Stack["bay.Cargo"] {
      hangar, dock
      +Project()
      +Vars()
    }
    class Repo["bay.Repo"] {
      +MainDock()
      +Find(arg, cwd)
      +List()
    }
    class Dock["bay.Dock"] {
      git.Worktree
      created, base
      slot, offset, modes, sources
    }
    class State["bay.StateFile"]
    class Answers["bay.Answers"]
  }
  namespace config {
    class Config["config.Config"]
    class Manifest["config.CargoManifest"]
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
    class Override["dock.Override"]
    class Ports["dock.Moved"]
  }
  namespace dock {
    class Slot["dock.SlotByHash, dock.SlotByStep"]
  }
  namespace engines {
    class BaseEngine["engine.Engine"]
    class Docker["engine.Docker"]
    class Podman["engine.Podman"]
  }
  namespace adapters {
    class GitRepo["git.Repo"]
    class GitWorktree["git.Worktree"]
    class Host["dock.Free"]
    class Bash["cargo.Shell"]
    class Exec["syscall.Exec"]
  }
  CLI ..> Hangar : opens
  Hangar ..> Stack : Load(dock)
  CLI ..> Commands : calls
  CLI ..> URLs : report prints the URLs
  CLI ..> Exec : bay exec
  CLI *-- Answers
  BaseWorkflow <|-- Commands
  BaseWorkflow *-- Context
  BaseWorkflow ..> BaseAction : runs in order
  BaseAction ..> Context : reads and writes
  Hangar *-- Repo
  Hangar *-- Config
  Hangar *-- BaseEngine
  Stack o-- Hangar
  Stack *-- Dock
  Repo *-- GitRepo
  Repo ..> Dock : finds
  Dock *-- GitWorktree
  Dock ..> State : read from
  BaseAction ..> Slot : slot and offset, in dock.PickSlot
  Slot ..> Host : free ports, passed in by dock.PickSlot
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
    Hangar["bay.Hangar"]
    Repo["bay.Repo"]
    Dock["bay.Dock"]
    Stack["bay.Cargo"]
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
    Git["internal/git"]
  end
  CLI -->|"1. finds the repo"| Repo
  CLI -->|"2. opens the hangar"| Hangar
  Repo -->|"3. main has the config"| Config
  Config --> Cargo
  Repo -->|"4. finds the dock"| Dock
  Hangar -->|"5. Load(dock)"| Stack
  CLI -->|"6. calls with hangar and cargo"| Workflow
  Workflow --> Action
  Action -->|"7. runs docker"| Docker
  Action -->|"7. runs git"| Git
  Workflow -->|"8. its state"| CLI
```

## The terms in each command

Each tree shows what one command builds, in the order it builds it, with the terms of the glossary. A child is built from its parent. The CLI opens the hangar once per run (`internal/cli/target.go`: the repo of the current directory, its config and the engine) and asks it for the dock with `hangar.Dock`, then for its cargo with `hangar.Load`. The examples use the orbit sandbox, whose Compose project is `orbit`.

`bay dock feat/warp-drive`: no dock at first. `workflow.WorktreePrepare` decides the dock, the offset and the modes, then `dock.Build` builds the dock of a worktree that does not exist yet. Every step after it works on that dock.

```text
bay dock feat/warp-drive
|- hangar                       repo, config, engine, env
   |- workflow                  workflow.DockCreate
      |- workflow               workflow.WorktreePrepare
      |  |- step                worktree.FindTarget: state.Worktree.Path, .worktrees/orbit-feat-warp-drive
      |  |- step                worktree.CheckBranch, worktree.FetchOrigin
      |  |- step                cargo.ResolveModes: state.Items.Modes, such as db=share
      |  |- step                cargo.ResolveSources: state.Items.Sources, the dock of each share@<dock>
      |  |- step                worktree.PickRef, worktree.CheckRef
      |  |- step                cargo.CheckSharedVolumes: main has each volume in mode share
      |  |- step                cargo.CheckStoppedServices: state.Items.Stopped, the services in mode share that do not run
      |  |- step                cargo.StartServices: starts them where they come from
      |  |- step                dock.PickSlot: state.Ports.Slot 1, state.Ports.Offset
      |  |- step                dock.Build
      |     |- dock feat/warp-drive      path, branch, slot, offset, modes, all from the state
      |        |- cargo                  hangar.Load(dock), into state.Cargo
      |- workflow               workflow.WorktreeBuild: the worktree, the before commands, its files and its override
      |- workflow               workflow.NetworkUp: the network, and the services of main in mode share on it
      |- workflow               workflow.CargoCopy: the volumes in mode copy, then the after commands
```

Once `workflow.DockCreate` returns, the `report` of `internal/cli/lifecycle.go` prints the URLs.

`bay run feat/warp-drive`: `bay dock`, then the containers.

```text
bay run feat/warp-drive
|- hangar
   |- workflow                  workflow.DockRun
      |- workflow               workflow.DockCreate: the tree above, up to state.Cargo
      |- workflow               workflow.ContainerUp
         |- step                network.DisconnectMissing: the containers off each _bay network that is gone
         |- step                container.Start: docker compose up -d --wait on that stack, up -d alone with --no-wait
         |- step                network.ReconnectDocks: the containers back on the network of each dock that shares them
```

`bay start feat/warp-drive`: the worktree exists, so the dock comes from its state file, as for `bay ps`.

```text
bay start feat/warp-drive
|- hangar
   |- dock feat/warp-drive      hangar.Dock, through repo.Find("feat/warp-drive"): slot, offset and modes of its state file
      |- cargo                  hangar.Load(dock)
         |- workflow            workflow.DockStart
            |- step             cargo.CheckSharedVolumes: main has each volume in mode share
            |- workflow         workflow.NetworkUp
            |  |- step          cargo.CheckStoppedServices: each service in mode share runs where it comes from
            |  |- step          cargo.StartServices: starts those that do not
            |  |- step          network.Create: orbit-feat-warp-drive_bay, when a service is in mode share
            |  |- step          cargo.ConnectServices: the containers in mode share, of main or a source dock
            |- workflow         workflow.ContainerUp
               |- step          network.DisconnectMissing
               |- step          container.Start
               |- step          network.ReconnectDocks
```

Once `workflow.DockStart` returns, the `report` of `internal/cli/lifecycle.go` prints the URLs.

`bay undock feat/warp-drive --remove-worktree`: the reverse of `bay dock`, on the dock of the state file.

```text
bay undock feat/warp-drive --remove-worktree
|- hangar
   |- dock feat/warp-drive
      |- cargo
         |- workflow            workflow.DockRemove
            |- step             worktree.CheckConsumers: no other dock shares an item from this one
            |- step             worktree.CheckSafe: not main, no uncommitted changes, every commit on a remote
            |- step             cargo.RunBeforeUndock: before.undock of each item
            |- workflow         workflow.ContainerRemove: docker compose down --remove-orphans
            |- workflow         workflow.CargoDrop: every volume of project orbit-feat-warp-drive
            |- workflow         workflow.NetworkDown: orbit-feat-warp-drive_bay
            |- step             cargo.RunAfterUndock: after.undock of each item
            |- workflow         workflow.WorktreeRemove
               |- step          dock.Release: the state file and the override
               |- step          worktree.Remove: git worktree remove, then the branch
```

`bay ps feat/warp-drive`: one dock, the one of the branch.

```text
bay ps feat/warp-drive
|- repo                         bay.FindRepo(cwd, env)
|- config                       config.For(repo.MainPath, home), which runs config.Load
|- engine                       engine.For(cfg.Engine)
|- hangar                       repo, config, engine, env
   |- dock feat/warp-drive      hangar.Dock("feat/warp-drive", cwd), through repo.Find
      |- cargo                  hangar.Load(dock)
         |- workflow            workflow.ContainerList
            |- step             container.ReadStates: the containers of project orbit-feat-warp-drive,
                                and with --share those of project orbit in mode share
         |- table               cli.containerTable of state.Containers.Rows
```

`bay print-urls`: no branch, so the dock is the one of the current directory.

```text
bay print-urls
|- hangar                       repo, config, engine, env
   |- dock                      hangar.Dock("", cwd), through repo.Find
      |- cargo                  hangar.Load(dock)
         |- urls                cli.urls: bay.Cargo.Links, the TCP ports moved by the offset, with no workflow
```

`bay ls`: no dock. The step reads every worktree from the repo.

```text
bay ls
|- hangar
   |- workflow                  workflow.DockList
      |- step                   dock.Read
      |  |- dock main          repo.MainDock: dock 0, offset 0
      |  |- dock feat/a        repo.List: dock 1, from its state file
      |  |- dock feat/b        repo.List: dock 2, from its state file
      |  |- worktree feat/c    repo.List: no state file, a git.Worktree, listed with --all
      |- step                   dock.WarnBroken: each worktree it skipped
      |- step                   dock.WarnOrphans: each worktree with no state file but a project
   |- table                     cli.dockTable of the state
```

`bay prune --yes`: no cargo at first. Each candidate dock gets its cargo, and a `workflow.DockRemove` runs on it.

```text
bay prune --yes
|- hangar
   |- workflow                  workflow.DockPrune
      |- step                   dock.FindPrunable: repo.Docks, clean and merged
      |  |- dock feat/a
      |  |- dock feat/b
      |- step                   dock.ListPrunable
      |- step                   dock.RemovePrunable
         |- cargo feat/a       hangar.Load(dock)
         |  |- workflow        workflow.DockRemove, as merged: the tree of bay undock --remove-worktree
         |- cargo feat/b
            |- workflow        workflow.DockRemove, as merged
```

Without `--yes`, `dock.RemovePrunable` returns at once: the command lists the candidates and loads no cargo.

## Steps with a side effect

Each makes one change to one resource of the dock in `state.Cargo` and defines `Plan`. A resource bay creates and removes has one step for each, such as `network.Create` and `network.Remove`.

| Step                        | Does                                                                                                                                                                                                                                                                                                                                                                                                             | Used in                                                                                                 |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `worktree.Create`           | `git worktree add`, unless adopted, and the exclude line of the override                                                                                                                                                                                                                                                                                                                                         | `workflow.WorktreeBuild`                                                                                |
| `dock.WriteState`           | The state file of the dock: slot, offset, modes, sources, base, and what bay dock created. Under `--keep-volumes`, only the modes and sources                                                                                                                                                                                                                                                                    | `workflow.WorktreeBuild`, `workflow.DockResetKeepVolumes`                                               |
| `dock.Release`              | Removes the state file and the override, keeping the worktree and the hashes of `brought` in `bay-brought` next to the state file                                                                                                                                                                                                                                                                                | `workflow.DockReset`, `workflow.WorktreeRemove`                                                         |
| `cargo.DropFiles`           | For `bay reset`, removes the files of `files` whose item changes mode, so `cargo.BringFiles` brings them in the new mode                                                                                                                                                                                                                                                                                         | `workflow.DockReset`                                                                                    |
| `worktree.Remove`           | With `--remove-worktree`, or `Owned`, checks for work again and removes the worktree, then its branch: `-D` for a merged branch, one `bay dock` created, or `--force`, else `-d`. An `Owned` worktree with work stays, with a warning. A branch `bay dock` did not create stays. One `bay dock` created that the worktree left stays, with a warning                                                             | `workflow.DockRemoveReleased`, `workflow.WorktreeRemove`                                                |
| `cargo.BringFiles`          | Each entry of `cargo.files`: `share` links it to the file of main, `copy` copies it. A pair `{source, target}` writes `target`, which git must ignore: `share` links it to the `source` of main, `copy` copies the `source` of the worktree, or of main when the worktree has none. Records the sha256 of each copy in `brought` of the state file                                                               | `workflow.DockResetKeepVolumes`, `workflow.WorktreeBuild`                                               |
| `cargo.RewriteFiles`        | Each entry of `cargo.files` with `dotenv: true`: the dotenv file (for a pair, its `source`) copied from the worktree or main, or created, its ports moved (with `host: true`, the host of each http URL too), `vars` set and the bay block appended. `cargo.BringFiles` leaves these to it                                                                                                                       | `workflow.DockResetKeepVolumes`, `workflow.WorktreeBuild`                                               |
| `dock.WriteOverride`        | Writes the Compose override: project, ports of the dock, scale 0 on services in `share` or `skip`, network, `share` volumes. Fails first on a port the offset moves outside 1 to 65535                                                                                                                                                                                                                           | `workflow.DockResetKeepVolumes`, `workflow.WorktreeBuild`                                               |
| `dock.CheckOverride`        | Checks that a plain `docker compose` in the worktree reads the override. Its `Plan` does nothing                                                                                                                                                                                                                                                                                                                 | `workflow.DockResetKeepVolumes`, `workflow.WorktreeBuild`                                               |
| `cargo.ConnectServices`     | Connects each container in mode `share`, of main or of the dock it comes from, to the network, with the service name as alias. `cargo.StartServices` starts any that did not run, before it                                                                                                                                                                                                                      | `workflow.NetworkUp`                                                                                    |
| `cargo.CopyVolumes`         | Creates and copies each volume in mode `copy` that main has, with the containers of main that use it stopped: it names each one, `[stopped]` and then `[running]`. A volume main lacks is skipped, so the worktree one starts empty. Its line counts the volumes it copied and the fresh ones that `docker compose up` creates: neither external, nor in mode `share`, nor there already. Then it names each one | `workflow.CargoCopy`                                                                                    |
| `cargo.RunBefore`           | Runs the `before` commands of each cargo for `dock`, then for its mode, once the worktree exists and before any file                                                                                                                                                                                                                                                                                             | `workflow.WorktreeBuild`                                                                                |
| `cargo.RunAfter`            | Runs the `after` commands of each cargo for its mode, then for `dock`, once main is back up                                                                                                                                                                                                                                                                                                                      | `workflow.CargoCopy`                                                                                    |
| `cargo.StartServices`       | Starts the services `cargo.CheckStoppedServices` kept, in the dock that runs them, before anything is made. First it takes the containers of that project off each `_bay` network that no longer exists, and right after each up it puts them back on the network of each other dock that shares them.                                                                                                           | `workflow.DockReset`, `workflow.DockResetKeepVolumes`, `workflow.WorktreePrepare`, `workflow.NetworkUp` |
| `cargo.RunBeforeUndock`     | Runs the `before.undock` commands of each cargo before the containers go. A failure stops the command, a warning with `--force`                                                                                                                                                                                                                                                                                  | `workflow.DockReset`, `workflow.DockRemove`                                                             |
| `cargo.RunAfterUndock`      | Runs the `after.undock` commands of each cargo once the project, its volumes and its network are gone. A failure is a warning                                                                                                                                                                                                                                                                                    | `workflow.DockReset`, `workflow.DockRemove`                                                             |
| `cargo.DropVolumes`         | Removes every volume of the project, by name and by Compose label                                                                                                                                                                                                                                                                                                                                                | `workflow.CargoDrop`                                                                                    |
| `network.Create`            | Creates `<BAY_PROJECT>_bay` when a service is in mode `share`                                                                                                                                                                                                                                                                                                                                                    | `workflow.NetworkUp`                                                                                    |
| `network.DisconnectMissing` | Takes the containers of the stack off each `_bay` network that no longer exists, through `bay.Hangar.DisconnectMissing`, since Docker refuses to start a container that names a removed network                                                                                                                                                                                                                  | `workflow.ContainerUp`                                                                                  |
| `network.ReconnectDocks`    | After the up, puts the running containers of the stack back on the network of each other dock that shares them, through `bay.Hangar.ReconnectDocks`. A failed connect warns                                                                                                                                                                                                                                      | `workflow.ContainerUp`                                                                                  |
| `network.Remove`            | Disconnects what is left on the network, running or stopped (`docker ps -a --filter network=`), then removes it                                                                                                                                                                                                                                                                                                  | `workflow.NetworkDown`                                                                                  |
| `container.Start`           | `docker compose up -d --wait`, through `engine.Engine.ComposeUp`, or `docker compose up -d` through `engine.Engine.ComposeUpNoWait` with `--no-wait` or `containers.wait: false` (`run.State.Containers.NoWait`). In a worktree, without the variables of its `.env` (`bay.Cargo.DotenvNames`).                                                                                                                  | `workflow.ContainerUp`                                                                                  |
| `container.Stop`            | `docker compose stop`, which keeps the containers, after `engine.Engine.ContainerCount` counts them for its line. In a worktree, without the variables of its `.env`. Warns each dock that shares an item from it                                                                                                                                                                                                | `workflow.ContainerStop`                                                                                |
| `container.Remove`          | `docker compose down --remove-orphans`, or removal by label with `--force`, after `engine.Engine.ContainerCount` counts them for its line. In a worktree, without the variables of its `.env`                                                                                                                                                                                                                    | `workflow.ContainerRemove`                                                                              |

## Steps with no side effect

Each reads or checks, creates nothing, and sets `ReadOnly`, so `Run` runs under `--dry-run`. Exceptions: `worktree.FetchOrigin` updates the `origin/*` refs, which the plan needs, and `cargo.ConfirmDrop` only asks: it has no `Run`, and its `Plan` runs under `--dry-run`.

| Step                         | Does                                                                                                                                                                                                                                                                                                                                            | Writes                                                        | Used in                                                                                                 |
| ---------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `worktree.FindTarget`        | The directory of the worktree: the one that has the branch, wherever it is, or a new one in `.worktrees/`. Fails on a bad name or target, before the fetch and the questions                                                                                                                                                                    | `state.Worktree.Path`, `state.Worktree.Adopt`                 | `workflow.DockReset`, `workflow.WorktreePrepare`                                                        |
| `worktree.FetchOrigin`       | `git fetch origin`                                                                                                                                                                                                                                                                                                                              | remote-tracking refs only                                     | `workflow.WorktreePrepare`                                                                              |
| `worktree.PickRef`           | The local branch, then the branch on origin, then a new branch from the base                                                                                                                                                                                                                                                                    | `state.Worktree.Ref`, `state.Worktree.Add`                    | `workflow.DockReset`, `workflow.WorktreePrepare`                                                        |
| `worktree.CheckBranch`       | The branch is free in every worktree but the one adopted                                                                                                                                                                                                                                                                                        | nothing                                                       | `workflow.WorktreePrepare`                                                                              |
| `worktree.CheckRef`          | The ref does not commit the override                                                                                                                                                                                                                                                                                                            | nothing                                                       | `workflow.DockReset`, `workflow.WorktreePrepare`                                                        |
| `worktree.CheckSafe`         | Refuses main. With `--remove-worktree` and without `--force`, refuses uncommitted changes and commits on no remote. With neither flag, marks a worktree `bay dock` created as `Owned`. Sets `KeepBranch` for a branch `bay dock` did not create, under any flag. `merged` makes the commits safe. With `--dry-run`, then says that nothing goes | `state.Worktree.Owned`, `state.Worktree.KeepBranch`           | `workflow.DockRemove`, `workflow.DockRemoveReleased`                                                    |
| `worktree.CheckConsumers`    | Refuses a dock that other docks share an item from, naming each one and its items. With `--force`, warns with the names instead. A dock in `state.Worktree.Pruning` counts no more. `Items.KeepVolumes`, which `cargo.KeepModes` sets for `--keep-volumes`, counts only an item that leaves `fresh`                                             | nothing                                                       | `workflow.DockReset`, `workflow.DockResetKeepVolumes`, `workflow.DockRemove`                            |
| `cargo.ResolveModes`         | The mode of each cargo: `--inherit` and `--inherits`, then the question, then the config                                                                                                                                                                                                                                                        | `state.Items.Modes`                                           | `workflow.DockReset`, `workflow.WorktreePrepare`                                                        |
| `cargo.ResolveSources`       | The dock of each `<id>=share@<dock>`, followed once to the dock that runs the item `fresh` or to main. `bay reset` keeps the source of an item that stays in `share`                                                                                                                                                                            | `state.Items.Sources`                                         | `workflow.DockReset`, `workflow.DockResetKeepVolumes`, `workflow.WorktreePrepare`                       |
| `cargo.KeepModes`            | The modes of a worktree for the current config: `--inherit` and `--inherits`, then the state file, then the question or the config. Refuses a move that needs data or `before` or `after` commands                                                                                                                                              | `state.Items.Modes`, `state.Cargo`, `state.Items.KeepVolumes` | `workflow.DockResetKeepVolumes`                                                                         |
| `worktree.CheckReset`        | Refuses main and keeps the worktree in `Reset`, which `bay dock` adopts by its path, with its dock, offset, project and base                                                                                                                                                                                                                    | `state.Worktree.Reset`, `state.Worktree.Branch`               | `workflow.DockReset`                                                                                    |
| `cargo.ConfirmDrop`          | Asks before it removes the containers and the volumes, once the checks of `bay dock` passed, and keeps the volumes it named. With `--dry-run`, says that nothing goes                                                                                                                                                                           | `state.Items.DropVolumes`                                     | `workflow.DockReset`                                                                                    |
| `cargo.CheckSharedVolumes`   | Main has each volume in mode `share`, from `state.Items.Modes` or the modes of the worktree. A volume that a service in mode `share` mounts in main counts as there                                                                                                                                                                             | nothing                                                       | `workflow.DockStart`, `workflow.DockReset`, `workflow.DockResetKeepVolumes`, `workflow.WorktreePrepare` |
| `cargo.CheckStoppedServices` | Each service in mode `share` must be reachable in main or in the dock it comes from. Keeps those that do not run, and that this command has not started yet, for `cargo.StartServices`.                                                                                                                                                         | `state.Items.Stopped`                                         | `workflow.DockReset`, `workflow.DockResetKeepVolumes`, `workflow.WorktreePrepare`, `workflow.NetworkUp` |
| `dock.PickSlot`              | The lowest dock from 1 that no worktree uses, and the port offset: hashed or from the dock, with every port free                                                                                                                                                                                                                                | `state.Ports.Slot`, `state.Ports.Offset`                      | `workflow.DockReset`, `workflow.WorktreePrepare`                                                        |
| `dock.Build`                 | The `bay.Dock` of a new worktree, and its `bay.Cargo`. With `--dry-run`, exports the ref into the preview of `state.Worktree.Preview`, which the cargo reads, the directory `workflow.DockCreate` gives it                                                                                                                                      | `state.Cargo`                                                 | `workflow.DockReset`, `workflow.WorktreePrepare`                                                        |
| `network.CheckLinkable`      | Refuses main, which has nothing to link                                                                                                                                                                                                                                                                                                         | nothing                                                       | `workflow.DockLink`                                                                                     |

## Workflows of steps

| Workflow                   | Runs                                                                                                                                                                                                                                                                         | Used in                                                          |
| -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| `workflow.WorktreePrepare` | `worktree.FindTarget`, `worktree.CheckBranch`, `worktree.FetchOrigin`, `cargo.ResolveModes`, `cargo.ResolveSources`, `worktree.PickRef`, `worktree.CheckRef`, `cargo.CheckSharedVolumes`, `cargo.CheckStoppedServices`, `cargo.StartServices`, `dock.PickSlot`, `dock.Build` | `workflow.DockCreate`                                            |
| `workflow.WorktreeBuild`   | `worktree.Create`, `dock.WriteState`, `cargo.RunBefore`, `cargo.BringFiles`, `cargo.RewriteFiles`, `dock.WriteOverride`, `dock.CheckOverride`                                                                                                                                | `workflow.DockCreate`                                            |
| `workflow.NetworkUp`       | `cargo.CheckStoppedServices`, `cargo.StartServices`, `network.Create`, `cargo.ConnectServices`                                                                                                                                                                               | `workflow.DockCreate`, `workflow.DockStart`, `workflow.DockLink` |
| `workflow.CargoCopy`       | `cargo.CopyVolumes`, `cargo.RunAfter`                                                                                                                                                                                                                                        | `workflow.DockCreate`                                            |
| `workflow.ContainerUp`     | `network.DisconnectMissing`, `container.Start`, `network.ReconnectDocks`                                                                                                                                                                                                     | `workflow.DockRun`, `workflow.DockStart`                         |
| `workflow.ContainerRemove` | `container.Remove`                                                                                                                                                                                                                                                           | `workflow.DockRemove`                                            |
| `workflow.ContainerStop`   | `container.Stop`                                                                                                                                                                                                                                                             | `bay stop`                                                       |
| `workflow.CargoDrop`       | `cargo.DropVolumes`                                                                                                                                                                                                                                                          | `workflow.DockRemove`                                            |
| `workflow.NetworkDown`     | `network.Remove`                                                                                                                                                                                                                                                             | `workflow.DockRemove`                                            |
| `workflow.WorktreeRemove`  | `dock.Release`, `worktree.Remove`                                                                                                                                                                                                                                            | `workflow.DockRemove`                                            |

## Steps of prune, ls and ps

| Step                   | Does                                                                                                                                                                                          | Writes                                                                                                                       | Used in                  |
| ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ------------------------ |
| `dock.FindPrunable`    | Clean worktrees whose branch is merged into the base, or squash merged with its upstream gone. Keeps, with a warning, a source of a dock that stays, and puts each consumer before its source | `state.Prune.Candidates`                                                                                                     | `workflow.DockPrune`     |
| `dock.ListPrunable`    | Prints each candidate, or that there is nothing to prune                                                                                                                                      | nothing                                                                                                                      | `workflow.DockPrune`     |
| `dock.RemovePrunable`  | With `--yes`, runs `workflow.DockRemove` on each candidate as merged. A failure goes to stderr and the other candidates still run. `state.Prune.Failed` makes the CLI exit 1                  | `state.Prune.Failed`                                                                                                         | `workflow.DockPrune`     |
| `dock.Read`            | Main and the docked worktrees, with `--all` the others too, every container, and with `--volumes` the volume sizes, for `cli.dockTable`                                                       | `state.Listing.Docks`, `state.Listing.Undocked`, `state.Listing.Broken`, `state.Listing.ContainersOf`, `state.Listing.Sizes` | `workflow.DockList`      |
| `dock.WarnBroken`      | Warns of each worktree the table skipped for a broken state file                                                                                                                              | nothing                                                                                                                      | `workflow.DockList`      |
| `dock.WarnOrphans`     | Warns of each worktree with no state file whose Compose project, by the name bay would give it and owned by no dock, has containers                                                           | nothing                                                                                                                      | `workflow.DockList`      |
| `container.ReadStates` | Each container of the worktree, then with `share` those it shares, of main or of the dock of each source, for `cli.containerTable`                                                            | `state.Containers.Rows`                                                                                                      | `workflow.ContainerList` |

## Workflows of commands

`bay env`, `bay exec`, `bay print-urls`, `bay inspect`, `bay init`, `bay switch`, `bay events`, `bay help` and `bay version` run no workflow: the first three read the `bay.Cargo`, `bay inspect` reads the state file, or on main the state files of every dock, and `bay init` reads `docker compose config` of main and writes `config.Draft`. `workflow.DockCreate` and `workflow.DockRun` use `workflow.DockCleanupHint`: once `workflow.WorktreeBuild` ran, an error keeps the worktree and says how to remove it.

| Workflow                        | Runs                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | File                 |
| ------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------- |
| `workflow.DockCreate`           | `workflow.WorktreePrepare`, `workflow.WorktreeBuild`, `workflow.NetworkUp`, `workflow.CargoCopy`                                                                                                                                                                                                                                                                                                                                                                                                                                        | `docs/cli/dock.md`   |
| `workflow.DockReset`            | `worktree.CheckReset`, `worktree.CheckConsumers`, `worktree.FindTarget`, `cargo.ResolveModes`, `cargo.ResolveSources`, `worktree.PickRef`, `worktree.CheckRef`, `cargo.CheckSharedVolumes`, `cargo.CheckStoppedServices`, `cargo.StartServices`, `cargo.ConfirmDrop`, `cargo.RunBeforeUndock`, `workflow.ContainerRemove`, `workflow.CargoDrop`, `workflow.NetworkDown`, `cargo.RunAfterUndock`, `cargo.DropFiles`, `dock.Release`, `dock.PickSlot`, `dock.Build`, `workflow.WorktreeBuild`, `workflow.NetworkUp`, `workflow.CargoCopy` | `docs/cli/reset.md`  |
| `workflow.DockResetKeepVolumes` | `cargo.KeepModes`, `worktree.CheckConsumers`, `cargo.ResolveSources`, `cargo.CheckSharedVolumes`, `cargo.CheckStoppedServices`, `cargo.StartServices`, `cargo.BringFiles`, `cargo.RewriteFiles`, `dock.WriteOverride`, `dock.CheckOverride`, `dock.WriteState`, `workflow.NetworkUp`                                                                                                                                                                                                                                                    | `docs/cli/reset.md`  |
| `workflow.DockRun`              | `workflow.DockCreate`, `workflow.ContainerUp`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | `docs/cli/run.md`    |
| `workflow.DockStart`            | `cargo.CheckSharedVolumes`, `workflow.NetworkUp`, `workflow.ContainerUp`                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `docs/cli/start.md`  |
| `workflow.DockRemove`           | `worktree.CheckConsumers`, `worktree.CheckSafe`, `cargo.RunBeforeUndock`, `workflow.ContainerRemove`, `workflow.CargoDrop`, `workflow.NetworkDown`, `cargo.RunAfterUndock`, `workflow.WorktreeRemove`                                                                                                                                                                                                                                                                                                                                   | `docs/cli/undock.md` |
| `workflow.DockRemoveReleased`   | `worktree.CheckSafe`, `worktree.Remove`, for `bay undock --remove-worktree` on a worktree that `bay undock` left                                                                                                                                                                                                                                                                                                                                                                                                                        | `docs/cli/undock.md` |
| `workflow.DockPrune`            | `dock.FindPrunable`, `dock.ListPrunable`, `dock.RemovePrunable`                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | `docs/cli/prune.md`  |
| `workflow.DockList`             | `dock.Read`, `dock.WarnBroken`, `dock.WarnOrphans`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | `docs/cli/ls.md`     |
| `workflow.ContainerList`        | `container.ReadStates`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | `docs/cli/ps.md`     |
| `workflow.DockLink`             | `network.CheckLinkable`, `workflow.NetworkUp`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | `docs/cli/link.md`   |

## How the config loads

Every command loads the config through `config.Load`, which runs no workflow: `config.parse` parses the file, `config.validateFile` checks it and returns every error at once, and `config.build` builds the `config.Config` with the defaults of the optional keys. `docs/cli/README.md` says where.
