# bay start

`bay start [<branch> | <dock>]` docks a checkout to main again and starts its containers. Behavior: `docs/spec/commands.md`, section `bay start`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

`feat/warp-drive` after `bay dock`:

```console
$ bay start feat/warp-drive
  0.1s  network    create             orbit-feat-warp-drive_bay already exists
  0.1s  cargo      connect services   18 services already on orbit-feat-warp-drive_bay
  0.1s  cargo      connect services   terra
  0.1s  cargo      connect services   proxima
  0.1s  cargo      connect services   barnard
  0.1s  cargo      connect services   sirius
  0.1s  cargo      connect services   gliese
  0.1s  cargo      connect services   trappist
  0.1s  cargo      connect services   proxima-outpost
  0.1s  cargo      connect services   barnard-outpost
  0.1s  cargo      connect services   sirius-outpost
  0.1s  cargo      connect services   gliese-outpost
  0.1s  cargo      connect services   trappist-outpost
  0.1s  cargo      connect services   customs
  0.1s  cargo      connect services   comms
  0.1s  cargo      connect services   hangar
  0.1s  cargo      connect services   cartographer
  0.1s  cargo      connect services   archive
  0.1s  cargo      connect services   survey-north
  0.1s  cargo      connect services   survey-south
  0.1s  containers start              docker compose up -d --wait, this can take minutes
 Network orbit-feat-warp-drive_default Creating 
 Volume orbit-feat-warp-drive_terra_data Creating 
 Volume orbit-feat-warp-drive_launchpad_data Creating 
 Volume orbit-feat-warp-drive_survey_south_data Creating 
 Volume orbit-feat-warp-drive_hangar_data Creating 
 Volume orbit-feat-warp-drive_trappist_data Creating 
 Volume orbit-feat-warp-drive_proxima_data Creating 
 Volume orbit-feat-warp-drive_barnard_data Creating 
 Volume orbit-feat-warp-drive_survey_north_data Creating 
 Volume orbit-feat-warp-drive_sirius_data Creating 
 Volume orbit-feat-warp-drive_archive_data Creating 
 Volume orbit-feat-warp-drive_gliese_data Creating 
 Volume orbit-feat-warp-drive_archive_data Created 
 Volume orbit-feat-warp-drive_hangar_data Created 
 Volume orbit-feat-warp-drive_sirius_data Created 
 Volume orbit-feat-warp-drive_trappist_data Created 
 Volume orbit-feat-warp-drive_barnard_data Created 
 Volume orbit-feat-warp-drive_survey_north_data Created 
 Volume orbit-feat-warp-drive_launchpad_data Created 
 Volume orbit-feat-warp-drive_gliese_data Created 
 Volume orbit-feat-warp-drive_survey_south_data Created 
 Volume orbit-feat-warp-drive_proxima_data Created 
 Volume orbit-feat-warp-drive_terra_data Created 
 Network orbit-feat-warp-drive_default Created 
 Container orbit-feat-warp-drive-launchpad-1 Creating 
 Container orbit-feat-warp-drive-probe-1 Creating 
 Container orbit-feat-warp-drive-probe-1 Created 
 Container orbit-feat-warp-drive-launchpad-1 Created 
 Container orbit-feat-warp-drive-courier-1 Creating 
 Container orbit-feat-warp-drive-fleet-1 Creating 
 Container orbit-feat-warp-drive-fleet-1 Created 
 Container orbit-feat-warp-drive-sol-1 Creating 
 Container orbit-feat-warp-drive-courier-1 Created 
 Container orbit-feat-warp-drive-sol-1 Created 
 Container orbit-feat-warp-drive-relay-1 Creating 
 Container orbit-feat-warp-drive-bridge-1 Creating 
 Container orbit-feat-warp-drive-portal-1 Creating 
 Container orbit-feat-warp-drive-bridge-1 Created 
 Container orbit-feat-warp-drive-relay-1 Created 
 Container orbit-feat-warp-drive-portal-1 Created 
 Container orbit-feat-warp-drive-launchpad-1 Starting 
 Container orbit-feat-warp-drive-probe-1 Starting 
 Container orbit-feat-warp-drive-probe-1 Started 
 Container orbit-feat-warp-drive-launchpad-1 Started 
 Container orbit-feat-warp-drive-fleet-1 Starting 
 Container orbit-feat-warp-drive-courier-1 Starting 
 Container orbit-feat-warp-drive-fleet-1 Started 
 Container orbit-feat-warp-drive-sol-1 Starting 
 Container orbit-feat-warp-drive-courier-1 Started 
 Container orbit-feat-warp-drive-sol-1 Started 
 Container orbit-feat-warp-drive-relay-1 Starting 
 Container orbit-feat-warp-drive-bridge-1 Starting 
 Container orbit-feat-warp-drive-portal-1 Starting 
 Container orbit-feat-warp-drive-relay-1 Started 
 Container orbit-feat-warp-drive-bridge-1 Started 
 Container orbit-feat-warp-drive-portal-1 Started 
 Container orbit-feat-warp-drive-portal-1 Waiting 
 Container orbit-feat-warp-drive-sol-1 Waiting 
 Container orbit-feat-warp-drive-bridge-1 Waiting 
 Container orbit-feat-warp-drive-launchpad-1 Waiting 
 Container orbit-feat-warp-drive-courier-1 Waiting 
 Container orbit-feat-warp-drive-probe-1 Waiting 
 Container orbit-feat-warp-drive-relay-1 Waiting 
 Container orbit-feat-warp-drive-fleet-1 Waiting 
 Container orbit-feat-warp-drive-launchpad-1 Healthy 
 Container orbit-feat-warp-drive-courier-1 Healthy 
 Container orbit-feat-warp-drive-sol-1 Healthy 
 Container orbit-feat-warp-drive-relay-1 Healthy 
 Container orbit-feat-warp-drive-portal-1 Healthy 
container orbit-feat-warp-drive-probe-1 exited (0)
 Container orbit-feat-warp-drive-sol-1 Running 
 Container orbit-feat-warp-drive-bridge-1 Running 
 Container orbit-feat-warp-drive-relay-1 Running 
 Container orbit-feat-warp-drive-launchpad-1 Running 
 Container orbit-feat-warp-drive-portal-1 Running 
 Container orbit-feat-warp-drive-fleet-1 Running 
 Container orbit-feat-warp-drive-courier-1 Running 
 Container orbit-feat-warp-drive-portal-1 Waiting 
 Container orbit-feat-warp-drive-fleet-1 Waiting 
 Container orbit-feat-warp-drive-courier-1 Waiting 
 Container orbit-feat-warp-drive-sol-1 Waiting 
 Container orbit-feat-warp-drive-bridge-1 Waiting 
 Container orbit-feat-warp-drive-relay-1 Waiting 
 Container orbit-feat-warp-drive-launchpad-1 Waiting 
 Container orbit-feat-warp-drive-launchpad-1 Healthy 
 Container orbit-feat-warp-drive-sol-1 Healthy 
 Container orbit-feat-warp-drive-bridge-1 Healthy 
 Container orbit-feat-warp-drive-portal-1 Healthy 
 Container orbit-feat-warp-drive-relay-1 Healthy 
 Container orbit-feat-warp-drive-courier-1 Healthy 
 Container orbit-feat-warp-drive-fleet-1 Healthy 
  0.1s  docker     compose up         orbit-feat-warp-drive  50ms
  0.1s  containers start              7 of 8 containers up in 10s. Exited: probe (0)

feat/warp-drive, dock 1, feat-warp-drive.orbit.localhost

  bridge     :8081   http://feat-warp-drive.orbit.localhost:26605
  launchpad  :6379   http://feat-warp-drive.orbit.localhost:24903
  portal     :8080   http://feat-warp-drive.orbit.localhost:26604
  relay      :4000   http://feat-warp-drive.orbit.localhost:22524
  sol        :3000   http://feat-warp-drive.orbit.localhost:21524

Variables: bay env feat/warp-drive
```

Exit code: 0. `probe` runs once and exits 0, which `docker compose up --wait` reports as a failure: bay waits for the other services alone and counts the job as done.

Main, after `bay stop develop`:

```console
$ bay start develop
  0.1s  network    create             skip: isolated
  0.1s  cargo      connect services   skip: main
  0.1s  containers start              docker compose up -d --wait, this can take minutes
 Container orbit-probe-1 Starting 
 Container orbit-terra-1 Starting 
 Container orbit-launchpad-1 Starting 
 Container orbit-archive-1 Starting 
 Container orbit-customs-1 Starting 
 Container orbit-cartographer-1 Starting 
 Container orbit-hangar-1 Starting 
 Container orbit-comms-1 Starting 
 Container orbit-fleet-monitor-1 Starting 
 Container orbit-survey-south-1 Starting 
 Container orbit-courier-monitor-1 Starting 
 Container orbit-probe-1 Started 
 Container orbit-blueprints-portal-1 Starting 
 Container orbit-blueprints-bridge-1 Starting 
 Container orbit-terra-1 Started 
 Container orbit-terra-1 Waiting 
 Container orbit-launchpad-1 Started 
 Container orbit-courier-1 Starting 
 Container orbit-archive-1 Started 
 Container orbit-customs-1 Started 
 Container orbit-cartographer-1 Started 
 Container orbit-hangar-1 Started 
 Container orbit-comms-1 Started 
 Container orbit-fleet-monitor-1 Started 
 Container orbit-survey-south-1 Started 
 Container orbit-survey-north-1 Starting 
 Container orbit-survey-north-1 Started 
 Container orbit-courier-monitor-1 Started 
 Container orbit-blueprints-portal-1 Started 
 Container orbit-terra-1 Healthy 
 Container orbit-barnard-1 Starting 
 Container orbit-proxima-1 Starting 
 Container orbit-sirius-1 Starting 
 Container orbit-blueprints-bridge-1 Started 
 Container orbit-courier-1 Started 
 Container orbit-barnard-1 Started 
 Container orbit-barnard-outpost-1 Starting 
 Container orbit-proxima-1 Started 
 Container orbit-proxima-1 Waiting 
 Container orbit-proxima-outpost-1 Starting 
 Container orbit-fleet-1 Starting 
 Container orbit-sirius-1 Started 
 Container orbit-sirius-outpost-1 Starting 
 Container orbit-barnard-outpost-1 Started 
 Container orbit-proxima-outpost-1 Started 
 Container orbit-fleet-1 Started 
 Container orbit-sol-1 Starting 
 Container orbit-sirius-outpost-1 Started 
 Container orbit-sol-1 Started 
 Container orbit-relay-1 Starting 
 Container orbit-portal-1 Starting 
 Container orbit-bridge-1 Starting 
 Container orbit-relay-1 Started 
 Container orbit-portal-1 Started 
 Container orbit-bridge-1 Started 
 Container orbit-proxima-1 Healthy 
 Container orbit-gliese-1 Starting 
 Container orbit-gliese-1 Started 
 Container orbit-gliese-outpost-1 Starting 
 Container orbit-gliese-1 Waiting 
 Container orbit-gliese-outpost-1 Started 
 Container orbit-gliese-1 Healthy 
 Container orbit-trappist-1 Starting 
 Container orbit-trappist-1 Started 
 Container orbit-trappist-outpost-1 Starting 
 Container orbit-trappist-outpost-1 Started 
 Container orbit-fleet-1 Waiting 
 Container orbit-launchpad-1 Waiting 
 Container orbit-bridge-1 Waiting 
 Container orbit-trappist-1 Waiting 
 Container orbit-customs-1 Waiting 
 Container orbit-archive-1 Waiting 
 Container orbit-proxima-1 Waiting 
 Container orbit-gliese-1 Waiting 
 Container orbit-sol-1 Waiting 
 Container orbit-comms-1 Waiting 
 Container orbit-fleet-monitor-1 Waiting 
 Container orbit-blueprints-portal-1 Waiting 
 Container orbit-gliese-outpost-1 Waiting 
 Container orbit-probe-1 Waiting 
 Container orbit-hangar-1 Waiting 
 Container orbit-courier-1 Waiting 
 Container orbit-sirius-outpost-1 Waiting 
 Container orbit-terra-1 Waiting 
 Container orbit-proxima-outpost-1 Waiting 
 Container orbit-blueprints-bridge-1 Waiting 
 Container orbit-survey-south-1 Waiting 
 Container orbit-relay-1 Waiting 
 Container orbit-portal-1 Waiting 
 Container orbit-cartographer-1 Waiting 
 Container orbit-sirius-1 Waiting 
 Container orbit-barnard-outpost-1 Waiting 
 Container orbit-trappist-outpost-1 Waiting 
 Container orbit-courier-monitor-1 Waiting 
 Container orbit-barnard-1 Waiting 
 Container orbit-survey-north-1 Waiting 
 Container orbit-sol-1 Healthy 
 Container orbit-trappist-outpost-1 Healthy 
 Container orbit-sirius-outpost-1 Healthy 
 Container orbit-courier-monitor-1 Healthy 
 Container orbit-courier-1 Healthy 
 Container orbit-barnard-outpost-1 Healthy 
 Container orbit-hangar-1 Healthy 
 Container orbit-proxima-outpost-1 Healthy 
 Container orbit-comms-1 Healthy 
 Container orbit-bridge-1 Healthy 
 Container orbit-blueprints-portal-1 Healthy 
 Container orbit-survey-south-1 Healthy 
 Container orbit-fleet-1 Healthy 
 Container orbit-terra-1 Healthy 
 Container orbit-sirius-1 Healthy 
 Container orbit-cartographer-1 Healthy 
 Container orbit-fleet-monitor-1 Healthy 
 Container orbit-proxima-1 Healthy 
 Container orbit-customs-1 Healthy 
 Container orbit-gliese-outpost-1 Healthy 
 Container orbit-archive-1 Healthy 
 Container orbit-relay-1 Healthy 
 Container orbit-gliese-1 Healthy 
container orbit-probe-1 exited (0)
 Container orbit-blueprints-portal-1 Running 
 Container orbit-fleet-monitor-1 Running 
 Container orbit-gliese-1 Running 
 Container orbit-comms-1 Running 
 Container orbit-courier-monitor-1 Running 
 Container orbit-cartographer-1 Running 
 Container orbit-relay-1 Running 
 Container orbit-terra-1 Running 
 Container orbit-barnard-1 Running 
 Container orbit-archive-1 Running 
 Container orbit-sol-1 Running 
 Container orbit-sirius-outpost-1 Running 
 Container orbit-portal-1 Running 
 Container orbit-hangar-1 Running 
 Container orbit-sirius-1 Running 
 Container orbit-courier-1 Running 
 Container orbit-launchpad-1 Running 
 Container orbit-trappist-1 Running 
 Container orbit-trappist-outpost-1 Running 
 Container orbit-proxima-1 Running 
 Container orbit-blueprints-bridge-1 Running 
 Container orbit-gliese-outpost-1 Running 
 Container orbit-barnard-outpost-1 Running 
 Container orbit-survey-north-1 Running 
 Container orbit-survey-south-1 Running 
 Container orbit-proxima-outpost-1 Running 
 Container orbit-fleet-1 Running 
 Container orbit-customs-1 Running 
 Container orbit-bridge-1 Running 
 Container orbit-terra-1 Waiting 
 Container orbit-terra-1 Healthy 
 Container orbit-proxima-1 Waiting 
 Container orbit-proxima-1 Healthy 
 Container orbit-gliese-1 Waiting 
 Container orbit-gliese-1 Healthy 
 Container orbit-customs-1 Waiting 
 Container orbit-comms-1 Waiting 
 Container orbit-portal-1 Waiting 
 Container orbit-courier-1 Waiting 
 Container orbit-blueprints-bridge-1 Waiting 
 Container orbit-proxima-outpost-1 Waiting 
 Container orbit-sirius-1 Waiting 
 Container orbit-trappist-1 Waiting 
 Container orbit-barnard-outpost-1 Waiting 
 Container orbit-blueprints-portal-1 Waiting 
 Container orbit-terra-1 Waiting 
 Container orbit-archive-1 Waiting 
 Container orbit-hangar-1 Waiting 
 Container orbit-fleet-monitor-1 Waiting 
 Container orbit-sol-1 Waiting 
 Container orbit-proxima-1 Waiting 
 Container orbit-cartographer-1 Waiting 
 Container orbit-trappist-outpost-1 Waiting 
 Container orbit-courier-monitor-1 Waiting 
 Container orbit-relay-1 Waiting 
 Container orbit-gliese-outpost-1 Waiting 
 Container orbit-survey-north-1 Waiting 
 Container orbit-fleet-1 Waiting 
 Container orbit-bridge-1 Waiting 
 Container orbit-survey-south-1 Waiting 
 Container orbit-gliese-1 Waiting 
 Container orbit-barnard-1 Waiting 
 Container orbit-sirius-outpost-1 Waiting 
 Container orbit-launchpad-1 Waiting 
 Container orbit-relay-1 Healthy 
 Container orbit-cartographer-1 Healthy 
 Container orbit-bridge-1 Healthy 
 Container orbit-proxima-outpost-1 Healthy 
 Container orbit-sirius-1 Healthy 
 Container orbit-survey-south-1 Healthy 
 Container orbit-barnard-1 Healthy 
 Container orbit-survey-north-1 Healthy 
 Container orbit-customs-1 Healthy 
 Container orbit-archive-1 Healthy 
 Container orbit-gliese-outpost-1 Healthy 
 Container orbit-gliese-1 Healthy 
 Container orbit-trappist-outpost-1 Healthy 
 Container orbit-hangar-1 Healthy 
 Container orbit-sirius-outpost-1 Healthy 
 Container orbit-fleet-monitor-1 Healthy 
 Container orbit-comms-1 Healthy 
 Container orbit-proxima-1 Healthy 
 Container orbit-blueprints-portal-1 Healthy 
 Container orbit-portal-1 Healthy 
 Container orbit-courier-1 Healthy 
 Container orbit-sol-1 Healthy 
 Container orbit-fleet-1 Healthy 
 Container orbit-barnard-outpost-1 Healthy 
 Container orbit-terra-1 Healthy 
 Container orbit-trappist-1 Healthy 
 Container orbit-blueprints-bridge-1 Healthy 
 Container orbit-launchpad-1 Healthy 
 Container orbit-courier-monitor-1 Healthy 
  0.1s  docker     compose up         orbit  50ms
  0.1s  containers start              29 of 30 containers up in 10s. Exited: probe (0)

develop (main), main dock, orbit.localhost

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

Variables: bay env develop
```

Exit code: 0. Main has no network of its own to dock, so both steps skip.

## Entry

The Cobra command `start` in `internal/cli` builds the `bay.Stack` with the `stack` method of `internal/cli/target.go` and calls `Run` on `workflow.BaysStart` with a `*bay.State` that holds `Workspace` and `Stack`. Once it returns, the `report` method of `internal/cli/lifecycle.go` prints the URLs as `bay print-urls` prints them, then `Variables: bay env <branch>`. No `--dry-run`.

## Workflows

```mermaid
flowchart LR
  cli(["bay start feat/warp-drive"]) --> volumes{"each volume in mode share in main?"}
  volumes -->|"no"| missing(["error: volume of main does not exist"])
  volumes -->|"yes"| any
  subgraph network ["workflow.NetworkUp"]
    any{"a service in mode share?"}
    any -->|"yes"| net["step.NetworkCreate<br/>orbit-feat-warp-drive_bay, if gone"]
    net --> running{"each one running in main?"}
    running -->|"no"| up["start it in main"]
    running -->|"yes"| connect["step.CargoConnectServices<br/>each container, the service name as alias"]
    up --> connect
  end
  any -->|"no, skip: isolated"| start
  connect --> start["step.ContainersStart<br/>docker compose up -d --wait"]
  start --> report["report of internal/cli<br/>the URLs, after the workflow"]
```

## Steps in order

| # | Step                            | Dry run  | Does                                                                                                                                                                                                                                                                                                                                                                                  | Writes             |
| - | ------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------ |
| 1 | `step.CargoCheckSharedVolumes`  | `Run`    | Main has each volume in mode `share` of the checkout, or fails with `volume <name> of main does not exist, so <id> cannot share it. Start main once (docker compose up in main), or give <id> the mode fresh` before anything connects or starts. A volume that a service in mode `share` mounts in main counts as there, since `bay` starts that service and its up makes the volume | nothing            |
| 2 | `step.CargoCheckSharedServices` | `Run`    | Checks, before anything is made, that every service in mode `share` runs in main or in the dock the state file names as its source, or starts it. A source no longer docked, or no longer running the item `fresh`, exits 1: `db shares from feat/api, which is no longer docked. Run bay reset with another source for db`                                                           | nothing            |
| 3 | `step.NetworkCreate`            | `DryRun` | `<BAY_PROJECT>_bay` if it is gone, when a service is in mode `share`. Otherwise `[network create] skip: isolated`                                                                                                                                                                                                                                                                     | Docker network     |
| 4 | `step.CargoConnectServices`     | `DryRun` | Each container in mode `share`, of main or of the dock the state file names as its source, on the network. A service that is not running starts there. On main: `[cargo connect services] skip: main`                                                                                                                                                                                 | network membership |
| 5 | `step.ContainersStart`          | `DryRun` | `docker compose -p <BAY_PROJECT> up -d --wait`, through `engine.Engine.ComposeUp`                                                                                                                                                                                                                                                                                                     | containers         |

Once it is done, the stack looks as in `run.md`, section What runs where.

## Types

| Type                                              | Used for                                           |
| ------------------------------------------------- | -------------------------------------------------- |
| `bay.Stack`                                       | Project, network, Compose config and variables     |
| `cli.URLs`, `compose.DockLabel`, `bay.Stack.Host` | What `bay start` prints once the workflow returns  |
| `engine.Engine`                                   | `CreateNetwork`, `Running`, `Connect`, `ComposeUp` |
