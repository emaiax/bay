# bay link

`bay link [<branch> | <dock>]` connects the containers of main in mode `share`, and those an item shares from another dock, to the network of a worktree again. Run it after main or the source dock recreates one of them. Behavior: `docs/spec/commands.md`, section `bay link`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

After `bay start feat/warp-drive`, with every service of main still on the network:

```console
$ bay link feat/warp-drive
  0.1s  network    create             orbit-feat-warp-drive_bay already exists
  0.1s  docker     network connect    orbit-feat-warp-drive_bay terra  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay proxima  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay barnard  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay sirius  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay gliese  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay trappist  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay proxima-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay barnard-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay sirius-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay gliese-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay trappist-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay customs  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay comms  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay hangar  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay cartographer  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay archive  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay survey-north  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay survey-south  already connected
  0.1s  cargo      connect services   dock orbit-feat-warp-drive_bay to 18 services of main
```

Exit code: 0. Run it after a `docker compose up` in main, or in the dock an item shares from, recreates a service in mode `share`, such as `terra`: the line `docker network connect orbit-feat-warp-drive_bay terra` then ends with its time in place of `already connected`.

## Entry

The Cobra command `link` in `internal/cli` builds the `bay.Stack` with the `stack` method of `internal/cli/target.go` and calls `Run` on `workflow.BaysLink` with a `*bay.State` that holds `Workspace` and `Stack`: `step.NetworkCheckLinkable`, then `workflow.NetworkUp`, as `bay start` runs it. No `--dry-run`.

## What link connects

```mermaid
flowchart LR
  cli(["bay link feat/warp-drive"]) --> main{"main?"}
  main -->|"yes"| nomain(["step.NetworkCheckLinkable<br/>error: main has no service in mode share"])
  main -->|"no"| any{"a service in mode share?"}
  any -->|"no"| iso(["skip: isolated"])
  any -->|"yes"| gone{"step.CargoCheckSharedServices<br/>a source dock that no longer<br/>docks or runs it fresh?"}
  gone -->|"yes"| nosrc(["error: run bay reset with another source"])
  gone -->|"no"| check{"every one running in main<br/>or in its source dock?"}
  check -->|"no"| up["start them where they run"]
  check -->|"yes"| net["step.NetworkCreate<br/>orbit-feat-warp-drive_bay, if gone"]
  up --> net
  net --> connect["step.CargoConnectServices<br/>each container, the service name as alias"]
```

## Steps in order

| # | Step                            | Dry run  | Does                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Writes             |
| - | ------------------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------ |
| 1 | `step.NetworkCheckLinkable`     | `Run`    | Refuses main: `main has no service in mode share`, exit 1                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | nothing            |
| 2 | `step.CargoCheckSharedServices` | `Run`    | Checks, before anything is made, that every service in mode `share` runs in main or in the dock the state file names as its source, or starts it. A source no longer docked, or no longer running the item `fresh`, exits 1: `db shares from feat/api, which is no longer docked. Run bay reset with another source for db`. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists. After it starts one, it puts that service back on the network of each other dock that shares it.                                                                                                                                                               | nothing            |
| 3 | `step.NetworkCreate`            | `DryRun` | `<BAY_PROJECT>_bay` if it is gone. With no service in mode `share`: `[network create] skip: isolated`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Docker network     |
| 4 | `step.CargoConnectServices`     | `DryRun` | Checks every service runs in main, or in the dock the state file names as its source, before it connects any, through `providers` and `runningIn` of `internal/bay/step/main_services.go`, which offers to start those that are down. Then connects each container with the service name as alias. A `docker network connect <network> <service>` line per service, ending with `already connected` for one on the network already, then one line per source of the services, such as `[cargo connect services] dock <network> to main`. With no service in mode `share`: `[cargo connect services] skip: isolated`. A service it starts first leaves each `_bay` network that no longer exists.         | network membership |

## Types

| Type            | Used for                                     |
| --------------- | -------------------------------------------- |
| `bay.Stack`     | The network and the services in mode `share` |
| `engine.Engine` | `CreateNetwork`, `Running`, `Connect`        |
