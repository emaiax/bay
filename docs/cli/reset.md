# bay reset

`bay reset [<branch> | <dock>] [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--keep-volumes] [--yes] [--dry-run]` makes the stack of a worktree again from the current config. Without `--keep-volumes` it removes the containers and the volumes, keeps the checkout and asks every mode again, as `bay undock` then `bay dock`. With `--keep-volumes` it rewrites the files, the override and the state file of the worktree and touches no data: run it after `.bay.yaml` gains or loses an item, or to turn a service on or off in one worktree. Behavior: `docs/spec/commands.md`, section `bay reset`.

## Example with orbit

A fresh sandbox of `docs/cli/README.md`, section "The orbit examples": `bay dock feat/warp-drive --yes` with the item `dashboards` out of `.bay.yaml`, then `.bay.yaml` in main got it back in `cargo.services`, after `survey`:

```yaml
    dashboards:
      names: [blueprints-portal, blueprints-bridge, fleet-monitor, courier-monitor]
      ask: [skip, fresh]
      mode: skip
```

With `--keep-volumes`, the new item takes its mode, and the others keep theirs:

```console
$ bay reset feat/warp-drive --keep-volumes --yes
  0.1s  cargo      keep modes         dashboards skip, new
  0.1s  cargo      resolve sources    skip: every share from main
  0.1s  cargo      bring files        kept idp-users.yaml in the worktree
  0.1s  cargo      bring files        kept .tool-versions in the worktree
  0.1s  cargo      bring files        kept apps/sol/.tool-versions in the worktree
  0.1s  cargo      rewrite files      apps/bridge/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:26604
  0.1s  cargo      rewrite files      apps/portal/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:26604
  0.1s  cargo      rewrite files      apps/sol/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:26604
  0.1s  cargo      rewrite files      apps/portal/.env.local: bay block, 1 port moved
  0.1s  cargo      rewrite files        localhost:13000 -> localhost:21524
  0.1s  worktree   write override     docker-compose.override.yml
  0.1s  worktree   write state        modes idp-users=copy tool-versions=share dotenv=copy portal-local=copy db_data=skip archive_data=skip bundle=share db=share infra=share archive=share survey=share dashboards=skip
  0.1s  network    create             orbit-feat-warp-drive_bay already exists
  0.1s  docker     network connect    orbit-feat-warp-drive_bay terra  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay proxima  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay barnard  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay sirius  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay gliese  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay trappist  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay proxima-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay barnard-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay sirius-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay gliese-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay trappist-outpost  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay customs  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay comms  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay hangar  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay cartographer  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay archive  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay survey-north  already connected
  0.1s  docker     network connect    orbit-feat-warp-drive_bay survey-south  already connected
  0.1s  cargo      connect services   connect dock orbit-feat-warp-drive_bay to main

feat/warp-drive, dock 1, feat-warp-drive.orbit.localhost

  bridge     :8081   http://feat-warp-drive.orbit.localhost:26605
  launchpad  :6379   http://feat-warp-drive.orbit.localhost:24903
  portal     :8080   http://feat-warp-drive.orbit.localhost:26604
  relay      :4000   http://feat-warp-drive.orbit.localhost:22524
  sol        :3000   http://feat-warp-drive.orbit.localhost:21524

Variables: bay env feat/warp-drive
```

Exit code: 0. `blueprints-portal`, `blueprints-bridge`, `fleet-monitor` and `courier-monitor` get `scale: 0` in the override, so the URLs leave them out.

`--inherit` turns them on in this worktree:

```console
$ bay reset feat/warp-drive --keep-volumes --inherit dashboards=fresh --yes
  0.1s  cargo      keep modes         dashboards skip to fresh
...
  blueprints-bridge  :6007   http://feat-warp-drive.orbit.localhost:24531
  blueprints-portal  :6006   http://feat-warp-drive.orbit.localhost:24530
  courier-monitor    :8088   http://feat-warp-drive.orbit.localhost:26612
  fleet-monitor      :8087   http://feat-warp-drive.orbit.localhost:26611
```

Exit code: 0. `bay start feat/warp-drive` then ran 11 containers, the four dashboards among them. After `bay reset feat/warp-drive --keep-volumes --inherit dashboards=skip --yes`, the next `bay start` ran 7 and removed the four.

With `--keep-volumes`, a change that needs data stops before anything is written:

```console
$ bay reset feat/warp-drive --keep-volumes --inherit bundle=copy --yes
  0.1s  cargo      keep modes         failed
bay: bundle goes from share to copy, which moves data. Run bay reset feat-warp-drive without --keep-volumes
```

Exit code: 1.

Without `--keep-volumes`, the same change passes: bay takes the stack down as `bay undock` does, keeping the checkout, then runs `bay dock` on it with the dock it had:

```console
$ bay reset feat/warp-drive --inherit bundle=copy --yes
  0.1s  cargo      resolve sources    skip: every share from main
  0.1s  cargo      run before undock  skip: no before command
  0.1s  containers remove             orbit-feat-warp-drive
  0.1s  compose    relay              Stopped
  0.1s  compose    relay              Removed
  0.1s  compose    bridge             Stopped
  0.1s  compose    bridge             Removed
  0.1s  compose    portal             Stopped
  0.1s  compose    portal             Removed
  0.1s  compose    probe              Stopped
  0.1s  compose    courier            Stopped
  0.1s  compose    probe              Removed
  0.1s  compose    courier            Removed
  0.1s  compose    sol                Stopped
  0.1s  compose    sol                Removed
  0.1s  compose    fleet              Stopped
  0.1s  compose    fleet              Removed
  0.1s  compose    launchpad          Stopped
  0.1s  compose    launchpad          Removed
  0.1s  compose    network default    Removed
  0.1s  docker     compose down       orbit-feat-warp-drive  50ms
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
  0.1s  cargo      drop volumes       drop 11 volumes of the dock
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
  0.1s  worktree   release            ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive: removed the state file and docker-compose.override.yml
  0.1s  worktree   create             feat/warp-drive, checked out already
  0.1s  worktree   create             ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
  0.1s  cargo      run before         skip: no before command
  0.1s  cargo      bring files        kept idp-users.yaml in the worktree
  0.1s  cargo      bring files        kept .tool-versions in the worktree
  0.1s  cargo      bring files        kept apps/sol/.tool-versions in the worktree
  0.1s  cargo      rewrite files      apps/bridge/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:26604
  0.1s  cargo      rewrite files      apps/portal/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:26604
  0.1s  cargo      rewrite files      apps/sol/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:26604
  0.1s  cargo      rewrite files      apps/portal/.env.local: bay block, 1 port moved
  0.1s  cargo      rewrite files        localhost:13000 -> localhost:21524
  0.1s  worktree   write override     docker-compose.override.yml
  0.1s  docker     network create     orbit-feat-warp-drive_bay  50ms
  0.1s  network    create             orbit-feat-warp-drive_bay
  0.1s  docker     network connect    orbit-feat-warp-drive_bay terra  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay proxima  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay barnard  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay sirius  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay gliese  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay trappist  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay proxima-outpost  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay barnard-outpost  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay sirius-outpost  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay gliese-outpost  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay trappist-outpost  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay customs  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay comms  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay hangar  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay cartographer  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay archive  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay survey-north  50ms
  0.1s  docker     network connect    orbit-feat-warp-drive_bay survey-south  50ms
  0.1s  cargo      connect services   connect dock orbit-feat-warp-drive_bay to main
  0.1s  cargo      copy volumes       2 copied from main, 11 fresh that compose up creates
  0.1s  docker     stop               4 containers  50ms
  0.1s  cargo      copy volumes       stop 4 containers of main during the copy
  0.1s  docker     volume create      orbit-feat-warp-drive_sol_bundle  50ms
  0.1s  docker     volume copy        orbit_sol_bundle to orbit-feat-warp-drive_sol_bundle  50ms
  0.1s  cargo      copy volumes       sol_bundle from main
  0.1s  docker     volume create      orbit-feat-warp-drive_relay_bundle  50ms
  0.1s  docker     volume copy        orbit_relay_bundle to orbit-feat-warp-drive_relay_bundle  50ms
  0.1s  cargo      copy volumes       relay_bundle from main
  0.1s  docker     start              4 containers  50ms
  0.1s  cargo      copy volumes       start 4 containers of main again
  0.1s  cargo      copy volumes       archive_data, fresh
  0.1s  cargo      copy volumes       barnard_data, fresh
  0.1s  cargo      copy volumes       gliese_data, fresh
  0.1s  cargo      copy volumes       hangar_data, fresh
  0.1s  cargo      copy volumes       launchpad_data, fresh
  0.1s  cargo      copy volumes       proxima_data, fresh
  0.1s  cargo      copy volumes       sirius_data, fresh
  0.1s  cargo      copy volumes       survey_north_data, fresh
  0.1s  cargo      copy volumes       survey_south_data, fresh
  0.1s  cargo      copy volumes       terra_data, fresh
  0.1s  cargo      copy volumes       trappist_data, fresh
  0.1s  cargo      run after          skip: no after command

feat/warp-drive, dock 1, feat-warp-drive.orbit.localhost

  bridge     :8081   http://feat-warp-drive.orbit.localhost:26605
  launchpad  :6379   http://feat-warp-drive.orbit.localhost:24903
  portal     :8080   http://feat-warp-drive.orbit.localhost:26604
  relay      :4000   http://feat-warp-drive.orbit.localhost:22524
  sol        :3000   http://feat-warp-drive.orbit.localhost:21524

Variables: bay env feat/warp-drive
```

Exit code: 0.

## Entry

The Cobra command `reset` in `internal/cli` runs `runReset` of `internal/cli/maintenance.go`. It builds the `bay.Stack` with the `stack` method of `internal/cli/target.go`, then the `cli.Answers` as the `create` of `bay dock` does. Without `--keep-volumes` it calls `Run` on `workflow.BaysReset`, with no kept modes, so every `ask` item gets `--inherit` or `--inherits`, the question or its `mode`. With `--keep-volumes` it calls `Run` on `workflow.BaysResetKeepVolumes`, and `cli.NewAnswers` gets the modes of the state file, from `bay.Stack.Modes`, as the kept modes, so an item of the worktree keeps its mode unless `--inherit` or `--inherits` names it. `--yes` answers each question with its default, and the question of `step.CargoConfirmDrop` with yes. `--force` sets `Force`, which `step.WorktreeCheckConsumers`, `step.CargoRunBeforeUndock` and `step.ContainersRemove` read as `bay undock` does. `--dry-run` writes nothing. Once the workflow returns, the `report` method of `internal/cli/lifecycle.go` prints the URLs and `Variables: bay env <branch>`, except with `--dry-run`.

## Which mode moves --keep-volumes accepts

`step.CargoKeepModes` asks `cargo.Item.KeepBlocker` about each item whose mode changes. A move to a mode with `before` or `after` commands is refused; otherwise it accepts an item the state file lacks, to any mode but `copy`, and the moves that copy nothing: a dotenv file of `files`, a volume to `share` or `skip`, and any service. A refused move exits 1 and writes nothing: run `bay reset` without `--keep-volumes` for it.

```mermaid
flowchart LR
  move(["an item changes mode"]) --> cmds{"the new mode has before or after commands?"}
  cmds -->|"yes"| refuse1(["refused: runs before or after commands"])
  cmds -->|"no"| svc{"a service?"}
  svc -->|"yes"| ok(["accepted"])
  svc -->|"no"| fresh{"a new item, to a mode other than copy?"}
  fresh -->|"yes"| ok
  fresh -->|"no"| file{"a dotenv file?"}
  file -->|"yes"| ok
  file -->|"no"| vol{"a volume, to share or skip?"}
  vol -->|"yes"| ok
  vol -->|"no"| refuse2(["refused: moves data"])
```


## Steps in order

Without `--keep-volumes`, `workflow.BaysReset`:

| #  | Step                                                                 | Dry run                   | Does                                                                                                                                                                                                                                                                                                   | Writes                |
| -- | -------------------------------------------------------------------- | ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------- |
| 1  | `step.WorktreeCheckReset`                                            | `Run`                     | Exits 1 on main. Keeps the checkout in `Reset`, so the next steps adopt it by its path                                                                                                                                                                                                                 | the state             |
| 2  | `step.WorktreeCheckConsumers`                                        | `Run`                     | Refuses a dock that other docks share an item from, as `bay undock`, before a question. With `--force`, warns and goes on                                                                                                                                                                              | nothing               |
| 3  | `step.WorktreeFindTarget`                                            | `Run`                     | Adopts the checkout of `Reset`                                                                                                                                                                                                                                                                         | the state             |
| 4  | `step.CargoResolveModes`                                             | `Run`                     | Every mode, from `--inherit` and `--inherits`, the question (cursor on the recorded mode and source) or the config                                                                                                                                                                                     | the state             |
| 5  | `step.CargoResolveSources`                                           | `Run`                     | As `bay dock`, and refuses a chain that comes back to the worktree. An item that stays in `share` with no `share@` keeps the source of the state file                                                                                                                                                  | the state             |
| 6  | `step.WorktreePickRef`                                               | `Run`                     | The commit the checkout has, with a detached HEAD too                                                                                                                                                                                                                                                  | the state             |
| 7  | `step.WorktreeCheckRef`                                              | `Run`                     | That commit does not commit the override                                                                                                                                                                                                                                                               | nothing               |
| 8  | `step.CargoCheckSharedVolumes`                                       | `Run`                     | Main has each volume in mode `share`, as `bay dock`                                                                                                                                                                                                                                                    | nothing               |
| 9  | `step.CargoCheckSharedServices`                                      | `Run`                     | Each service in mode `share` runs in main or in the dock it comes from, or starts there. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists. After it starts one, it puts that service back on the network of each other dock that shares it. | nothing               |
| 10 | `step.CargoConfirmDrop`                                              | `Run`, which asks nothing | Reads the files `step.CargoDropFiles` would remove, then asks before it removes the containers and the volumes it names                                                                                                                                                                                | the state             |
| 11 | `step.CargoRunBeforeUndock`                                          | `DryRun`                  | The `before.undock` commands of each cargo, with the modes the worktree had, as `bay undock`. None with `--skip-hooks`                                                                                                                                                                                 | what the commands do  |
| 12 | `workflow.ContainersRemove`                                          | `DryRun`                  | `docker compose down --remove-orphans`, as `bay undock`                                                                                                                                                                                                                                                | containers            |
| 13 | `workflow.CargoDrop`                                                 | `DryRun`                  | The volumes named in the question                                                                                                                                                                                                                                                                      | volumes               |
| 14 | `workflow.NetworkDown`                                               | `DryRun`                  | The network of the worktree, as `bay undock`                                                                                                                                                                                                                                                           | network               |
| 15 | `step.CargoRunAfterUndock`                                           | `DryRun`                  | The `after.undock` commands of each cargo, with the modes the worktree had. None with `--skip-hooks`                                                                                                                                                                                                   | what the commands do  |
| 16 | `step.CargoDropFiles`                                                | `DryRun`                  | The files of `files` whose item moves between `share` and `copy`, when the new mode finds the source                                                                                                                                                                                                   | files of the worktree |
| 17 | `step.WorktreeRelease`                                               | `DryRun`                  | The state file and the override. The checkout and the branch stay                                                                                                                                                                                                                                      | state file, override  |
| 18 | `step.StackPickDock`                                                 | `Run`                     | Keeps the dock and the offset while their ports are free, or picks others                                                                                                                                                                                                                              | the state             |
| 19 | `step.StackBuild`                                                    | `Run`                     | The stack, with the project the worktree was made with                                                                                                                                                                                                                                                 | the state             |
| 20 | `workflow.WorktreeBuild`, `workflow.NetworkUp`, `workflow.CargoCopy` | as `bay dock`             | The rest of `bay dock`, with the new modes. The state file keeps the `base` it had. With `--skip-hooks`, `step.CargoRunBefore` and `step.CargoRunAfter` run none                                                                                                                                       | as `bay dock`         |

With `--keep-volumes`, `workflow.BaysResetKeepVolumes`:

| #  | Step                            | Dry run                        | Does                                                                                                                                                                                                                                                                                                   | Writes                        |
| -- | ------------------------------- | ------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------- |
| 1  | `step.CargoKeepModes`           | `Run`                          | The modes for the current config, into `Modes` and `Stack`. Exits 1 on main, and on a move that needs data or `before` or `after` commands. One line per change                                                                                                                                        | the state                     |
| 2  | `step.WorktreeCheckConsumers`   | `Run`                          | As `bay reset` without `--keep-volumes`, for an item that leaves `fresh` only: the containers stay                                                                                                                                                                                                     | nothing                       |
| 3  | `step.CargoResolveSources`      | `Run`                          | As `bay reset` without `--keep-volumes`, into `Sources` and `Stack`                                                                                                                                                                                                                                    | the state                     |
| 4  | `step.CargoCheckSharedVolumes`  | `Run`                          | Main has each volume in mode `share`, as `bay dock`                                                                                                                                                                                                                                                    | nothing                       |
| 5  | `step.CargoCheckSharedServices` | `Run`                          | Each service in mode `share` runs in main or in the dock it comes from, or starts there. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists. After it starts one, it puts that service back on the network of each other dock that shares it. | nothing                       |
| 6  | `step.CargoBringFiles`          | `DryRun`                       | Brings a new item of `files`. A file the worktree has stays                                                                                                                                                                                                                                            | files of the worktree         |
| 7  | `step.CargoRewriteFiles`        | `DryRun`                       | Each dotenv file again, with the ports (and with `host: true`, the hosts) of the services the worktree now runs                                                                                                                                                                                        | env files                     |
| 8  | `step.WorktreeWriteOverride`    | `DryRun`                       | The override for the new modes. Fails first on a port moved outside 1 to 65535                                                                                                                                                                                                                         | `docker-compose.override.yml` |
| 9  | `step.WorktreeCheckOverride`    | `DryRun`, which checks nothing | A plain `docker compose config` reads the override                                                                                                                                                                                                                                                     | nothing                       |
| 10 | `step.WorktreeWriteState`       | `DryRun`                       | The new modes into the state file. The branch, dock, offset and base stay                                                                                                                                                                                                                              | state file                    |
| 11 | `workflow.NetworkUp`            | `DryRun`                       | The network and the services of main in mode `share`, as `bay link`                                                                                                                                                                                                                                    | network                       |

## Types

| Type             | Used for                                                           |
| ---------------- | ------------------------------------------------------------------ |
| `cli.Answers`    | The modes, with `kept:` from the state file under `--keep-volumes` |
| `worktree.State` | Reads the branch, dock, offset and base, and writes the modes      |
