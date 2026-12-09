# bay start

`bay start [<branch> | <dock>]` docks a worktree to main again and starts its containers. Behavior: `docs/spec/commands.md`, section `bay start`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

`feat/warp-drive` after `bay dock`:

```console
$ bay start feat/warp-drive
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
  0.1s  compose    volume survey_south_data Created
  0.1s  compose    volume sirius_data Created
  0.1s  compose    volume archive_data Created
  0.1s  compose    volume proxima_data Created
  0.1s  compose    volume trappist_data Created
  0.1s  compose    volume launchpad_data Created
  0.1s  compose    volume hangar_data Created
  0.1s  compose    volume barnard_data Created
  0.1s  compose    volume survey_north_data Created
  0.1s  compose    volume terra_data  Created
  0.1s  compose    volume gliese_data Created
  0.1s  compose    network default    Created
  0.1s  compose    probe              Created
  0.1s  compose    launchpad          Created
  0.1s  compose    fleet              Created
  0.1s  compose    courier            Created
  0.1s  compose    sol                Created
  0.1s  compose    portal             Created
  0.1s  compose    bridge             Created
  0.1s  compose    relay              Created
  0.1s  compose    probe              Started
  0.1s  compose    launchpad          Started
  0.1s  compose    fleet              Started
  0.1s  compose    courier            Started
  0.1s  compose    sol                Started
  0.1s  compose    relay              Started
  0.1s  compose    portal             Started
  0.1s  compose    bridge             Started
  0.1s  compose    sol                Healthy
  0.1s  compose    launchpad          Healthy
  0.1s  compose                       container orbit-feat-warp-drive-probe-1 exited (0)
  0.1s  compose    bridge             Running
  0.1s  compose    launchpad          Running
  0.1s  compose    relay              Running
  0.1s  compose    portal             Running
  0.1s  compose    sol                Running
  0.1s  compose    fleet              Running
  0.1s  compose    courier            Running
  0.1s  compose    fleet              Healthy
  0.1s  compose    relay              Healthy
  0.1s  compose    courier            Healthy
  0.1s  compose    portal             Healthy
  0.1s  compose    bridge             Healthy
  0.1s  compose    sol                Healthy
  0.1s  compose    launchpad          Healthy
  0.1s  docker     compose up         -d --wait  50ms
  0.1s  container  start              7 of 8 containers up. Exited: probe (0)

dock: feat/warp-drive, host: feat-warp-drive.orbit.localhost

  bridge     :8081   http://feat-warp-drive.orbit.localhost:26605
  launchpad  :6379   http://feat-warp-drive.orbit.localhost:24903
  portal     :8080   http://feat-warp-drive.orbit.localhost:26604
  relay      :4000   http://feat-warp-drive.orbit.localhost:22524
  sol        :3000   http://feat-warp-drive.orbit.localhost:21524
```

Exit code: 0. `probe` runs once and exits 0, which `docker compose up --wait` reports as a failure: bay waits for the other services alone and counts the job as done.

Main, after `bay stop develop`:

```console
$ bay start develop
  0.1s  network    create             skip: isolated
  0.1s  cargo      connect services   skip: main
  0.1s  compose    survey-south       Started
  0.1s  compose    archive            Started
  0.1s  compose    fleet-monitor      Started
  0.1s  compose    cartographer       Started
  0.1s  compose    hangar             Started
  0.1s  compose    comms              Started
  0.1s  compose    launchpad          Started
  0.1s  compose    courier-monitor    Started
  0.1s  compose    terra              Started
  0.1s  compose    customs            Started
  0.1s  compose    probe              Started
  0.1s  compose    survey-north       Started
  0.1s  compose    courier            Started
  0.1s  compose    blueprints-portal  Started
  0.1s  compose    blueprints-bridge  Started
  0.1s  compose    terra              Healthy
  0.1s  compose    barnard            Started
  0.1s  compose    barnard-outpost    Started
  0.1s  compose    sirius             Started
  0.1s  compose    proxima            Started
  0.1s  compose    sirius-outpost     Started
  0.1s  compose    fleet              Started
  0.1s  compose    proxima-outpost    Started
  0.1s  compose    sol                Started
  0.1s  compose    relay              Started
  0.1s  compose    portal             Started
  0.1s  compose    bridge             Started
  0.1s  compose    proxima            Healthy
  0.1s  compose    gliese             Started
  0.1s  compose    gliese-outpost     Started
  0.1s  compose    gliese             Healthy
  0.1s  compose    trappist           Started
  0.1s  compose    trappist-outpost   Started
  0.1s  compose    launchpad          Healthy
  0.1s  compose    fleet-monitor      Healthy
  0.1s  compose    survey-north       Healthy
  0.1s  compose    portal             Healthy
  0.1s  compose    proxima            Healthy
  0.1s  compose    barnard            Healthy
  0.1s  compose    sirius             Healthy
  0.1s  compose    proxima-outpost    Healthy
  0.1s  compose    bridge             Healthy
  0.1s  compose    trappist-outpost   Healthy
  0.1s  compose    relay              Healthy
  0.1s  compose                       container orbit-probe-1 exited (0)
  0.1s  compose    survey-north       Running
  0.1s  compose    archive            Running
  0.1s  compose    sol                Running
  0.1s  compose    customs            Running
  0.1s  compose    hangar             Running
  0.1s  compose    blueprints-portal  Running
  0.1s  compose    relay              Running
  0.1s  compose    portal             Running
  0.1s  compose    gliese-outpost     Running
  0.1s  compose    terra              Running
  0.1s  compose    comms              Running
  0.1s  compose    barnard            Running
  0.1s  compose    sirius             Running
  0.1s  compose    proxima            Running
  0.1s  compose    proxima-outpost    Running
  0.1s  compose    barnard-outpost    Running
  0.1s  compose    gliese             Running
  0.1s  compose    bridge             Running
  0.1s  compose    fleet              Running
  0.1s  compose    sirius-outpost     Running
  0.1s  compose    launchpad          Running
  0.1s  compose    courier            Running
  0.1s  compose    trappist-outpost   Running
  0.1s  compose    survey-south       Running
  0.1s  compose    courier-monitor    Running
  0.1s  compose    trappist           Running
  0.1s  compose    blueprints-bridge  Running
  0.1s  compose    fleet-monitor      Running
  0.1s  compose    cartographer       Running
  0.1s  compose    terra              Healthy
  0.1s  compose    proxima            Healthy
  0.1s  compose    gliese             Healthy
  0.1s  compose    courier            Healthy
  0.1s  compose    fleet              Healthy
  0.1s  compose    gliese-outpost     Healthy
  0.1s  compose    sirius-outpost     Healthy
  0.1s  compose    survey-north       Healthy
  0.1s  compose    proxima            Healthy
  0.1s  compose    trappist           Healthy
  0.1s  compose    trappist-outpost   Healthy
  0.1s  compose    fleet-monitor      Healthy
  0.1s  compose    sirius             Healthy
  0.1s  compose    blueprints-bridge  Healthy
  0.1s  compose    courier-monitor    Healthy
  0.1s  compose    sol                Healthy
  0.1s  compose    relay              Healthy
  0.1s  compose    proxima-outpost    Healthy
  0.1s  compose    barnard-outpost    Healthy
  0.1s  compose    terra              Healthy
  0.1s  compose    blueprints-portal  Healthy
  0.1s  compose    cartographer       Healthy
  0.1s  compose    gliese             Healthy
  0.1s  compose    hangar             Healthy
  0.1s  compose    comms              Healthy
  0.1s  compose    survey-south       Healthy
  0.1s  compose    barnard            Healthy
  0.1s  compose    launchpad          Healthy
  0.1s  compose    bridge             Healthy
  0.1s  compose    portal             Healthy
  0.1s  compose    archive            Healthy
  0.1s  compose    customs            Healthy
  0.1s  docker     compose up         -d --wait  50ms
  0.1s  container  start              29 of 30 containers up. Exited: probe (0)

dock: develop (main), host: orbit.localhost

  archive            :9000   http://orbit.localhost:19000
                     :9001   http://orbit.localhost:19001
  barnard            :5432   http://orbit.localhost:15434
  barnard-outpost    :3000   http://orbit.localhost:13002
  blueprints-bridge  :6007   http://orbit.localhost:16007
  blueprints-portal  :6006   http://orbit.localhost:16006
  bridge             :8081   http://orbit.localhost:18081
  cartographer       :8089   http://orbit.localhost:18089
  comms              :1025   http://orbit.localhost:11025
                     :1080   http://orbit.localhost:11080
  courier-monitor    :8088   http://orbit.localhost:18088
  customs            :8085   http://orbit.localhost:18085
  fleet-monitor      :8087   http://orbit.localhost:18087
  gliese             :5432   http://orbit.localhost:15436
  gliese-outpost     :3000   http://orbit.localhost:13004
  hangar             :2222   http://orbit.localhost:12222
  launchpad          :6379   http://orbit.localhost:16379
  portal             :8080   http://orbit.localhost:18080
  proxima            :5432   http://orbit.localhost:15433
  proxima-outpost    :3000   http://orbit.localhost:13001
  relay              :4000   http://orbit.localhost:14000
  sirius             :5432   http://orbit.localhost:15435
  sirius-outpost     :3000   http://orbit.localhost:13003
  sol                :3000   http://orbit.localhost:13000
  survey-north       :7000   http://orbit.localhost:17000
                     :7100   http://orbit.localhost:17100
  survey-south       :7001   http://orbit.localhost:17001
                     :7101   http://orbit.localhost:17101
  terra              :5432   http://orbit.localhost:15432
  trappist           :5432   http://orbit.localhost:15437
  trappist-outpost   :3000   http://orbit.localhost:13005
```

Exit code: 0. Main has no network of its own to dock, so both steps skip.

## Entry

The Cobra command `start` in `internal/cli` loads the `bay.Cargo` with the `cargo` method of `internal/cli/target.go` and calls `Run` on `workflow.DockStart` with a `*run.State` that holds `Hangar`, `Cargo` and `Containers.NoWait`, from `--wait` or else `containers.wait` of the config. Once it returns, the `report` method of `internal/cli/lifecycle.go` prints the URLs as `bay print-urls` prints them. No `--dry-run`.

## Workflows

```mermaid
flowchart LR
  cli(["bay start feat/warp-drive"]) --> volumes{"each volume in mode share in main?"}
  volumes -->|"no"| missing(["error: volume of main does not exist"])
  volumes -->|"yes"| running
  subgraph network ["workflow.NetworkUp"]
    running{"each service in mode share running in its dock?"}
    running -->|"no"| up["cargo.StartServices<br/>start it in its dock"]
    running -->|"yes"| any
    up --> any{"a service in mode share?"}
    any -->|"yes"| net["network.Create<br/>orbit-feat-warp-drive_bay, if gone"]
    net --> connect["cargo.ConnectServices<br/>each container, the service name as alias"]
  end
  any -->|"no, skip: isolated"| start
  connect --> start["workflow.ContainerUp<br/>docker compose up -d --wait"]
  start --> report["report of internal/cli<br/>the URLs, after the workflow"]
```

## Steps in order

| #   | Step                         | Dry run | Does                                                                                                                                                                                                                                                                                                                                                                                                              | Writes                   |
| --- | ---------------------------- | ------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------ |
| 1   | `cargo.CheckSharedVolumes`   | `Run`   | Main has each volume in mode `share` of the worktree, or fails with `volume <name> of main does not exist, so <id> cannot share it. Start main once (docker compose up in main), or give <id> the mode fresh` before anything connects or starts. A volume that a service in mode `share` mounts in main counts as there, since `bay` starts that service and its up makes the volume                             | nothing                  |
| 2   | `cargo.CheckStoppedServices` | `Run`   | Checks, before anything is made, that every service in mode `share` runs in main or in the dock the state file names as its source. A source no longer docked, or no longer running the item `fresh`, exits 1: `db shares from feat/api, which is no longer docked. Run bay reset with another source for db`. Keeps those that do not run, and that this command has not started yet, for `cargo.StartServices`. | nothing                  |
| 3   | `cargo.StartServices`        | `Plan`  | Starts the services `cargo.CheckStoppedServices` kept, in the dock that runs them, or under `--dry-run` prints `would start <services> in <main or the branch>`. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists. After it starts one, it puts that service back on the network of each other dock that shares it.                                    | containers of the source |
| 4   | `network.Create`             | `Plan`  | `<BAY_PROJECT>_bay` if it is gone, when a service is in mode `share`. Otherwise `[network create] skip: isolated`                                                                                                                                                                                                                                                                                                 | Docker network           |
| 5   | `cargo.ConnectServices`      | `Plan`  | Each container in mode `share`, of main or of the dock the state file names as its source, on the network, with the service name as alias. It starts nothing: step 3 did. On main: `[cargo connect services] skip: main`.                                                                                                                                                                                         | network membership       |
| 6   | `network.DisconnectMissing`  | `Plan`  | Takes the containers of the stack off each `_bay` network that no longer exists, with `[network disconnect missing] <n> containers from <network>, which no longer exists`. Under `--dry-run`: `would disconnect <container> from <network>, which no longer exists`.                                                                                                                                             | network membership       |
| 7   | `container.Start`            | `Plan`  | `docker compose -p <BAY_PROJECT> up -d --wait`, through `engine.Engine.ComposeUp`. With `--no-wait` or `containers.wait: false`: `up -d`, through `engine.Engine.ComposeUpNoWait`.                                                                                                                                                                                                                                | containers               |
| 8   | `network.ReconnectDocks`     | `Plan`  | Puts the running containers of the stack back on the network of each other dock that shares them, with `[network reconnect docks] dock <network> to <source>` and a `docker network connect <network> <service>` line per service. A failed connect warns. Nothing under `--dry-run`.                                                                                                                             | network membership       |

Once it is done, the stack looks as in `run.md`, section What runs where.

## Types

| Type                                           | Used for                                                                                                                          |
| ---------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `bay.Cargo`                                    | Project, network, Compose config and variables                                                                                    |
| `cli.urls`, `dock.SlotLabel`, `bay.Cargo.Host` | What `bay start` prints once the workflow returns                                                                                 |
| `engine.Engine`                                | `CreateNetwork`, `RunningServices`, `Connect`, `MissingNetworks`, `Disconnect`, `ComposeUp`, `ComposeUpNoWait`, `ContainerStates` |
