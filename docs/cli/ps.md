# bay ps

`bay ps [<branch> | <dock>] [--share]` lists the containers of a checkout, running or not. Behavior: `docs/spec/commands.md`, section `bay ps`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

A worktree that runs:

```console
$ bay ps feat/warp-drive
SERVICE      PROJECT                  STATE      STATUS
bridge       orbit-feat-warp-drive    running    Up 30 seconds
courier      orbit-feat-warp-drive    running    Up 30 seconds
fleet        orbit-feat-warp-drive    running    Up 30 seconds
launchpad    orbit-feat-warp-drive    running    Up 30 seconds
portal       orbit-feat-warp-drive    running    Up 30 seconds
probe        orbit-feat-warp-drive    exited     Exited (0) 30 seconds ago
relay        orbit-feat-warp-drive    running    Up 30 seconds
sol          orbit-feat-warp-drive    running    Up 30 seconds
```

Exit code: 0. `probe` is a job: it exited 0 and stays in the list, as a crashed service would.

With `--share`, the containers of main that `feat/warp-drive` uses in mode `share` come after its own:

```console
$ bay ps feat/warp-drive --share
SERVICE             PROJECT                  STATE      STATUS
bridge              orbit-feat-warp-drive    running    Up 30 seconds
courier             orbit-feat-warp-drive    running    Up 30 seconds
fleet               orbit-feat-warp-drive    running    Up 30 seconds
launchpad           orbit-feat-warp-drive    running    Up 30 seconds
portal              orbit-feat-warp-drive    running    Up 30 seconds
probe               orbit-feat-warp-drive    exited     Exited (0) 30 seconds ago
relay               orbit-feat-warp-drive    running    Up 30 seconds
sol                 orbit-feat-warp-drive    running    Up 30 seconds
archive             orbit                    running    Up 30 seconds
barnard             orbit                    running    Up 30 seconds (healthy)
barnard-outpost     orbit                    running    Up 30 seconds
cartographer        orbit                    running    Up 30 seconds
comms               orbit                    running    Up 30 seconds
customs             orbit                    running    Up 30 seconds
gliese              orbit                    running    Up 30 seconds (healthy)
gliese-outpost      orbit                    running    Up 30 seconds
hangar              orbit                    running    Up 30 seconds
proxima             orbit                    running    Up 30 seconds (healthy)
proxima-outpost     orbit                    running    Up 30 seconds
sirius              orbit                    running    Up 30 seconds (healthy)
sirius-outpost      orbit                    running    Up 30 seconds
survey-north        orbit                    running    Up 30 seconds
survey-south        orbit                    running    Up 30 seconds
terra               orbit                    running    Up 30 seconds (healthy)
trappist            orbit                    running    Up 30 seconds (healthy)
trappist-outpost    orbit                    running    Up 30 seconds
```

Exit code: 0. The six databases and the services of `infra` and `survey` are containers of main, in project `orbit`.

After `bay stop feat/warp-drive`:

```console
$ bay ps feat/warp-drive
SERVICE      PROJECT                  STATE     STATUS
bridge       orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
courier      orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
fleet        orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
launchpad    orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
portal       orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
probe        orbit-feat-warp-drive    exited    Exited (0) 30 seconds ago
relay        orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
sol          orbit-feat-warp-drive    exited    Exited (143) 30 seconds ago
```

Exit code: 0. A container the kernel killed for lack of memory shows `, out of memory` after its status, as in the summary of `bay start`.

A checkout with no container, such as a worktree from `bay dock` before `bay start`:

```console
$ bay ps feat/star-map
orbit-feat-star-map has no container
```

Exit code: 0.

## Entry

The Cobra command `ps` in `internal/cli` builds the `bay.Stack` with the `stack` method of `internal/cli/target.go` and calls `Run` on `workflow.ContainersList` with a `*bay.State` that holds `Workspace`, `Stack` and `Share` from `--share`. It prints `Containers` with `cli.ContainerTable`: `SERVICE PROJECT STATE STATUS`, with `, out of memory` after the status of a container the kernel killed. With no container it prints no table.

## Which containers are listed

```mermaid
flowchart LR
  cli(["bay ps feat/warp-drive --share"]) --> own["the containers of project orbit-feat-warp-drive"]
  own --> share{"--share, and the checkout<br/>shares services?"}
  share -->|"yes"| mainc["then the containers of project orbit<br/>of the services shared from main"]
  mainc --> docks["then, for an item shared from a dock,<br/>the containers of that dock's project"]
  share -->|"no"| read["step.ContainersReadStates<br/>Containers"]
  docks --> read
  read --> table["cli.ContainerTable<br/>SERVICE PROJECT STATE STATUS"]
```


## Steps in order

| # | Step                        | Dry run | Does                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Writes       |
| - | --------------------------- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------ |
| 1 | `step.ContainersReadStates` | `Run`   | Service, project, state, status and out of memory for each container of `<BAY_PROJECT>`, through `engine.Engine.ContainerStates`. With `Share`, then the containers of main whose service the checkout shares from main, then for each item shared from a dock, the containers of that dock, under its project. One `docker ps` per project. A source no longer docked, or no longer running the item `fresh`, gets a warning that names `bay reset` and no row. `<BAY_PROJECT> has no container` when there is none | `Containers` |

## Types

| Type                              | Used for                                                                               |
| --------------------------------- | -------------------------------------------------------------------------------------- |
| `engine.Engine`                   | `ContainerStates`: service, state, status and out of memory                            |
| `bay.Stack`                       | `Modes` and `Checkout.Sources`, the items in mode `share` and the dock each comes from |
| `cli.ContainerTable`, `cli.Table` | The table, once the workflow returns                                                   |
