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
  -       (detached 1772dd0) probe-a    -                                  -
```

Exit code: 0. The `*` marks main, the worktree bay ran in. Dock 1 shows 0 of its 8 containers running. Main shows 29 of 30: `probe` is a job that exits 0. `feat/sketch` and `probe-a` have no state file, so they have no dock, host or containers, and sort after the docked ones. `probe-a` has no branch: its row shows its commit and its folder, and comes last.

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
* main    develop (main)     orbit.localhost                    29/30         289.7MB
  1       feat/warp-drive    feat-warp-drive.orbit.localhost    7/8           0B         idp-users=copy tool-versions=share dotenv=copy portal-local=copy db_data=skip archive_data=skip bundle=share api=fresh workers=fresh queue=fresh front=fresh db=share infra=share archive=share survey=share outposts=skip dashboards=skip
```

Exit code: 0. The worktree shares `sol_bundle` and `relay_bundle` with main, so it owns 0B of volumes. On a host with 10GB of volumes, `docker system df -v` behind `--volumes` took 40s.

The path of each worktree, with `feat/warp-drive` running:

```console
$ bay ls --path
  DOCK    BRANCH             HOST                               CONTAINERS    PATH
* main    develop (main)     orbit.localhost                    29/30         ~/code/bay/scenario/orbit
  1       feat/warp-drive    feat-warp-drive.orbit.localhost    7/8           ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
```

Exit code: 0. A worktree that `bay dock` adopted shows the path git gave it, outside `.worktrees/`.

The containers of each worktree, after `docker stop orbit-feat-warp-drive-sol-1`:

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
