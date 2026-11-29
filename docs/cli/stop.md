# bay stop

`bay stop [<branch> | <dock>]` stops the containers of a checkout and keeps them. Behavior: `docs/spec/commands.md`, section `bay stop`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

A worktree:

```console
$ bay stop feat/warp-drive
  0.1s  containers stop               orbit-feat-warp-drive
 Container orbit-feat-warp-drive-portal-1 Stopping 
 Container orbit-feat-warp-drive-courier-1 Stopping 
 Container orbit-feat-warp-drive-relay-1 Stopping 
 Container orbit-feat-warp-drive-bridge-1 Stopping 
 Container orbit-feat-warp-drive-courier-1 Stopped 
 Container orbit-feat-warp-drive-bridge-1 Stopped 
 Container orbit-feat-warp-drive-relay-1 Stopped 
 Container orbit-feat-warp-drive-portal-1 Stopped 
 Container orbit-feat-warp-drive-probe-1 Stopping 
 Container orbit-feat-warp-drive-sol-1 Stopping 
 Container orbit-feat-warp-drive-sol-1 Stopped 
 Container orbit-feat-warp-drive-probe-1 Stopped 
 Container orbit-feat-warp-drive-fleet-1 Stopping 
 Container orbit-feat-warp-drive-fleet-1 Stopped 
 Container orbit-feat-warp-drive-launchpad-1 Stopping 
 Container orbit-feat-warp-drive-launchpad-1 Stopped 
  0.1s  docker     compose stop       orbit-feat-warp-drive  50ms
```

Exit code: 0. The 8 containers stay, stopped: `bay ls` shows `0/8`, and `bay start feat/warp-drive` runs the same ones again.

Main, while the worktrees use its services in mode `share`:

```console
$ bay stop develop
  0.1s  containers stop               orbit
 Container orbit-blueprints-bridge-1 Stopping 
 Container orbit-relay-1 Stopping 
 Container orbit-bridge-1 Stopping 
 Container orbit-cartographer-1 Stopping 
 Container orbit-gliese-outpost-1 Stopping 
 Container orbit-blueprints-portal-1 Stopping 
 Container orbit-courier-1 Stopping 
 Container orbit-barnard-outpost-1 Stopping 
 Container orbit-portal-1 Stopping 
 Container orbit-courier-monitor-1 Stopping 
 Container orbit-hangar-1 Stopping 
 Container orbit-trappist-outpost-1 Stopping 
 Container orbit-survey-north-1 Stopping 
 Container orbit-fleet-monitor-1 Stopping 
 Container orbit-sirius-outpost-1 Stopping 
 Container orbit-proxima-outpost-1 Stopping 
 Container orbit-proxima-outpost-1 Stopped 
 Container orbit-trappist-outpost-1 Stopped 
 Container orbit-trappist-1 Stopping 
 Container orbit-bridge-1 Stopped 
 Container orbit-blueprints-bridge-1 Stopped 
 Container orbit-blueprints-portal-1 Stopped 
 Container orbit-portal-1 Stopped 
 Container orbit-probe-1 Stopping 
 Container orbit-probe-1 Stopped 
 Container orbit-barnard-outpost-1 Stopped 
 Container orbit-gliese-outpost-1 Stopped 
 Container orbit-courier-1 Stopped 
 Container orbit-fleet-monitor-1 Stopped 
 Container orbit-courier-monitor-1 Stopped 
 Container orbit-relay-1 Stopped 
 Container orbit-sol-1 Stopping 
 Container orbit-sirius-outpost-1 Stopped 
 Container orbit-sirius-1 Stopping 
 Container orbit-sol-1 Stopped 
 Container orbit-customs-1 Stopping 
 Container orbit-archive-1 Stopping 
 Container orbit-fleet-1 Stopping 
 Container orbit-hangar-1 Stopped 
 Container orbit-survey-north-1 Stopped 
 Container orbit-survey-south-1 Stopping 
 Container orbit-cartographer-1 Stopped 
 Container orbit-fleet-1 Stopped 
 Container orbit-barnard-1 Stopping 
 Container orbit-comms-1 Stopping 
 Container orbit-launchpad-1 Stopping 
 Container orbit-trappist-1 Stopped 
 Container orbit-gliese-1 Stopping 
 Container orbit-launchpad-1 Stopped 
 Container orbit-sirius-1 Stopped 
 Container orbit-archive-1 Stopped 
 Container orbit-survey-south-1 Stopped 
 Container orbit-comms-1 Stopped 
 Container orbit-gliese-1 Stopped 
 Container orbit-proxima-1 Stopping 
 Container orbit-customs-1 Stopped 
 Container orbit-barnard-1 Stopped 
 Container orbit-proxima-1 Stopped 
 Container orbit-terra-1 Stopping 
 Container orbit-terra-1 Stopped 
  0.1s  docker     compose stop       orbit  50ms
bay: the worktrees lose customs, comms, hangar, cartographer, archive, survey-north, survey-south, terra, proxima, barnard, sirius, gliese, trappist of main until bay start in main
```

Exit code: 0. The warning goes to stderr. The worktrees reach those services again after `bay start develop`.

## Entry

The Cobra command `stop` in `internal/cli` builds the `bay.Stack` with the `stack` method of `internal/cli/target.go` and calls `Run` on `workflow.ContainersStop` with a `*bay.State` that holds `Workspace` and `Stack`. No options of its own: no `--force`, no `--dry-run`.

## Steps in order

| # | Step                  | Dry run  | Does                                                                                                                                                                                                                                               | Writes          |
| - | --------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------- |
| 1 | `step.ContainersStop` | `DryRun` | `docker compose -p <BAY_PROJECT> stop`, through `engine.Engine.ComposeStop`. On main, warns when a worktree uses a service of main in mode `share`. In a worktree, warns each dock that shares an item from it, under `--dry-run` too, and goes on | container state |

```mermaid
flowchart LR
  cli(["bay stop feat/warp-drive"]) --> stop["step.ContainersStop<br/>docker compose -p orbit-feat-warp-drive stop"]
  stop --> main{"on main?"}
  main -->|"yes"| warn["a warning for each worktree<br/>that uses a service of main in mode share"]
  main -->|"no"| dock["a warning for each dock<br/>that shares an item from it"]
  dock --> kept(["containers, network and volumes stay"])
  warn --> kept
```


The containers, the network and the volumes stay, so `bay start` runs the same containers again. `bay undock` removes the containers with `step.ContainersRemove`, in `undock.md`.

## Types

| Type                 | Used for                                       |
| -------------------- | ---------------------------------------------- |
| `bay.Stack`          | The project and the path                       |
| `worktree.Checkouts` | The worktrees and their modes, for the warning |
| `engine.Engine`      | `ComposeStop`                                  |
