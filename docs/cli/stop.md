# bay stop

`bay stop [<branch> | <dock>]` stops the containers of a worktree and keeps them. Behavior: `docs/spec/commands.md`, section `bay stop`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

A worktree:

```console
$ bay stop feat/warp-drive
  0.1s  compose    portal             Stopped
  0.1s  compose    relay              Stopped
  0.1s  compose    courier            Stopped
  0.1s  compose    bridge             Stopped
  0.1s  compose    sol                Stopped
  0.1s  compose    probe              Stopped
  0.1s  compose    fleet              Stopped
  0.1s  compose    launchpad          Stopped
  0.1s  docker     compose stop       50ms
  0.1s  container  stop               6 containers of orbit-feat-warp-drive
```

Exit code: 0. The 8 containers stay, stopped: `bay ls` shows `0/8`, and `bay start feat/warp-drive` runs the same ones again.

Main, while the worktrees use its services in mode `share`:

```console
$ bay stop develop
  0.1s  compose    blueprints-bridge  Stopped
  0.1s  compose    fleet-monitor      Stopped
  0.1s  compose    courier            Stopped
  0.1s  compose    bridge             Stopped
  0.1s  compose    portal             Stopped
  0.1s  compose    blueprints-portal  Stopped
  0.1s  compose    probe              Stopped
  0.1s  compose    courier-monitor    Stopped
  0.1s  compose    relay              Stopped
  0.1s  compose    gliese-outpost     Stopped
  0.1s  compose    proxima-outpost    Stopped
  0.1s  compose    barnard-outpost    Stopped
  0.1s  compose    sol                Stopped
  0.1s  compose    trappist-outpost   Stopped
  0.1s  compose    cartographer       Stopped
  0.1s  compose    hangar             Stopped
  0.1s  compose    survey-north       Stopped
  0.1s  compose    sirius-outpost     Stopped
  0.1s  compose    fleet              Stopped
  0.1s  compose    launchpad          Stopped
  0.1s  compose    barnard            Stopped
  0.1s  compose    archive            Stopped
  0.1s  compose    trappist           Stopped
  0.1s  compose    customs            Stopped
  0.1s  compose    sirius             Stopped
  0.1s  compose    survey-south       Stopped
  0.1s  compose    comms              Stopped
  0.1s  compose    gliese             Stopped
  0.1s  compose    proxima            Stopped
  0.1s  compose    terra              Stopped
  0.1s  docker     compose stop       50ms
  0.1s  container  stop               29 containers of orbit
bay: the worktrees lose customs, comms, hangar, cartographer, archive, survey-north, survey-south, terra, proxima, barnard, sirius, gliese, trappist, proxima-outpost, barnard-outpost, sirius-outpost, gliese-outpost, trappist-outpost of main until bay start in main dock
```

Exit code: 0. The warning goes to stderr. The worktrees reach those services again after `bay start develop`.

## Entry

The Cobra command `stop` in `internal/cli` loads the `bay.Cargo` with the `cargo` method of `internal/cli/target.go` and calls `Run` on `workflow.ContainerStop` with a `*run.State` that holds `Hangar` and `Cargo`. No options of its own: no `--force`, no `--dry-run`.

## Steps in order

| #   | Step             | Dry run | Does                                                                                                                                                                                                                                               | Writes          |
| --- | ---------------- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------- |
| 1   | `container.Stop` | `Plan`  | `docker compose -p <BAY_PROJECT> stop`, through `engine.Engine.ComposeStop`. On main, warns when a worktree uses a service of main in mode `share`. In a worktree, warns each dock that shares an item from it, under `--dry-run` too, and goes on | container state |

```mermaid
flowchart LR
  cli(["bay stop feat/warp-drive"]) --> consumers["a warning for each dock<br/>that shares an item from it"]
  consumers --> stop["container.Stop<br/>docker compose -p orbit-feat-warp-drive stop"]
  stop --> main{"on main?"}
  main -->|"yes"| warn["a warning for the services of main<br/>that a worktree uses in mode share"]
  main -->|"no"| kept(["containers, network and volumes stay"])
  warn --> kept
```


The containers, the network and the volumes stay, so `bay start` runs the same containers again. `bay undock` removes the containers with `container.Remove`, in `undock.md`.

## Types

| Type            | Used for                                          |
| --------------- | ------------------------------------------------- |
| `bay.Cargo`     | The project and the path                          |
| `bay.Repo`      | The worktrees and their modes, for the warning    |
| `engine.Engine` | `ContainerCount`, for the line, and `ComposeStop` |
