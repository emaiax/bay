# bay undock

`bay undock [<branch> | <dock>]` removes the Compose project of a checkout, its volumes, its network, its state file and its override, then the worktree and the branch that `bay dock` created, when the worktree holds no work. `--remove-worktree` removes the worktree and its branch whoever created them, `--keep-worktree` keeps them. Behavior: `docs/spec/commands.md`, section `bay undock`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

The worktree `feat/star-map` that `bay dock` adopted, which stays with its branch:

```console
$ bay undock feat/star-map
  0.1s  cargo      run before undock  skip: no before command
  0.1s  compose                       Warning: No resource found to remove for project "orbit-feat-star-map".
  0.1s  docker     compose down       --remove-orphans  50ms
  0.1s  containers remove             0 containers of orbit-feat-star-map
  0.1s  cargo      drop volumes       skip: no volume
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-archive-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-barnard-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-barnard-outpost-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-cartographer-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-comms-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-customs-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-gliese-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-gliese-outpost-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-hangar-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-proxima-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-proxima-outpost-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-sirius-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-sirius-outpost-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-survey-north-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-survey-south-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-terra-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-trappist-1  50ms
  0.1s  docker     network disconnect orbit-feat-star-map_bay orbit-trappist-outpost-1  50ms
  0.1s  docker     network rm         orbit-feat-star-map_bay  50ms
  0.1s  network    remove             orbit-feat-star-map_bay
  0.1s  cargo      run after undock   skip: no after command
  0.1s  worktree   release            state file and override of orbit-star-map
  0.1s  worktree   release            ~/code/bay/scenario/orbit/.git/worktrees/orbit-star-map/bay
  0.1s  worktree   release            docker-compose.override.yml
```

Exit code: 0. `~/code/orbit-star-map` and the branch `feat/star-map` stay. `bay ls` no longer lists the worktree.

The plan of the same command:

```console
$ bay undock feat/star-map --dry-run
dry run: nothing removed
[cargo run before undock] skip: no before command
would run docker compose -p orbit-feat-star-map down --remove-orphans
[cargo drop volumes] skip: no volume
would disconnect orbit-archive-1 from orbit-feat-star-map_bay
would disconnect orbit-barnard-1 from orbit-feat-star-map_bay
would disconnect orbit-barnard-outpost-1 from orbit-feat-star-map_bay
would disconnect orbit-cartographer-1 from orbit-feat-star-map_bay
would disconnect orbit-comms-1 from orbit-feat-star-map_bay
would disconnect orbit-customs-1 from orbit-feat-star-map_bay
would disconnect orbit-gliese-1 from orbit-feat-star-map_bay
would disconnect orbit-gliese-outpost-1 from orbit-feat-star-map_bay
would disconnect orbit-hangar-1 from orbit-feat-star-map_bay
would disconnect orbit-proxima-1 from orbit-feat-star-map_bay
would disconnect orbit-proxima-outpost-1 from orbit-feat-star-map_bay
would disconnect orbit-sirius-1 from orbit-feat-star-map_bay
would disconnect orbit-sirius-outpost-1 from orbit-feat-star-map_bay
would disconnect orbit-survey-north-1 from orbit-feat-star-map_bay
would disconnect orbit-survey-south-1 from orbit-feat-star-map_bay
would disconnect orbit-terra-1 from orbit-feat-star-map_bay
would disconnect orbit-trappist-1 from orbit-feat-star-map_bay
would disconnect orbit-trappist-outpost-1 from orbit-feat-star-map_bay
would remove network orbit-feat-star-map_bay if it exists
[cargo run after undock] skip: no after command
would remove the state file and docker-compose.override.yml of ~/code/orbit-star-map
```

Exit code: 0.

With `--remove-worktree`, on `feat/warp-drive`:

```console
$ bay undock feat/warp-drive --remove-worktree
  0.1s  cargo      run before undock  skip: no before command
  0.1s  compose    relay              Stopped
  0.1s  compose    portal             Stopped
  0.1s  compose    courier            Stopped
  0.1s  compose    bridge             Stopped
  0.1s  compose    relay              Removed
  0.1s  compose    bridge             Removed
  0.1s  compose    courier            Removed
  0.1s  compose    portal             Removed
  0.1s  compose    probe              Stopped
  0.1s  compose    sol                Stopped
  0.1s  compose    probe              Removed
  0.1s  compose    sol                Removed
  0.1s  compose    fleet              Stopped
  0.1s  compose    fleet              Removed
  0.1s  compose    launchpad          Stopped
  0.1s  compose    launchpad          Removed
  0.1s  compose    network default    Removed
  0.1s  docker     compose down       --remove-orphans  50ms
  0.1s  containers remove             8 containers of orbit-feat-warp-drive
  0.1s  docker     volume rm          orbit-feat-warp-drive_archive_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_barnard_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_gliese_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_hangar_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_launchpad_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_proxima_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_sirius_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_survey_north_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_survey_south_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_terra_data  50ms
  0.1s  docker     volume rm          orbit-feat-warp-drive_trappist_data  50ms
  0.1s  cargo      drop volumes       11 volumes of the dock
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-archive-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-barnard-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-barnard-outpost-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-cartographer-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-comms-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-customs-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-gliese-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-gliese-outpost-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-hangar-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-proxima-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-proxima-outpost-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-sirius-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-sirius-outpost-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-survey-north-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-survey-south-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-terra-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-trappist-1  50ms
  0.1s  docker     network disconnect orbit-feat-warp-drive_bay orbit-trappist-outpost-1  50ms
  0.1s  docker     network rm         orbit-feat-warp-drive_bay  50ms
  0.1s  network    remove             orbit-feat-warp-drive_bay
  0.1s  cargo      run after undock   skip: no after command
  0.1s  worktree   release            state file and override of orbit-feat-warp-drive
  0.1s  worktree   release            ~/code/bay/scenario/orbit/.git/worktrees/orbit-feat-warp-drive/bay
  0.1s  worktree   release            docker-compose.override.yml
  0.1s  worktree   remove             worktree orbit-feat-warp-drive
  0.1s  worktree   remove             ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
  0.1s  worktree   remove             Deleted branch feat/warp-drive (was 1a2b3c4).
```

Exit code: 0. Compose created the volumes of the project: `launchpad_data` for the `launchpad` of the worktree, and those of the services that the override scales to 0. bay removes them with the project.

The plan of the same command:

```console
$ bay undock feat/warp-drive --remove-worktree --dry-run
dry run: nothing removed
[cargo run before undock] skip: no before command
would run docker compose -p orbit-feat-warp-drive down --remove-orphans
would remove volume orbit-feat-warp-drive_archive_data
would remove volume orbit-feat-warp-drive_barnard_data
would remove volume orbit-feat-warp-drive_gliese_data
would remove volume orbit-feat-warp-drive_hangar_data
would remove volume orbit-feat-warp-drive_launchpad_data
would remove volume orbit-feat-warp-drive_proxima_data
would remove volume orbit-feat-warp-drive_sirius_data
would remove volume orbit-feat-warp-drive_survey_north_data
would remove volume orbit-feat-warp-drive_survey_south_data
would remove volume orbit-feat-warp-drive_terra_data
would remove volume orbit-feat-warp-drive_trappist_data
would disconnect orbit-archive-1 from orbit-feat-warp-drive_bay
would disconnect orbit-barnard-1 from orbit-feat-warp-drive_bay
would disconnect orbit-barnard-outpost-1 from orbit-feat-warp-drive_bay
would disconnect orbit-cartographer-1 from orbit-feat-warp-drive_bay
would disconnect orbit-comms-1 from orbit-feat-warp-drive_bay
would disconnect orbit-customs-1 from orbit-feat-warp-drive_bay
would disconnect orbit-gliese-1 from orbit-feat-warp-drive_bay
would disconnect orbit-gliese-outpost-1 from orbit-feat-warp-drive_bay
would disconnect orbit-hangar-1 from orbit-feat-warp-drive_bay
would disconnect orbit-proxima-1 from orbit-feat-warp-drive_bay
would disconnect orbit-proxima-outpost-1 from orbit-feat-warp-drive_bay
would disconnect orbit-sirius-1 from orbit-feat-warp-drive_bay
would disconnect orbit-sirius-outpost-1 from orbit-feat-warp-drive_bay
would disconnect orbit-survey-north-1 from orbit-feat-warp-drive_bay
would disconnect orbit-survey-south-1 from orbit-feat-warp-drive_bay
would disconnect orbit-terra-1 from orbit-feat-warp-drive_bay
would disconnect orbit-trappist-1 from orbit-feat-warp-drive_bay
would disconnect orbit-trappist-outpost-1 from orbit-feat-warp-drive_bay
would remove network orbit-feat-warp-drive_bay if it exists
[cargo run after undock] skip: no after command
would remove the state file and docker-compose.override.yml of ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
would remove worktree ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
would delete branch feat/warp-drive with git branch -d
```

Exit code: 0. `-d` refuses a branch with commits on no remote. `--force` switches to `-D`.

Run from inside the worktree it removes, the function of `bay shell-init` takes the shell to main. Without it, bay ends with the warning `the shell is in the worktree bay removed. Run cd <main>`.

## Entry

The Cobra command `undock` in `internal/cli` runs `runUndock` of `internal/cli/maintenance.go`. It builds the `bay.Stack` with the `stack` method of `internal/cli/target.go` and calls `Run` on `workflow.BaysUndock` with a `*bay.State` that holds `Workspace`, `Stack`, `Worktree`, `Keep`, `Force` and `DryRun`. `--remove-worktree` and `--keep-worktree` together exit 2. With `--remove-worktree` and a branch that names a worktree an earlier `bay undock` left, `worktree.Checkouts.Released` finds its checkout, `bay.Workspace.StackFor` gives its Stack, and `runUndock` calls `workflow.BaysUndockReleased` instead: `step.WorktreeCheckSafe`, then `step.WorktreeRemove`, with nothing of Docker, since the stack is gone. `bay prune` calls the same workflow with `Worktree: true` and `Merged: true`, in `prune.md`.

| Option                 | State      | Read by                                                                                                                                                          |
| ---------------------- | ---------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `--remove-worktree`    | `Worktree` | `step.WorktreeCheckSafe`, `step.WorktreeRemove`                                                                                                                  |
| `--keep-worktree`      | `Keep`     | `step.WorktreeCheckSafe`                                                                                                                                         |
| `--force`              | `Force`    | `step.WorktreeCheckConsumers`, `step.WorktreeCheckSafe`, `step.CargoRunBeforeUndock`, `step.CargoRunAfterUndock`, `step.ContainersRemove`, `step.WorktreeRemove` |
| `--dry-run`            | `DryRun`   | `step.WorktreeCheckConsumers`, `step.WorktreeCheckSafe`, every step                                                                                              |
| none, from `bay prune` | `Merged`   | `step.WorktreeCheckSafe`, `step.WorktreeRemove`                                                                                                                  |
| none, from `bay prune` | `Pruning`  | `step.WorktreeCheckConsumers`                                                                                                                                    |

## Workflows

The reverse order of `bay dock`: containers, volumes, network, worktree, between the `before.undock` and the `after.undock` commands.

`step.WorktreeCheckConsumers` and `step.WorktreeCheckSafe` decide whether anything goes. With `--dry-run`, `step.WorktreeCheckSafe` prints `dry run: nothing removed` and each step after it prints its `would` line.

```mermaid
flowchart LR
  cli(["bay undock feat/warp-drive"]) --> src{"another dock shares<br/>an item from it?"}
  src -->|"yes, without --force"| no0(["error: shares db from this dock"])
  src -->|"no, or a warning with --force"| main{"main?"}
  main -->|"yes"| no1(["error: bay undock never removes main"])
  main -->|"no"| wt{"--remove-worktree<br/>without --force?"}
  wt -->|"yes"| work{"uncommitted changes, or commits on no remote<br/>and not merged from bay prune?"}
  work -->|"yes"| no2(["error: has uncommitted changes"])
  work -->|"no"| remove
  wt -->|"no"| remove
  subgraph remove ["the reverse order of bay dock"]
    direction LR
    hook1["step.CargoRunBeforeUndock<br/>before.undock"] --> down["step.ContainersRemove<br/>docker compose down"] --> vols["step.CargoDropVolumes<br/>every volume of the project"]
    vols --> net["step.NetworkRemove<br/>disconnect, then remove"]
    net --> hook2["step.CargoRunAfterUndock<br/>after.undock"]
    hook2 --> release["step.WorktreeRelease<br/>state file, override"]
    release --> gone["step.WorktreeRemove<br/>with --remove-worktree, or what bay dock created"]
  end
  gone --> again{"work now?"}
  again -->|"yes, bay dock created it, no flag"| keep(["warning: keeps its worktree"])
  again -->|"no"| bye(["worktree gone, and the branch bay dock created"])
```


## Steps in order

| # | Step                          | Dry run  | Does                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Writes               |
| - | ----------------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------- |
| 1 | `step.WorktreeCheckConsumers` | `Run`    | Refuses a dock that other docks share an item from, one line per dock: `feat/mid shares db from this dock. Undock or reset it first, or pass --force`. A dock the chain only passed through is no source. With `--force`, warns `feat/mid loses db. Run bay link feat/mid once this dock runs it again, or bay reset feat/mid` and goes on. A dock `bay prune` removes too counts no more                                                                                                                                                                                                                                                                                                                                                                      | nothing              |
| 2 | `step.WorktreeCheckSafe`      | `Run`    | Refuses main: `bay undock never removes main`. With `--remove-worktree` and without `--force`, refuses uncommitted changes (`<branch> has uncommitted changes:`), and commits on no remote unless `Merged` (`<branch> has commits on no remote:`). With neither flag, on a worktree `bay dock` created, sets `Owned`. Under any flag, sets `KeepBranch` when `bay dock` did not create the branch. With `--dry-run`, then prints `dry run: nothing removed`                                                                                                                                                                                                                                                                                                    | nothing              |
| 3 | `step.CargoRunBeforeUndock`   | `DryRun` | The `before.undock` commands of each cargo, through `cargo.Shell`, before the containers are removed. A failure exits 1 before anything is removed. With `--force`, it is a warning and the command goes on. With none: `[cargo run before undock] skip: no before command`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | what the commands do |
| 4 | `step.ContainersRemove`       | `DryRun` | `docker compose down --remove-orphans`. With `--force`, a Compose error falls back to `engine.Engine.RemoveProject`, by label                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | containers           |
| 5 | `step.CargoDropVolumes`       | `DryRun` | Every volume of the project, by name prefix and by Compose label. With none: `[cargo drop volumes] skip: no volume`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Docker volumes       |
| 6 | `step.NetworkRemove`          | `DryRun` | Disconnects every container left on the network, of main or of the docks it shares from, which keep running, then removes it. Under `--dry-run`, leaves the containers of the worktree out of the list by their Compose label, since they are still up. It lists them with `docker ps -a`, so stopped containers of main count too.                                                                                                                                                                                                                                                                                                                                                                                                                            | Docker network       |
| 7 | `step.CargoRunAfterUndock`    | `DryRun` | The `after.undock` commands of each cargo, once the project, its volumes and its network are gone. A failure is a warning. With none: `[cargo run after undock] skip: no after command`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | what the commands do |
| 8 | `step.WorktreeRelease`        | `DryRun` | Removes the state file and the override, keeping the hashes of `brought` in `bay-brought` next to it for `--remove-worktree`. The checkout leaves `bay ls`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | state file, override |
| 9 | `step.WorktreeRemove`         | `DryRun` | With `Worktree` or `Owned`: checks for work again, then `git worktree remove --force`, then `git branch -D` for `Merged`, `--force` or a branch `bay dock` created, else `-d`. `Owned` with work keeps the worktree and warns `<branch> keeps its worktree, which has uncommitted changes. Once that work is safe, run bay undock <branch> --remove-worktree`. With `KeepBranch`, keeps the branch: `[kept] branch <branch>: it was there before bay dock`. A `-d` refused for a pushed branch keeps it with a warning. A branch `bay dock` created that the worktree left, for another branch or a detached HEAD, stays with a warning: `kept branch <created>, which bay dock created: the worktree was on <branch>. Delete it with git branch -d <created>` | worktree, branch     |

A failure names the steps already done through `Done:`, in `README.md`.

## Types

| Type            | Used for                                                                                                                                                               |
| --------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `worktree.Git`  | `worktree.Repo.DeleteBranch` returns what `git branch -d` or `-D` printed, which `step.WorktreeRemove` reads                                                           |
| `bay.Stack`     | Project, network and path                                                                                                                                              |
| `engine.Engine` | `ContainerCount`, `ComposeDown`, `RemoveProject`, `Volumes`, `ProjectVolumes`, `RemoveVolume`, `NetworkContainers`, `ProjectContainers`, `Disconnect`, `RemoveNetwork` |
