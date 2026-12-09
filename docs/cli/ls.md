# bay ls

`bay ls` prints a table of main and the worktrees, then a warning for each worktree it skipped. Behavior: `docs/spec/commands.md`, section `bay ls`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

With `feat/warp-drive` stopped by `bay stop`, `feat/sketch` made by `git worktree add`, and `probe-a` by `git worktree add --detach`:

```console
$ bay ls --all
  DOCK    BRANCH                        HOST                               CONTAINERS
* main    develop (main)                orbit.localhost                    29/30
  1       feat/warp-drive               feat-warp-drive.orbit.localhost    0/8
  -       feat/sketch                   -                                  -
  -       (detached d0ed7ce) probe-a    -                                  -
```

Exit code: 0. The `*` marks main, the checkout bay ran in. Dock 1 shows 0 of its 8 containers running. Main shows 29 of 30: `probe` is a job that exits 0. `feat/sketch` and `probe-a` have no state file, so they have no dock, host or containers, and sort after the docked ones. `probe-a` has no branch: its row shows its commit and its folder, and comes last.

From inside the worktree of `feat/warp-drive`, `bay ls` leaves out the worktrees with no state file, and the `*` moves to dock 1:

```console
$ bay ls
  DOCK    BRANCH             HOST                               CONTAINERS
  main    develop (main)     orbit.localhost                    29/30
* 1       feat/warp-drive    feat-warp-drive.orbit.localhost    0/8
```

Exit code: 0. A command run there with no branch, such as `bay start`, acts on the row with `*`.

Both columns of the options, with `feat/warp-drive` running:

```console
$ bay ls --modes --volumes
  DOCK    BRANCH             HOST                               CONTAINERS    VOLUMES    MODES
* main    develop (main)     orbit.localhost                    29/30         290MB
  1       feat/warp-drive    feat-warp-drive.orbit.localhost    7/8           0B         idp-users=copy tool-versions=share dotenv=copy portal-local=copy db_data=skip archive_data=skip bundle=share db=share infra=share archive=share survey=share dashboards=skip
```

Exit code: 0. The worktree shares `sol_bundle` and `relay_bundle` with main, so it owns 0B of volumes. On a host with 10GB of volumes, `docker system df -v` behind `--volumes` took 40s.

The path of each checkout, with `feat/warp-drive` running:

```console
$ bay ls --path
  DOCK    BRANCH             HOST                               CONTAINERS    PATH
* main    develop (main)     orbit.localhost                    29/30         ~/code/bay/scenario/orbit
  1       feat/warp-drive    feat-warp-drive.orbit.localhost    7/8           ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
```

Exit code: 0. A worktree that `bay dock` adopted shows the path git gave it, outside `.worktrees/`.

The containers of each checkout, after `docker stop orbit-feat-warp-drive-sol-1`:

```console
$ bay ls --containers
  DOCK    BRANCH             HOST                               CONTAINERS
* main    develop (main)     orbit.localhost                    29/30
            archive              running
            barnard              running
...
            sirius               running
            sirius-outpost       running
            sol                  running
            survey-north         running
            survey-south         running
            terra                running
            trappist             running
            trappist-outpost     running
  1       feat/warp-drive    feat-warp-drive.orbit.localhost    6/8
            bridge       running
            courier      running
            fleet        running
            launchpad    running
            portal       running
            probe        exited (0)
            relay        running
            sol          exited (143)
```

Exit code: 0. `sol` exited 143, the code of a SIGTERM. `probe` is the job, which exits 0. `bay ps feat/warp-drive` gives the full status of each one.

## Entry

The Cobra command `ls` in `internal/cli` calls `workflow.BaysList` with `Workspace`, `Volumes` from `--volumes`, `Modes` from `--modes`, `Path` from `--path`, `Containers` from `--containers` and `All` from `--all`. It prints the state with `cli.CheckoutTable`.

## Where the columns come from

```mermaid
flowchart LR
  git["git worktree list"] --> checkouts["worktree.Checkouts.All<br/>branch, dock, modes of each state file"]
  mainc["main, main dock"] --> read
  checkouts --> read["step.ListReadCheckouts<br/>checkouts, containers, sizes"]
  checkouts -->|"broken state file"| warn["step.ListWarnBroken<br/>bay: skipped path"]
  checkouts -->|"no state file, Undocked"| read
  read -->|"no state file, but a project"| orphans["step.ListWarnOrphans<br/>bay: branch runs project"]
  ps["docker ps -a, one call"] -->|"CONTAINERS, and --containers"| read
  df["docker system df -v"] -->|"--volumes"| read
  read --> table["cli.CheckoutTable<br/>one row per checkout, by dock, then the undocked by branch"]
  checkouts -->|"sources of the state files"| table
```


## Steps in order

| # | Step                     | Dry run | Does                                                                                                                                                                                                                                                     | Writes |
| - | ------------------------ | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 1 | `step.ListReadCheckouts` | `Run`   | Main and the worktrees into `Checkouts`, the ones with no state file into `Undocked` and, with `--all`, into `Checkouts` too, every container in one call into `ContainersOf`, and with `--volumes` every volume size in one more call into `Sizes` | state  |
| 2 | `step.ListWarnBroken`    | `Run`   | `bay: skipped <path>` on stderr for each worktree `worktree.Checkouts.All` skipped for a broken state file. `cli.Log.Warn`, so `--quiet` hides it                                                                                                        | stderr |
| 3 | `step.ListWarnOrphans`   | `Run`   | `bay: <branch> runs <project> but has no state file` on stderr for each worktree of `Undocked` whose project has containers in `ContainersOf` and belongs to no docked checkout. `cli.Log.Warn`                                                          | stderr |

## Types

| Type | Used for |
| ---- | -------- |
| `worktree.Repo`, `worktree.Checkouts`, `worktree.Checkout`, `worktree.State` | `Checkouts.Main`, `Checkouts.All`, `Checkouts.Broken`, `Checkouts.Undocked`, `Checkout.Docked`                                                                                                                                                                                  