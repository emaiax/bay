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

Exit code: 0. Run it after a `docker compose up` in main, or in the dock an item shares from, recreates a service in mode `share`, such as `terra`: its line `docker network connect orbit-feat-warp-drive_bay terra` then ends with its time instead of `already connected`.

## Entry

The Cobra command `link` in `internal/cli` loads the `bay.Cargo` with the `cargo` method of `internal/cli/target.go` and calls `Run` on `workflow.DockLink` with a `*run.State` that holds `Hangar` and `Cargo`: `network.CheckLinkable`, then `workflow.NetworkUp`, as `bay start` runs it. No `--dry-run`.

## What link connects

```mermaid
flowchart LR
  cli(["bay link feat/warp-drive"]) --> main{"main?"}
  main -->|"yes"| nomain(["network.CheckLinkable<br/>error: main has no service in mode share"])
  main -->|"no"| any{"a service in mode share?"}
  any -->|"no"| iso(["skip: isolated"])
  any -->|"yes"| gone{"cargo.CheckStoppedServices<br/>a source dock that no longer<br/>docks or runs it fresh?"}
  gone -->|"yes"| nosrc(["error: run bay reset with another source"])
  gone -->|"no"| check{"every one running in main<br/>or in its source dock?"}
  check -->|"no"| up["cargo.StartServices<br/>start them where they run"]
  check -->|"yes"| net["network.Create<br/>orbit-feat-warp-drive_bay, if gone"]
  up --> net
  net --> connect["cargo.ConnectServices<br/>each container, the service name as alias"]
```

## Steps in order

| #   | Step                         | Dry run | Does                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Writes                   |
| --- | ---------------------------- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------ |
| 1   | `network.CheckLinkable`      | `Run`   | Refuses main: `main has no service in mode share`, exit 1                                                                                                                                                                                                                                                                                                                                                                                                                                    | nothing                  |
| 2   | `cargo.CheckStoppedServices` | `Run`   | Checks, before anything is made, that every service in mode `share` runs in main or in the dock the state file names as its source. A source no longer docked, or no longer running the item `fresh`, exits 1: `db shares from feat/api, which is no longer docked. Run bay reset with another source for db`. Keeps those that do not run, and that this command has not started yet, for `cargo.StartServices`.                                                                            | nothing                  |
| 3   | `cargo.StartServices`        | `Plan`  | Starts the services `cargo.CheckStoppedServices` kept, in the dock that runs them, or under `--dry-run` prints `would start <services> in <main or the branch>`. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists. After it starts one, it puts that service back on the network of each other dock that shares it.                                                                                                               | containers of the source |
| 4   | `network.Create`             | `Plan`  | `<BAY_PROJECT>_bay` if it is gone. With no service in mode `share`: `[network create] skip: isolated`                                                                                                                                                                                                                                                                                                                                                                                        | Docker network           |
| 5   | `cargo.ConnectServices`      | `Plan`  | Connects each container in mode `share`, of main or of the dock the state file names as its source, with the service name as alias. Steps 2 and 3 made sure each one runs. A `docker network connect <network> <service>` line per service, ending with `already connected` for one on the network already, then one line per source of the services, such as `[cargo connect services] dock <network> to main`. With no service in mode `share`: `[cargo connect services] skip: isolated`. | network membership       |

## Types

| Type            | Used for                                      |
| --------------- | --------------------------------------------- |
| `bay.Cargo`     | The network and the services in mode `share`  |
| `engine.Engine` | `CreateNetwork`, `RunningServices`, `Connect` |
