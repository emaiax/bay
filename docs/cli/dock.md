# bay dock

`bay dock <branch>` creates the worktree of `<branch>` with its own Compose project, docks it to main, copies its cargo and leaves its containers down. Behavior: `docs/spec/commands.md`, section `bay dock`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

Main runs, `feat/warp-drive` exists on no remote, and `--yes` takes the mode of each item from the config:

```console
$ bay dock feat/warp-drive --yes
  0.1s  cargo      resolve modes      12 items
  0.1s  cargo      resolve modes      [copy] idp-users, dotenv, portal-local
  0.1s  cargo      resolve modes      [share] tool-versions, bundle, db, infra, archive, survey
  0.1s  cargo      resolve modes      [skip] db_data, archive_data, dashboards
  0.1s  cargo      resolve sources    from dock main
  0.1s  worktree   create             worktree orbit-feat-warp-drive from origin/develop
  0.1s  worktree   create             checked out in ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
  0.1s  dock       write state        feat/warp-drive docked at slot 1
  0.1s  cargo      run before         skip: no before command
  0.1s  cargo      bring files        from develop to dock feat-warp-drive
  0.1s  cargo      bring files        [kept] idp-users.yaml
  0.1s  cargo      bring files        [linked] .tool-versions
  0.1s  cargo      bring files        [linked] apps/sol/.tool-versions
  0.1s  cargo      rewrite files      bay block in 4 files
  0.1s  cargo      rewrite files      apps/bridge/.env        :14000 -> :22524, 5 vars
  0.1s  cargo      rewrite files      apps/portal/.env        :13000 -> :21524, 5 vars
  0.1s  cargo      rewrite files      apps/sol/.env           :18080 -> :26604, :18081 -> :26605, 5 vars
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
  0.1s  cargo      copy volumes       11 fresh that compose up creates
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

Exit code: 0. git brings `idp-users.yaml`, so `bay` keeps it. Both `.tool-versions` get a link to the file of main, and each `apps/*/.env` the ports of dock 1 in place of those of main, then the `vars` of `.bay.yaml`. The services in mode `share` or `skip` get no URL: they run in main or not at all, so the worktree runs only `launchpad`, `relay`, `portal`, `bridge`, `sol` and the workers. The containers stay down: `bay start feat/warp-drive` starts them.

The plan, with nothing created:

```console
$ bay dock feat/warp-drive --dry-run --yes
  0.1s  cargo      resolve modes      12 items
  0.1s  cargo      resolve modes      [copy] idp-users, dotenv, portal-local
  0.1s  cargo      resolve modes      [share] tool-versions, bundle, db, infra, archive, survey
  0.1s  cargo      resolve modes      [skip] db_data, archive_data, dashboards
[cargo resolve sources] skip: every share from main
dry run: nothing created
would add worktree ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive from origin/develop
would dock feat/warp-drive at slot 1, ports of main + 8524
[cargo run before] skip: no before command
would keep idp-users.yaml: already in the worktree
would share .tool-versions
would share apps/sol/.tool-versions
would write apps/bridge/.env: bay block, 1 port moved, 5 vars set
  localhost:14000 -> localhost:22524
  set LOG_LEVEL, ORBIT_WORKTREE, ORBIT_URL, METRICS_PORT, CALLBACK_URL
would write apps/portal/.env: bay block, 1 port moved, 5 vars set
  localhost:13000 -> localhost:21524
  set LOG_LEVEL, ORBIT_WORKTREE, ORBIT_URL, METRICS_PORT, CALLBACK_URL
would write apps/sol/.env: bay block, 2 ports moved, 5 vars set
  localhost:18080 -> localhost:26604
  localhost:18081 -> localhost:26605
  set LOG_LEVEL, ORBIT_WORKTREE, ORBIT_URL, METRICS_PORT, CALLBACK_URL
would write apps/portal/.env.local: bay block, 1 port moved
  localhost:13000 -> localhost:21524
would write docker-compose.override.yml:
name: "orbit-feat-warp-drive"
services:
  "archive":
    scale: 0
    deploy: {"replicas": 0}
  "barnard":
    scale: 0
    deploy: {"replicas": 0}
  "barnard-outpost":
    scale: 0
    deploy: {"replicas": 0}
  "blueprints-bridge":
    scale: 0
    deploy: {"replicas": 0}
  "blueprints-portal":
    scale: 0
    deploy: {"replicas": 0}
  "bridge":
    ports: !override
      - {"target":8081,"published":"26605","protocol":"tcp"}
    networks: ["default","bay"]
  "cartographer":
    scale: 0
    deploy: {"replicas": 0}
  "comms":
    scale: 0
    deploy: {"replicas": 0}
  "courier":
    networks: ["default","bay"]
  "courier-monitor":
    scale: 0
    deploy: {"replicas": 0}
  "customs":
    scale: 0
    deploy: {"replicas": 0}
  "fleet":
    networks: ["default","bay"]
  "fleet-monitor":
    scale: 0
    deploy: {"replicas": 0}
  "gliese":
    scale: 0
    deploy: {"replicas": 0}
  "gliese-outpost":
    scale: 0
    deploy: {"replicas": 0}
  "hangar":
    scale: 0
    deploy: {"replicas": 0}
  "launchpad":
    ports: !override
      - {"target":6379,"published":"24903","protocol":"tcp"}
    networks: ["default","bay"]
  "portal":
    ports: !override
      - {"target":8080,"published":"26604","protocol":"tcp"}
    networks: ["default","bay"]
  "probe":
    networks: ["default","bay"]
  "proxima":
    scale: 0
    deploy: {"replicas": 0}
  "proxima-outpost":
    scale: 0
    deploy: {"replicas": 0}
  "relay":
    ports: !override
      - {"target":4000,"published":"22524","protocol":"tcp"}
    networks: ["default","bay"]
  "sirius":
    scale: 0
    deploy: {"replicas": 0}
  "sirius-outpost":
    scale: 0
    deploy: {"replicas": 0}
  "sol":
    ports: !override
      - {"target":3000,"published":"21524","protocol":"tcp"}
    networks: ["default","bay"]
  "survey-north":
    scale: 0
    deploy: {"replicas": 0}
  "survey-south":
    scale: 0
    deploy: {"replicas": 0}
  "terra":
    scale: 0
    deploy: {"replicas": 0}
  "trappist":
    scale: 0
    deploy: {"replicas": 0}
  "trappist-outpost":
    scale: 0
    deploy: {"replicas": 0}
networks:
  bay: {"external":true,"name":"orbit-feat-warp-drive_bay"}
volumes:
  "sol_bundle": !override {"external":true,"name":"orbit_sol_bundle"}
  "relay_bundle": !override {"external":true,"name":"orbit_relay_bundle"}
would create network orbit-feat-warp-drive_bay
would connect terra, proxima, barnard, sirius, gliese, trappist, proxima-outpost, barnard-outpost, sirius-outpost, gliese-outpost, trappist-outpost, customs, comms, hangar, cartographer, archive, survey-north, survey-south of main to orbit-feat-warp-drive_bay
[cargo copy volumes] skip: no volume in mode copy
[cargo run after] skip: no after command
```

Exit code: 0. The override moves each published port by the offset of the worktree, 8524 here, scales the services of main in mode `share` or `skip` to 0, and points `sol_bundle` and `relay_bundle` at the volumes of main. `db_data` is in mode `skip` with no question: `db` shares the databases of main.

A worktree that git has already, outside `.worktrees/`, made with `git worktree add -b feat/star-map ~/code/orbit-star-map`:

```console
$ bay dock feat/star-map --yes
  0.1s  cargo      resolve modes      12 items
  0.1s  cargo      resolve modes      [copy] idp-users, dotenv, portal-local
  0.1s  cargo      resolve modes      [share] tool-versions, bundle, db, infra, archive, survey
  0.1s  cargo      resolve modes      [skip] db_data, archive_data, dashboards
  0.1s  cargo      resolve sources    from dock main
  0.1s  worktree   create             worktree orbit-star-map
  0.1s  worktree   create             checked out already in ~/code/orbit-star-map
  0.1s  dock       write state        feat/star-map docked at slot 3
  0.1s  cargo      run before         skip: no before command
  0.1s  cargo      bring files        from develop to dock feat-star-map
  0.1s  cargo      bring files        [kept] idp-users.yaml
  0.1s  cargo      bring files        [linked] .tool-versions
  0.1s  cargo      bring files        [linked] apps/sol/.tool-versions
  0.1s  cargo      rewrite files      bay block in 4 files
  0.1s  cargo      rewrite files      apps/bridge/.env        :14000 -> :26867, 5 vars
  0.1s  cargo      rewrite files      apps/portal/.env        :13000 -> :25867, 5 vars
  0.1s  cargo      rewrite files      apps/sol/.env           :18080 -> :30947, :18081 -> :30948, 5 vars
  0.1s  cargo      rewrite files      apps/portal/.env.local  :13000 -> :25867
  0.1s  dock       write override     docker-compose.override.yml
  0.1s  docker     network create     orbit-feat-star-map_bay  50ms
  0.1s  network    create             orbit-feat-star-map_bay
  0.1s  docker     network connect    orbit-feat-star-map_bay terra  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay proxima  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay barnard  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay sirius  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay gliese  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay trappist  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay proxima-outpost  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay barnard-outpost  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay sirius-outpost  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay gliese-outpost  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay trappist-outpost  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay customs  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay comms  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay hangar  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay cartographer  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay archive  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay survey-north  50ms
  0.1s  docker     network connect    orbit-feat-star-map_bay survey-south  50ms
  0.1s  cargo      connect services   dock orbit-feat-star-map_bay to 18 services of main
  0.1s  cargo      copy volumes       11 fresh that compose up creates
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

dock: feat/star-map, host: feat-star-map.orbit.localhost

  bridge     :8081   http://feat-star-map.orbit.localhost:30948
  launchpad  :6379   http://feat-star-map.orbit.localhost:29246
  portal     :8080   http://feat-star-map.orbit.localhost:30947
  relay      :4000   http://feat-star-map.orbit.localhost:26867
  sol        :3000   http://feat-star-map.orbit.localhost:25867
```

Exit code: 0. bay writes its files there and runs no `git worktree add`.

Each check fails before the fetch and the questions:

```console
$ bay dock . --yes
  0.1s  worktree   find target        failed
bay: . is not a valid branch name
```

```console
$ bay dock develop --yes
  0.1s  worktree   check branch       failed
bay: develop is checked out in ~/code/bay/scenario/orbit. Work there, or use another branch
```

```console
$ bay dock feat/warp-drive --yes
  0.1s  worktree   find target        failed
bay: feat/warp-drive is already docked at ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive. Run bay start feat/warp-drive
```

Exit code: 1 for each.

