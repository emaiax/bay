# bay prune

`bay prune` lists the worktrees whose branch is merged and, with `--yes`, removes each one. Behavior: `docs/spec/commands.md`, section `bay prune`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

After `feat/colony-ship` got a commit, was pushed with `git push -u` and merged into `develop`:

```console
$ bay prune
feat/colony-ship
```

Exit code: 0. Without `--yes`, bay only lists the branches.

With `--yes`:

```console
$ bay prune --yes
feat/colony-ship
  0.1s  cargo      run before undock  skip: no before command
  0.1s  containers remove             orbit-feat-colony-ship
 Container orbit-feat-colony-ship-trappist-1 Stopping 
 Container orbit-feat-colony-ship-sirius-1 Stopping 
 Container orbit-feat-colony-ship-relay-1 Stopping 
 Container orbit-feat-colony-ship-bridge-1 Stopping 
 Container orbit-feat-colony-ship-courier-1 Stopping 
 Container orbit-feat-colony-ship-portal-1 Stopping 
 Container orbit-feat-colony-ship-portal-1 Stopped 
 Container orbit-feat-colony-ship-portal-1 Removing 
 Container orbit-feat-colony-ship-portal-1 Removed 
 Container orbit-feat-colony-ship-relay-1 Stopped 
 Container orbit-feat-colony-ship-relay-1 Removing 
 Container orbit-feat-colony-ship-relay-1 Removed 
 Container orbit-feat-colony-ship-courier-1 Stopped 
 Container orbit-feat-colony-ship-courier-1 Removing 
 Container orbit-feat-colony-ship-courier-1 Removed 
 Container orbit-feat-colony-ship-bridge-1 Stopped 
 Container orbit-feat-colony-ship-bridge-1 Removing 
 Container orbit-feat-colony-ship-bridge-1 Removed 
 Container orbit-feat-colony-ship-probe-1 Stopping 
 Container orbit-feat-colony-ship-sol-1 Stopping 
 Container orbit-feat-colony-ship-probe-1 Stopped 
 Container orbit-feat-colony-ship-probe-1 Removing 
 Container orbit-feat-colony-ship-trappist-1 Stopped 
 Container orbit-feat-colony-ship-trappist-1 Removing 
 Container orbit-feat-colony-ship-sirius-1 Stopped 
 Container orbit-feat-colony-ship-sirius-1 Removing 
 Container orbit-feat-colony-ship-probe-1 Removed 
 Container orbit-feat-colony-ship-trappist-1 Removed 
 Container orbit-feat-colony-ship-gliese-1 Stopping 
 Container orbit-feat-colony-ship-sirius-1 Removed 
 Container orbit-feat-colony-ship-sol-1 Stopped 
 Container orbit-feat-colony-ship-sol-1 Removing 
 Container orbit-feat-colony-ship-sol-1 Removed 
 Container orbit-feat-colony-ship-fleet-1 Stopping 
 Container orbit-feat-colony-ship-gliese-1 Stopped 
 Container orbit-feat-colony-ship-gliese-1 Removing 
 Container orbit-feat-colony-ship-gliese-1 Removed 
 Container orbit-feat-colony-ship-fleet-1 Stopped 
 Container orbit-feat-colony-ship-fleet-1 Removing 
 Container orbit-feat-colony-ship-fleet-1 Removed 
 Container orbit-feat-colony-ship-launchpad-1 Stopping 
 Container orbit-feat-colony-ship-proxima-1 Stopping 
 Container orbit-feat-colony-ship-barnard-1 Stopping 
 Container orbit-feat-colony-ship-launchpad-1 Stopped 
 Container orbit-feat-colony-ship-launchpad-1 Removing 
 Container orbit-feat-colony-ship-launchpad-1 Removed 
 Container orbit-feat-colony-ship-barnard-1 Stopped 
 Container orbit-feat-colony-ship-barnard-1 Removing 
 Container orbit-feat-colony-ship-barnard-1 Removed 
 Container orbit-feat-colony-ship-proxima-1 Stopped 
 Container orbit-feat-colony-ship-proxima-1 Removing 
 Container orbit-feat-colony-ship-proxima-1 Removed 
 Container orbit-feat-colony-ship-terra-1 Stopping 
 Container orbit-feat-colony-ship-terra-1 Stopped 
 Container orbit-feat-colony-ship-terra-1 Removing 
 Container orbit-feat-colony-ship-terra-1 Removed 
 Network orbit-feat-colony-ship_default Removing 
 Network orbit-feat-colony-ship_default Removed 
  0.1s  docker     compose down       orbit-feat-colony-ship  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_archive_data, orbit-feat-colony-ship_barnard_data, orbit-feat-colony-ship_gliese_data +8  50ms
  0.1s  cargo      drop volumes       11 volumes
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_archive_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_barnard_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_gliese_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_hangar_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_launchpad_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_proxima_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_sirius_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_survey_north_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_survey_south_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_terra_data
  0.1s  cargo      drop volumes       orbit-feat-colony-ship_trappist_data
  0.1s  docker     network disconnect orbit-feat-colony-ship_bay ×7  50ms
  0.1s  docker     network rm         orbit-feat-colony-ship_bay  50ms
  0.1s  network    remove             orbit-feat-colony-ship_bay
  0.1s  cargo      run after undock   skip: no after command
  0.1s  worktree   release            ~/code/bay/scenario/orbit/.worktrees/orbit-feat-colony-ship: removed the state file and docker-compose.override.yml
  0.1s  worktree   remove             ~/code/bay/scenario/orbit/.worktrees/orbit-feat-colony-ship
  0.1s  worktree   remove             Deleted branch feat/colony-ship (was 1a2b3c4).
```

Exit code: 0. It runs `bay undock --worktree` on each branch. `feat/colony-ship` ran `db` in mode `fresh`, so the volumes of its six databases go with it.

## Entry

The Cobra command `prune` in `internal/cli` calls `workflow.BaysPrune` with `Workspace`, `Yes` and `Err`. It exits 1 when `Failed` is not empty.

| Option  | State | Read by                      |
| ------- | ----- | ---------------------------- |
| `--yes` | `Yes` | `step.PruneRemoveCandidates` |

## Workflows

`step.PruneRemoveCandidates` runs `workflow.BaysUndock` once per candidate, with its Stack, `Worktree: true`, `Merged: true` and the paths of the other candidates in `Pruning`: every step of `undock.md`. A dock that another candidate shares from is no source of a dock that stays, so its undock goes on.

```mermaid
flowchart LR
  cli(["bay prune"]) --> fetch["step.PruneFindCandidates<br/>git fetch --prune origin"]
  fetch --> clean{"each worktree:<br/>no uncommitted changes?"}
  clean -->|"no"| skip(["not a candidate"])
  clean -->|"yes"| merged{"worktree.Checkout.MergedInto<br/>merged into the base?"}
  merged -->|"yes"| cand["candidate"]
  merged -->|"no"| squash{"upstream gone, and its files<br/>match the base after a squash merge?"}
  squash -->|"yes"| cand
  squash -->|"no"| skip
  cand --> source{"a dock prune keeps<br/>shares an item from it?"}
  source -->|"yes"| kept(["kept, with a warning"])
  source -->|"no"| list["step.PruneListCandidates<br/>the branch of each"]
  list --> yes{"--yes?"}
  yes -->|"no"| listed(["exit 0, nothing removed"])
  yes -->|"yes"| remove["step.PruneRemoveCandidates<br/>workflow.BaysUndock per candidate"]
  remove --> failed{"one failed?"}
  failed -->|"yes"| exit1(["exit 1, the next ones still ran"])
  failed -->|"no"| exit0(["exit 0"])
```


## Steps in order

| # | Step                         | Dry run | Does                                                                                                                                                                                                                                                                                                                                                                                                     | Writes       |
| - | ---------------------------- | ------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------ |
| 1 | `step.PruneFindCandidates`   | `Run`   | `git fetch --prune origin`, then the clean worktrees whose branch is merged into the base, or whose upstream is gone and whose files match the base after a squash merge. Keeps, with `bay prune keeps feat/api: feat/mid shares db from it`, a dock that a dock prune keeps shares from, until no such dock is left. Then puts each consumer before its source, so a consumer that fails to go keeps it | `Candidates` |
| 2 | `step.PruneListCandidates`   | `Run`   | The branch of each candidate, or `nothing to prune`                                                                                                                                                                                                                                                                                                                                                      | stdout       |
| 3 | `step.PruneRemoveCandidates` | `Run`   | With `--yes`, runs `workflow.BaysUndock` on each candidate. A failure prints `bay: <branch>: <message>` to `Err` and the next candidate still runs                                                                                                                                                                                                                                                       | `Failed`     |

## Types

| Type                                                       | Used for                                                                                 |
| ---------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `worktree.Repo`, `worktree.Checkouts`, `worktree.Checkout` | `Fetch`, `Checkouts.All`, `Changes`, `DefaultRef`, `MergedInto`                          |
| `worktree.Git`                                             | `merge-base`, `diff --quiet`, `for-each-ref` and `rev-list`, through `worktree.Checkout` |
| The classes of `undock.md`                                 | Each removal                                                                             |
