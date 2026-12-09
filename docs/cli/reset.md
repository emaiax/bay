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
  0.1s  compose    courier            Stopped
  0.1s  compose    courier            Removed
  0.1s  compose    portal             Stopped
  0.1s  compose    portal             Removed
  0.1s  compose    bridge             Stopped
  0.1s  compose    relay              Stopped
  0.1s  compose    bridge             Removed
  0.1s  compose    probe              Stopped
  0.1s  compose    relay              Removed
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

