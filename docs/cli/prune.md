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
  0.1s  compose    portal             Stopped
  0.1s  compose    proxima-outpost    Stopped
  0.1s  compose    portal             Removed
  0.1s  compose    proxima-outpost    Removed
  0.1s  compose    bridge             Stopped
  0.1s  compose    bridge             Removed
  0.1s  compose    probe              Stopped
  0.1s  compose    sirius-outpost     Stopped
  0.1s  compose    probe              Removed
  0.1s  compose    relay              Stopped
  0.1s  compose    sirius-outpost     Removed
  0.1s  compose    gliese-outpost     Stopped
  0.1s  compose    relay              Removed
  0.1s  compose    barnard-outpost    Stopped
  0.1s  compose    gliese-outpost     Removed
  0.1s  compose    trappist-outpost   Stopped
  0.1s  compose    barnard-outpost    Removed
  0.1s  compose    courier            Stopped
  0.1s  compose    trappist-outpost   Removed
  0.1s  compose    courier            Removed
  0.1s  compose    sol                Stopped
  0.1s  compose    sol                Removed
  0.1s  compose    sirius             Stopped
  0.1s  compose    sirius             Removed
  0.1s  compose    trappist           Stopped
  0.1s  compose    trappist           Removed
  0.1s  compose    fleet              Stopped
  0.1s  compose    fleet              Removed
  0.1s  compose    gliese             Stopped
  0.1s  compose    gliese             Removed
  0.1s  compose    launchpad          Stopped
  0.1s  compose    launchpad          Removed
  0.1s  compose    barnard            Stopped
  0.1s  compose    barnard            Removed
  0.1s  compose    proxima            Stopped
  0.1s  compose    proxima            Removed
  0.1s  compose    terra              Stopped
  0.1s  compose    terra              Removed
  0.1s  compose    network default    Removed
  0.1s  docker     compose down       --remove-orphans  50ms
  0.1s  containers remove             19 containers of orbit-feat-colony-ship
  0.1s  docker     volume rm          orbit-feat-colony-ship_archive_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_barnard_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_gliese_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_hangar_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_launchpad_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_proxima_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_sirius_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_survey_north_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_survey_south_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_terra_data  50ms
  0.1s  docker     volume rm          orbit-feat-colony-ship_trappist_data  50ms
  0.1s  cargo      drop volumes       11 volumes of the dock
  0.1s  docker     network disconnect orbit-feat-colony-ship_bay orbit-archive-1  50ms
  0.1s  docker     network disconnect orbit-feat-colony-ship_bay orbit-cartographer-1  50ms
  0.1s  docker     network disconnect orbit-feat-colony-ship_bay orbit-comms-1  50ms
  0.1s  docker     network disconnect orbit-feat-colony-ship_bay orbit-customs-1  50ms
  0.1s  docker     network disconnect orbit-feat-colony-ship_bay orbit-hangar-1  50ms
  0.1s  docker     network disconnect orbit-feat-colony-ship_bay orbit-survey-north-1  50ms
  0.1s  docker     network disconnect orbit-feat-colony-ship_bay orbit-survey-south-1  50ms
  0.1s  docker     network rm         orbit-feat-colony-ship_bay  50ms
  0.1s  network    remove             orbit-feat-colony-ship_bay
  0.1s  cargo      run after undock   skip: no after command
  0.1s  worktree   release            state file and override of orbit-feat-colony-ship
  0.1s  worktree   release            ~/code/bay/scenario/orbit/.git/worktrees/orbit-feat-colony-ship/bay
  0.1s  worktree   release            docker-compose.override.yml
  0.1s  worktree   remove             worktree orbit-feat-colony-ship
  0.1s  worktree   remove             ~/code/bay/scenario/orbit/.worktrees/orbit-feat-colony-ship
  0.1s  worktree   remove             Deleted branch feat/colony-ship (was 1a2b3c4).
```

Exit code: 0. It runs `bay undock --remove-worktree` on each branch. `feat/colony-ship` ran `db` in mode `fresh`, so the volumes of its six databases go with it. As with `bay undock`, a shell inside a worktree prune removed goes to main through the function of `bay shell-init`, or gets the warning `the shell is in the worktree bay removed. Run cd <main>`.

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
