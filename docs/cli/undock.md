# bay undock

`bay undock [<branch> | <dock>]` removes the Compose project of a worktree, its volumes, its network, its state file and its override, then the worktree and the branch that `bay dock` created, when the worktree holds no work. `--remove-worktree` removes the worktree and its branch whoever created them, `--keep-worktree` keeps them. Behavior: `docs/spec/commands.md`, section `bay undock`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

The worktree `feat/star-map` that `bay dock` adopted:

```console
$ bay undock feat/star-map
  0.1s  cargo      run before undock  skip: no before command
  0.1s  compose                       Warning: No resource found to remove for project "orbit-feat-star-map".
  0.1s  docker     compose down       --remove-orphans  50ms
  0.1s  container  remove             0 containers of orbit-feat-star-map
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
  0.1s  dock       release            state file and override of orbit-star-map
  0.1s  dock       release            ~/code/bay/scenario/orbit/.git/worktrees/orbit-star-map/bay
  0.1s  dock       release            docker-compose.override.yml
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
  0.1s  compose    bridge             Stopped
  0.1s  compose    courier            Stopped
  0.1s  compose    portal             Stopped
  0.1s  compose    relay              Stopped
  0.1s  compose    portal             Removed
  0.1s  compose    relay              Removed
  0.1s  compose    bridge             Removed
  0.1s  compose    courier            Removed
  0.1s  compose    sol                Stopped
  0.1s  compose    probe              Stopped
  0.1s  compose    sol                Removed
  0.1s  compose    fleet              Stopped
  0.1s  compose    probe              Removed
  0.1s  compose    fleet              Removed
  0.1s  compose    launchpad          Stopped
  0.1s  compose    launchpad          Removed
  0.1s  compose    network default    Removed
  0.1s  docker     compose down       --remove-orphans  50ms
  0.1s  container  remove             8 containers of orbit-feat-warp-drive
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
  0.1s  dock       release            state file and override of orbit-feat-warp-drive
  0.1s  dock       release            ~/code/bay/scenario/orbit/.git/worktrees/orbit-feat-warp-drive/bay
  0.1s  dock       release            docker-compose.override.yml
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
would delete branch feat/warp-drive with git branch -D
```

Exit code: 0. `-d` refuses a branch with commits on no remote. `--force` switches to `-D`.
