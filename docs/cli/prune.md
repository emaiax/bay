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
  0.1s  compose    relay              Stopped
  0.1s  compose    sirius-outpost     Stopped
  0.1s  compose    relay              Removed
  0.1s  compose    proxima-outpost    Stopped
  0.1s  compose    sirius-outpost     Removed
  0.1s  compose    bridge             Stopped
  0.1s  compose    proxima-outpost    Removed
  0.1s  compose    trappist-outpost   Stopped
  0.1s  compose    gliese-outpost     Stopped
  0.1s  compose    bridge             Removed
  0.1s  compose    courier            Stopped
  0.1s  compose    trappist-outpost   Removed
  0.1s  compose    portal             Stopped
  0.1s  compose    gliese-outpost     Removed
  0.1s  compose    barnard-outpost    Stopped
  0.1s  compose    courier            Removed
  0.1s  compose    portal             Removed
  0.1s  compose    probe              Stopped
  0.1s  compose    barnard-outpost    Removed
  0.1s  compose    probe              Removed
  0.1s  compose    sirius             Stopped
  0.1s  compose    sirius             Removed
  0.1s  compose    trappist           Stopped
  0.1s  compose    trappist           Removed
  0.1s  compose    sol                Stopped
  0.1s  compose    sol                Removed
  0.1s  compose    gliese             Stopped
  0.1s  compose    fleet              Stopped
  0.1s  compose    gliese             Removed
  0.1s  compose    fleet              Removed
  0.1s  compose    launchpad          Stopped
  0.1s  compose    barnard            Stopped
  0.1s  compose    launchpad          Removed
  0.1s  compose    proxima            Stopped
  0.1s  compose    barnard            Removed
  0.1s  compose    proxima            Removed
  0.1s  compose    terra              Stopped
  0.1s  compose    terra              Removed
  0.1s  compose    network default    Removed
  0.1s  docker     compose down       --remove-orphans  50ms
  0.1s  container  remove             19 containers of orbit-feat-colony-ship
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
  0.1s  dock       release            state file and override of orbit-feat-colony-ship
  0.1s  dock       release            ~/code/bay/scenario/orbit/.git/worktrees/orbit-feat-colony-ship/bay
  0.1s  dock       release            docker-compose.override.yml
  0.1s  worktree   remove             worktree orbit-feat-colony-ship
  0.1s  worktree   remove             ~/code/bay/scenario/orbit/.worktrees/orbit-feat-colony-ship
  0.1s  worktree   remove             Deleted branch feat/colony-ship (was 1a2b3c4).
```

Exit code: 0. It runs `bay undock --remove-worktree` on each branch. `feat/colony-ship` ran `db` in mode `fresh`, so the volumes of its six databases go with it.
