# bay reset

`bay reset [<branch> | <dock>] [--inherit <id>=<mode>]... [--inherits <id>=<mode>[,<id>=<mode>...]]... [--keep-volumes] [--skip-hooks] [--force] [--yes] [--dry-run]` makes the stack of a worktree again from the current config. Without `--keep-volumes` it removes the containers and the volumes, keeps the worktree and asks every mode again, as `bay undock` then `bay dock`. With `--keep-volumes` it rewrites the files, the override and the state file of the worktree and touches no data: run it after `.bay.yaml` gains or loses an item, or to turn a service on or off in one worktree. Behavior: `docs/spec/commands.md`, section `bay reset`.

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
  0.1s  cargo      resolve sources    from dock main
  0.1s  cargo      bring files        [kept] idp-users.yaml
  0.1s  cargo      bring files        [kept] .tool-versions
  0.1s  cargo      bring files        [kept] apps/sol/.tool-versions
  0.1s  cargo      rewrite files      bay block in 4 files
  0.1s  cargo      rewrite files      apps/bridge/.env        :18080 -> :26604, 5 vars
  0.1s  cargo      rewrite files      apps/portal/.env        :18080 -> :26604, 5 vars
  0.1s  cargo      rewrite files      apps/sol/.env           :18080 -> :26604, 5 vars
  0.1s  cargo      rewrite files      apps/portal/.env.local  :13000 -> :21524
  0.1s  dock       write override     docker-compose.override.yml
  0.1s  dock       write state        feat/warp-drive docked at slot 1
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
  0.1s  cargo      connect services   dock orbit-feat-warp-drive_bay to 18 services of main

dock: feat/warp-drive, host: feat-warp-drive.orbit.localhost

  bridge     :8081   http://feat-warp-drive.orbit.localhost:26605
  launchpad  :6379   http://feat-warp-drive.orbit.localhost:24903
  portal     :8080   http://feat-warp-drive.orbit.localhost:26604
  relay      :4000   http://feat-warp-drive.orbit.localhost:22524
  sol        :3000   http://feat-warp-drive.orbit.localhost:21524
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

Without `--keep-volumes`, the same change passes: bay takes the stack down as `bay undock` does, keeping the worktree, then runs `bay dock` on it with the dock it had:

```console
$ bay reset feat/warp-drive --inherit bundle=copy --yes
  0.1s  cargo      resolve modes      12 items
  0.1s  cargo      resolve modes      [copy] idp-users, dotenv, portal-local, bundle
  0.1s  cargo      resolve modes      [share] tool-versions, db, infra, archive, survey
  0.1s  cargo      resolve modes      [skip] db_data, archive_data, dashboards
  0.1s  cargo      resolve sources    from dock main
  0.1s  cargo      run before undock  skip: no before command
  0.1s  compose    relay              Stopped
  0.1s  compose    relay              Removed
  0.1s  compose    portal             Stopped
  0.1s  compose    portal             Removed
  0.1s  compose    courier            Stopped
  0.1s  compose    bridge             Stopped
  0.1s  compose    courier            Removed
  0.1s  compose    bridge             Removed
  0.1s  compose    probe              Stopped
  0.1s  compose    probe              Removed
  0.1s  compose    sol                Stopped
  0.1s  compose    sol                Removed
  0.1s  compose    fleet              Stopped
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
  0.1s  worktree   create             worktree orbit-feat-warp-drive
  0.1s  worktree   create             checked out already in ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
  0.1s  dock       write state        feat/warp-drive docked at slot 1
  0.1s  cargo      run before         skip: no before command
  0.1s  cargo      bring files        [kept] idp-users.yaml
  0.1s  cargo      bring files        [kept] .tool-versions
  0.1s  cargo      bring files        [kept] apps/sol/.tool-versions
  0.1s  cargo      rewrite files      bay block in 4 files
  0.1s  cargo      rewrite files      apps/bridge/.env        :18080 -> :26604, 5 vars
  0.1s  cargo      rewrite files      apps/portal/.env        :18080 -> :26604, 5 vars
  0.1s  cargo      rewrite files      apps/sol/.env           :18080 -> :26604, 5 vars
  0.1s  cargo      rewrite files      apps/portal/.env.local  :13000 -> :21524
  0.1s  dock       write override     docker-compose.override.yml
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
  0.1s  cargo      connect services   dock orbit-feat-warp-drive_bay to 18 services of main
  0.1s  cargo      copy volumes       2 copied from main, 11 fresh that compose up creates
  0.1s  docker     stop               4 containers  50ms
  0.1s  cargo      copy volumes       stop 4 containers of main during the copy
  0.1s  cargo      copy volumes       [stopped] orbit-fleet-1
  0.1s  cargo      copy volumes       [stopped] orbit-sol-1
  0.1s  cargo      copy volumes       [stopped] orbit-courier-1
  0.1s  cargo      copy volumes       [stopped] orbit-relay-1
  0.1s  docker     volume create      orbit-feat-warp-drive_sol_bundle  50ms
  0.1s  docker     volume copy        orbit_sol_bundle to orbit-feat-warp-drive_sol_bundle  50ms
  0.1s  cargo      copy volumes       [copied] sol_bundle
  0.1s  docker     volume create      orbit-feat-warp-drive_relay_bundle  50ms
  0.1s  docker     volume copy        orbit_relay_bundle to orbit-feat-warp-drive_relay_bundle  50ms
  0.1s  cargo      copy volumes       [copied] relay_bundle
  0.1s  docker     start              4 containers  50ms
  0.1s  cargo      copy volumes       start 4 containers of main again
  0.1s  cargo      copy volumes       [running] orbit-fleet-1
  0.1s  cargo      copy volumes       [running] orbit-sol-1
  0.1s  cargo      copy volumes       [running] orbit-courier-1
  0.1s  cargo      copy volumes       [running] orbit-relay-1
  0.1s  cargo      copy volumes       [fresh] archive_data
  0.1s  cargo      copy volumes       [fresh] barnard_data
  0.1s  cargo      copy volumes       [fresh] gliese_data
  0.1s  cargo      copy volumes       [fresh] hangar_data
  0.1s  cargo      copy volumes       [fresh] launchpad_data
  0.1s  cargo      copy volumes       [fresh] proxima_data
  0.1s  cargo      copy volumes       [fresh] sirius_data
  0.1s  cargo      copy volumes       [fresh] survey_north_data
  0.1s  cargo      copy volumes       [fresh] survey_south_data
  0.1s  cargo      copy volumes       [fresh] terra_data
  0.1s  cargo      copy volumes       [fresh] trappist_data
  0.1s  cargo      run after          skip: no after command

dock: feat/warp-drive, host: feat-warp-drive.orbit.localhost

  bridge     :8081   http://feat-warp-drive.orbit.localhost:26605
  launchpad  :6379   http://feat-warp-drive.orbit.localhost:24903
  portal     :8080   http://feat-warp-drive.orbit.localhost:26604
  relay      :4000   http://feat-warp-drive.orbit.localhost:22524
  sol        :3000   http://feat-warp-drive.orbit.localhost:21524
```

Exit code: 0.

## Entry

The Cobra command `reset` in `internal/cli` runs `runReset` of `internal/cli/maintenance.go`. It loads the `bay.Cargo` with the `cargo` method of `internal/cli/target.go`, then the `cli.Answers` as the `create` of `bay dock` does. Without `--keep-volumes` it calls `Run` on `workflow.DockReset`, with no kept modes, so every `ask` item gets `--inherit` or `--inherits`, the question or its `mode`. With `--keep-volumes` it calls `Run` on `workflow.DockResetKeepVolumes`, and `cli.NewAnswers` gets the modes of the state file, from `bay.Cargo.Modes`, as the kept modes, so an item of the worktree keeps its mode unless `--inherit` or `--inherits` names it. `--yes` answers each question with its default, and the question of `cargo.ConfirmDrop` with yes. `--force` sets `Force`, which `worktree.CheckConsumers`, `cargo.RunBeforeUndock` and `container.Remove` read as `bay undock` does. `--skip-hooks` sets `Items.SkipHooks`, so no `before` or `after` command runs. `--dry-run` writes nothing. Once the workflow returns, the `report` method of `internal/cli/lifecycle.go` prints the URLs, except with `--dry-run`.

## Which mode moves --keep-volumes accepts

`cargo.KeepModes` asks `cargo.Item.KeepBlocker` about each item whose mode changes. A move to a mode with `before` or `after` commands is refused; otherwise it accepts an item the state file lacks, to any mode but `copy`, and the moves that copy nothing: a dotenv file of `files`, a volume to `share` or `skip`, and any service. A refused move exits 1 and writes nothing: run `bay reset` without `--keep-volumes` for it.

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

Without `--keep-volumes`, `workflow.DockReset`:

| #   | Step                                                                 | Dry run                    | Does                                                                                                                                                                                                                                                                                                                                                                           | Writes                   |
| --- | -------------------------------------------------------------------- | -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------ |
| 1   | `worktree.CheckReset`                                                | `Run`                      | Exits 1 on main. Keeps the worktree in `Reset`, so the next steps adopt it by its path                                                                                                                                                                                                                                                                                         | the state                |
| 2   | `worktree.CheckConsumers`                                            | `Run`                      | Refuses a dock that other docks share an item from, as `bay undock`, before a question. With `--force`, warns and goes on                                                                                                                                                                                                                                                      | nothing                  |
| 3   | `worktree.FindTarget`                                                | `Run`                      | Adopts the worktree of `Reset`                                                                                                                                                                                                                                                                                                                                                 | the state                |
| 4   | `cargo.ResolveModes`                                                 | `Run`                      | Every mode, from `--inherit` and `--inherits`, the question (cursor on the recorded mode and source) or the config                                                                                                                                                                                                                                                             | the state                |
| 5   | `cargo.ResolveSources`                                               | `Run`                      | As `bay dock`, and refuses a chain that comes back to the worktree. An item that stays in `share` with no `share@` keeps the source of the state file                                                                                                                                                                                                                          | the state                |
| 6   | `worktree.PickRef`                                                   | `Run`                      | The commit the worktree has, with a detached HEAD too                                                                                                                                                                                                                                                                                                                          | the state                |
| 7   | `worktree.CheckRef`                                                  | `Run`                      | That commit does not commit the override                                                                                                                                                                                                                                                                                                                                       | nothing                  |
| 8   | `cargo.CheckSharedVolumes`                                           | `Run`                      | Main has each volume in mode `share`, as `bay dock`                                                                                                                                                                                                                                                                                                                            | nothing                  |
| 9   | `cargo.CheckStoppedServices`                                         | `Run`                      | Each service in mode `share` runs in main or in the dock it comes from. Keeps those that do not run, and that this command has not started yet, for `cargo.StartServices`.                                                                                                                                                                                                     | nothing                  |
| 10  | `cargo.StartServices`                                                | `Plan`                     | Starts the services `cargo.CheckStoppedServices` kept, in the dock that runs them, or under `--dry-run` prints `would start <services> in <main or the branch>`. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists. After it starts one, it puts that service back on the network of each other dock that shares it. | containers of the source |
| 11  | `cargo.ConfirmDrop`                                                  | `Plan`, which asks nothing | Reads the files `cargo.DropFiles` would remove, then asks before it removes the containers and the volumes it names. Under `--dry-run`, prints `dry run: nothing removed`                                                                                                                                                                                                      | the state                |
| 12  | `cargo.RunBeforeUndock`                                              | `Plan`                     | The `before.undock` commands of each cargo, with the modes the worktree had, as `bay undock`. None with `--skip-hooks`                                                                                                                                                                                                                                                         | what the commands do     |
| 13  | `workflow.ContainerRemove`                                           | `Plan`                     | `docker compose down --remove-orphans`, as `bay undock`                                                                                                                                                                                                                                                                                                                        | containers               |
| 14  | `workflow.CargoDrop`                                                 | `Plan`                     | The volumes named in the question                                                                                                                                                                                                                                                                                                                                              | volumes                  |
| 15  | `workflow.NetworkDown`                                               | `Plan`                     | The network of the worktree, as `bay undock`                                                                                                                                                                                                                                                                                                                                   | network                  |
| 16  | `cargo.RunAfterUndock`                                               | `Plan`                     | The `after.undock` commands of each cargo, with the modes the worktree had. None with `--skip-hooks`                                                                                                                                                                                                                                                                           | what the commands do     |
| 17  | `cargo.DropFiles`                                                    | `Plan`                     | The files of `files` whose item moves between `share` and `copy`, when the new mode finds the source                                                                                                                                                                                                                                                                           | files of the worktree    |
| 18  | `dock.Release`                                                       | `Plan`                     | The state file and the override, keeping the hashes of `brought` next to it for `--remove-worktree`. The worktree and the branch stay                                                                                                                                                                                                                                          | state file, override     |
| 19  | `dock.PickSlot`                                                      | `Run`                      | Keeps the dock and the offset while their ports are free, or picks others                                                                                                                                                                                                                                                                                                      | the state                |
| 20  | `dock.Build`                                                         | `Run`                      | The stack, with the project the worktree was made with                                                                                                                                                                                                                                                                                                                         | the state                |
| 21  | `workflow.WorktreeBuild`, `workflow.NetworkUp`, `workflow.CargoCopy` | as `bay dock`              | The rest of `bay dock`, with the new modes. The state file keeps the `base` it had. With `--skip-hooks`, `cargo.RunBefore` and `cargo.RunAfter` run none                                                                                                                                                                                                                       | as `bay dock`            |

With `--keep-volumes`, `workflow.DockResetKeepVolumes`:

| #   | Step                         | Dry run                      | Does                                                                                                                                                                                                                                                                                                                                                                           | Writes                            |
| --- | ---------------------------- | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------- |
| 1   | `cargo.KeepModes`            | `Run`                        | The modes for the current config, into `Modes` and `Dock`. Exits 1 on main, and on a move that needs data or `before` or `after` commands. One line per change                                                                                                                                                                                                                 | the state                         |
| 2   | `worktree.CheckConsumers`    | `Run`                        | As `bay reset` without `--keep-volumes`, for an item that leaves `fresh` only: the containers stay                                                                                                                                                                                                                                                                             | nothing                           |
| 3   | `cargo.ResolveSources`       | `Run`                        | As `bay reset` without `--keep-volumes`, into `Sources` and `Dock`                                                                                                                                                                                                                                                                                                             | the state                         |
| 4   | `cargo.CheckSharedVolumes`   | `Run`                        | Main has each volume in mode `share`, as `bay dock`                                                                                                                                                                                                                                                                                                                            | nothing                           |
| 5   | `cargo.CheckStoppedServices` | `Run`                        | Each service in mode `share` runs in main or in the dock it comes from. Keeps those that do not run, and that this command has not started yet, for `cargo.StartServices`.                                                                                                                                                                                                     | nothing                           |
| 6   | `cargo.StartServices`        | `Plan`                       | Starts the services `cargo.CheckStoppedServices` kept, in the dock that runs them, or under `--dry-run` prints `would start <services> in <main or the branch>`. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists. After it starts one, it puts that service back on the network of each other dock that shares it. | containers of the source          |
| 7   | `cargo.BringFiles`           | `Plan`                       | Brings a new item of `files`. A file the worktree has stays                                                                                                                                                                                                                                                                                                                    | files of the worktree, state file |
| 8   | `cargo.RewriteFiles`         | `Plan`                       | Each dotenv file again, with the ports (and with `host: true`, the hosts) of the services the worktree now runs                                                                                                                                                                                                                                                                | env files                         |
| 9   | `dock.WriteOverride`         | `Plan`                       | The override for the new modes. Fails first on a port moved outside 1 to 65535                                                                                                                                                                                                                                                                                                 | `docker-compose.override.yml`     |
| 10  | `dock.CheckOverride`         | `Plan`, which checks nothing | A plain `docker compose config` reads the override                                                                                                                                                                                                                                                                                                                             | nothing                           |
| 11  | `dock.WriteState`            | `Plan`                       | Rewrites only the modes and sources of the state file. The branch, dock, offset, base, owns and brought stay                                                                                                                                                                                                                                                                   | state file                        |
| 12  | `workflow.NetworkUp`         | `Plan`                       | The network and the services of main in mode `share`, as `bay link`                                                                                                                                                                                                                                                                                                            | network                           |

## Types

| Type            | Used for                                                           |
| --------------- | ------------------------------------------------------------------ |
| `cli.Answers`   | The modes, with `kept:` from the state file under `--keep-volumes` |
| `bay.StateFile` | Reads the branch, dock, offset and base, and writes the mode       |