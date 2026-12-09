# bay run

`bay run <branch>` runs `bay dock`, then starts the containers. Behavior: `docs/spec/commands.md`, section `bay run`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

With `db` in mode `fresh`, so the worktree runs its own six databases, and `db_data` in mode `copy`, so bay copies the databases of main into them. `--inherits` sets both in one flag, as two `--inherit` would:

```console
$ bay run feat/colony-ship --inherits db=fresh,db_data=copy --yes
  0.1s  cargo      resolve sources    skip: every share from main
  0.1s  worktree   create             origin/develop -> orbit-feat-colony-ship
  0.1s  worktree   create             ~/code/bay/scenario/orbit/.worktrees/orbit-feat-colony-ship
  0.1s  cargo      run before         skip: no before command
  0.1s  cargo      bring files        kept idp-users.yaml in the worktree
  0.1s  cargo      bring files        linked .tool-versions from develop
  0.1s  cargo      bring files        linked apps/sol/.tool-versions from develop
  0.1s  cargo      rewrite files      apps/bridge/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:14000 -> localhost:18406
  0.1s  cargo      rewrite files      apps/portal/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:13000 -> localhost:17406
  0.1s  cargo      rewrite files      apps/sol/.env: bay block, 3 ports moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:22486
  0.1s  cargo      rewrite files        localhost:18081 -> localhost:22487
  0.1s  cargo      rewrite files        localhost:15432 -> localhost:19838
  0.1s  cargo      rewrite files      apps/portal/.env.local: bay block, 1 port moved
  0.1s  cargo      rewrite files        localhost:13000 -> localhost:17406
  0.1s  worktree   write override     docker-compose.override.yml
  0.1s  docker     network create     orbit-feat-colony-ship_bay  50ms
  0.1s  network    create             orbit-feat-colony-ship_bay
  0.1s  docker     network connect    orbit-feat-colony-ship_bay customs  50ms
  0.1s  docker     network connect    orbit-feat-colony-ship_bay comms  50ms
  0.1s  docker     network connect    orbit-feat-colony-ship_bay hangar  50ms
  0.1s  docker     network connect    orbit-feat-colony-ship_bay cartographer  50ms
  0.1s  docker     network connect    orbit-feat-colony-ship_bay archive  50ms
  0.1s  docker     network connect    orbit-feat-colony-ship_bay survey-north  50ms
  0.1s  docker     network connect    orbit-feat-colony-ship_bay survey-south  50ms
  0.1s  cargo      connect services   connect dock orbit-feat-colony-ship_bay to main
  0.1s  cargo      copy volumes       6 copied from main, 5 fresh that compose up creates
  0.1s  docker     stop               6 containers  50ms
  0.1s  cargo      copy volumes       stop 6 containers of main during the copy
  0.1s  docker     volume create      orbit-feat-colony-ship_terra_data  50ms
  0.1s  docker     volume copy        orbit_terra_data to orbit-feat-colony-ship_terra_data  50ms
  0.1s  cargo      copy volumes       terra_data from main
  0.1s  docker     volume create      orbit-feat-colony-ship_proxima_data  50ms
  0.1s  docker     volume copy        orbit_proxima_data to orbit-feat-colony-ship_proxima_data  50ms
  0.1s  cargo      copy volumes       proxima_data from main
  0.1s  docker     volume create      orbit-feat-colony-ship_barnard_data  50ms
  0.1s  docker     volume copy        orbit_barnard_data to orbit-feat-colony-ship_barnard_data  50ms
  0.1s  cargo      copy volumes       barnard_data from main
  0.1s  docker     volume create      orbit-feat-colony-ship_sirius_data  50ms
  0.1s  docker     volume copy        orbit_sirius_data to orbit-feat-colony-ship_sirius_data  50ms
  0.1s  cargo      copy volumes       sirius_data from main
  0.1s  docker     volume create      orbit-feat-colony-ship_gliese_data  50ms
  0.1s  docker     volume copy        orbit_gliese_data to orbit-feat-colony-ship_gliese_data  50ms
  0.1s  cargo      copy volumes       gliese_data from main
  0.1s  docker     volume create      orbit-feat-colony-ship_trappist_data  50ms
  0.1s  docker     volume copy        orbit_trappist_data to orbit-feat-colony-ship_trappist_data  50ms
  0.1s  cargo      copy volumes       trappist_data from main
  0.1s  docker     start              6 containers  50ms
  0.1s  cargo      copy volumes       start 6 containers of main again
  0.1s  cargo      copy volumes       archive_data, fresh
  0.1s  cargo      copy volumes       hangar_data, fresh
  0.1s  cargo      copy volumes       launchpad_data, fresh
  0.1s  cargo      copy volumes       survey_north_data, fresh
  0.1s  cargo      copy volumes       survey_south_data, fresh
  0.1s  cargo      run after          db_data.after:copy
  0.1s  cargo      run after          $ sh db/uplink.sh
  0.1s  cargo      run after           Network orbit-feat-colony-ship_default Creating
  0.1s  cargo      run after           Network orbit-feat-colony-ship_default Created
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Creating
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Created
  0.1s  cargo      run after           Container orbit-feat-colony-ship-sirius-1 Creating
  0.1s  cargo      run after           Container orbit-feat-colony-ship-proxima-1 Creating
  0.1s  cargo      run after           Container orbit-feat-colony-ship-barnard-1 Creating
  0.1s  cargo      run after           Container orbit-feat-colony-ship-sirius-1 Created
  0.1s  cargo      run after           Container orbit-feat-colony-ship-barnard-1 Created
  0.1s  cargo      run after           Container orbit-feat-colony-ship-proxima-1 Created
  0.1s  cargo      run after           Container orbit-feat-colony-ship-gliese-1 Creating
  0.1s  cargo      run after           Container orbit-feat-colony-ship-gliese-1 Created
  0.1s  cargo      run after           Container orbit-feat-colony-ship-trappist-1 Creating
  0.1s  cargo      run after           Container orbit-feat-colony-ship-trappist-1 Created
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Starting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Started
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Healthy
  0.1s  cargo      run after           Container orbit-feat-colony-ship-sirius-1 Starting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-barnard-1 Starting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-proxima-1 Starting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-sirius-1 Started
  0.1s  cargo      run after           Container orbit-feat-colony-ship-barnard-1 Started
  0.1s  cargo      run after           Container orbit-feat-colony-ship-proxima-1 Started
  0.1s  cargo      run after           Container orbit-feat-colony-ship-proxima-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-proxima-1 Healthy
  0.1s  cargo      run after           Container orbit-feat-colony-ship-gliese-1 Starting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-gliese-1 Started
  0.1s  cargo      run after           Container orbit-feat-colony-ship-gliese-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-gliese-1 Healthy
  0.1s  cargo      run after           Container orbit-feat-colony-ship-trappist-1 Starting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-trappist-1 Started
  0.1s  cargo      run after           Container orbit-feat-colony-ship-gliese-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-trappist-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-sirius-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-proxima-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-barnard-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Healthy
  0.1s  cargo      run after           Container orbit-feat-colony-ship-barnard-1 Healthy
  0.1s  cargo      run after           Container orbit-feat-colony-ship-sirius-1 Healthy
  0.1s  cargo      run after           Container orbit-feat-colony-ship-gliese-1 Healthy
  0.1s  cargo      run after           Container orbit-feat-colony-ship-proxima-1 Healthy
  0.1s  cargo      run after           Container orbit-feat-colony-ship-trappist-1 Healthy
  0.1s  cargo      run after          ALTER SUBSCRIPTION
  0.1s  cargo      run after          ALTER SUBSCRIPTION
  0.1s  cargo      run after          ALTER SUBSCRIPTION
  0.1s  cargo      run after          ALTER SUBSCRIPTION
  0.1s  cargo      run after          ALTER SUBSCRIPTION
  0.1s  cargo      run after          db.after:fresh
  0.1s  cargo      run after          $ docker compose up -d --wait terra
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Running
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Waiting
  0.1s  cargo      run after           Container orbit-feat-colony-ship-terra-1 Healthy
  0.1s  cargo      run after          $ just migrate
  0.1s  cargo      run after          applied 001_add_outposts
  0.1s  cargo      run after          applied 002_add_missions
  0.1s  cargo      run after          applied 003_add_frontier_worlds
  0.1s  containers start              docker compose up -d --wait, this can take minutes
  0.1s  compose    gliese             Running
  0.1s  compose    trappist           Running
  0.1s  compose    terra              Running
  0.1s  compose    sirius             Running
  0.1s  compose    proxima            Running
  0.1s  compose    barnard            Running
  0.1s  compose    volume survey_south_data Created
  0.1s  compose    volume survey_north_data Created
  0.1s  compose    volume launchpad_data Created
  0.1s  compose    volume archive_data Created
  0.1s  compose    volume hangar_data Created
  0.1s  compose    barnard-outpost    Created
  0.1s  compose    trappist-outpost   Created
  0.1s  compose    sirius-outpost     Created
  0.1s  compose    proxima-outpost    Created
  0.1s  compose    gliese-outpost     Created
  0.1s  compose    probe              Created
  0.1s  compose    launchpad          Created
  0.1s  compose    fleet              Created
  0.1s  compose    courier            Created
  0.1s  compose    sol                Created
  0.1s  compose    relay              Created
  0.1s  compose    bridge             Created
  0.1s  compose    portal             Created
  0.1s  compose    terra              Healthy
  0.1s  compose    proxima            Healthy
  0.1s  compose    gliese             Healthy
  0.1s  compose    launchpad          Started
  0.1s  compose    probe              Started
  0.1s  compose    sirius-outpost     Started
  0.1s  compose    proxima-outpost    Started
  0.1s  compose    barnard-outpost    Started
  0.1s  compose    gliese-outpost     Started
  0.1s  compose    trappist-outpost   Started
  0.1s  compose    courier            Started
  0.1s  compose    fleet              Started
  0.1s  compose    sol                Started
  0.1s  compose    relay              Started
  0.1s  compose    portal             Started
  0.1s  compose    bridge             Started
  0.1s  compose    bridge             Healthy
  0.1s  compose    launchpad          Healthy
  0.1s  compose    sirius             Healthy
  0.1s  compose    relay              Healthy
  0.1s  compose    gliese-outpost     Healthy
  0.1s  compose    trappist           Healthy
  0.1s  compose    barnard            Healthy
  0.1s  compose    fleet              Healthy
  0.1s  compose    trappist-outpost   Healthy
  0.1s  compose    barnard-outpost    Healthy
  0.1s  compose    sirius-outpost     Healthy
  0.1s  compose    gliese             Healthy
  0.1s  compose    proxima-outpost    Healthy
  0.1s  compose    portal             Healthy
  0.1s  compose    terra              Healthy
  0.1s  compose    courier            Healthy
  0.1s  compose    sol                Healthy
  0.1s  compose                       container orbit-feat-colony-ship-probe-1 exited (0)
  0.1s  compose    sol                Running
  0.1s  compose    barnard-outpost    Running
  0.1s  compose    gliese             Running
  0.1s  compose    sirius             Running
  0.1s  compose    trappist-outpost   Running
  0.1s  compose    gliese-outpost     Running
  0.1s  compose    launchpad          Running
  0.1s  compose    fleet              Running
  0.1s  compose    portal             Running
  0.1s  compose    sirius-outpost     Running
  0.1s  compose    terra              Running
  0.1s  compose    proxima-outpost    Running
  0.1s  compose    proxima            Running
  0.1s  compose    bridge             Running
  0.1s  compose    trappist           Running
  0.1s  compose    courier            Running
  0.1s  compose    relay              Running
  0.1s  compose    barnard            Running
  0.1s  compose    terra              Healthy
  0.1s  compose    proxima            Healthy
  0.1s  compose    gliese             Healthy
  0.1s  compose    sirius-outpost     Healthy
  0.1s  compose    proxima-outpost    Healthy
  0.1s  compose    gliese-outpost     Healthy
  0.1s  compose    bridge             Healthy
  0.1s  compose    sol                Healthy
  0.1s  compose    terra              Healthy
  0.1s  compose    trappist           Healthy
  0.1s  compose    launchpad          Healthy
  0.1s  compose    sirius             Healthy
  0.1s  compose    courier            Healthy
  0.1s  compose    fleet              Healthy
  0.1s  compose    trappist-outpost   Healthy
  0.1s  compose    portal             Healthy
  0.1s  compose    barnard            Healthy
  0.1s  compose    proxima            Healthy
  0.1s  compose    gliese             Healthy
  0.1s  compose    relay              Healthy
  0.1s  compose    barnard-outpost    Healthy
  0.1s  docker     compose up         orbit-feat-colony-ship  50ms
  0.1s  containers start              18 of 19 containers up in 10s. Exited: probe (0)

feat/colony-ship, dock 2, feat-colony-ship.orbit.localhost

  barnard           :5432   http://feat-colony-ship.orbit.localhost:19840
  barnard-outpost   :3000   http://feat-colony-ship.orbit.localhost:17408
  bridge            :8081   http://feat-colony-ship.orbit.localhost:22487
  gliese            :5432   http://feat-colony-ship.orbit.localhost:19842
  gliese-outpost    :3000   http://feat-colony-ship.orbit.localhost:17410
  launchpad         :6379   http://feat-colony-ship.orbit.localhost:20785
  portal            :8080   http://feat-colony-ship.orbit.localhost:22486
  proxima           :5432   http://feat-colony-ship.orbit.localhost:19839
  proxima-outpost   :3000   http://feat-colony-ship.orbit.localhost:17407
  relay             :4000   http://feat-colony-ship.orbit.localhost:18406
  sirius            :5432   http://feat-colony-ship.orbit.localhost:19841
  sirius-outpost    :3000   http://feat-colony-ship.orbit.localhost:17409
  sol               :3000   http://feat-colony-ship.orbit.localhost:17406
  terra             :5432   http://feat-colony-ship.orbit.localhost:19838
  trappist          :5432   http://feat-colony-ship.orbit.localhost:19843
  trappist-outpost  :3000   http://feat-colony-ship.orbit.localhost:17411

Variables: bay env feat/colony-ship
```

Exit code: 0. The `...` stand for the lines of `docker compose`. `db/uplink.sh`, the `after` of `db_data` in mode `copy`, starts the copied databases and points each colony at the upstream of this project: one `ALTER SUBSCRIPTION` per colony. The `after` of `db` in mode `fresh` then starts `terra` and runs `just migrate`. The URLs and the hint come after the start: the `report` of `internal/cli/lifecycle.go` prints them once the workflow returns. The databases have URLs here, since the worktree runs them.

With `--dry-run`, the plan of `bay dock` comes first, as in `dock.md`. The last lines:

```console
$ bay run feat/x --dry-run --yes
would create network orbit-feat-x_bay
would connect terra, proxima, barnard, sirius, gliese, trappist, proxima-outpost, barnard-outpost, sirius-outpost, gliese-outpost, trappist-outpost, customs, comms, hangar, cartographer, archive, survey-north, survey-south of main to orbit-feat-x_bay
[cargo copy volumes] skip: no volume in mode copy
[cargo run after] skip: no after command
would run docker compose -p orbit-feat-x up -d --wait
```

Exit code: 0. The last line is the only one `bay dock --dry-run` does not print.

## What runs where

With the modes of the config, `bay run feat/warp-drive` ends with this. The worktree starts what main does not lend it, and reaches the services of main in mode `share` through its network, by their service names.

```mermaid
flowchart LR
  subgraph main ["main, project orbit, main dock"]
    db[("db: terra, its five colonies and their outposts")]
    infra["infra: customs, comms, hangar, cartographer"]
    archive["archive"]
    survey["survey: survey-north, survey-south"]
  end
  net{{"network orbit-feat-warp-drive_bay"}}
  subgraph wt ["feat/warp-drive, project orbit-feat-warp-drive, dock 1"]
    apps["sol, relay, fleet, courier, launchpad, portal, bridge, probe<br/>ports of main moved by the offset"]
    off["blueprints-portal, blueprints-bridge, fleet-monitor, courier-monitor<br/>scale 0, mode skip"]
  end
  db --- net
  infra --- net
  archive --- net
  survey --- net
  net --- apps
```

With `db=fresh`, as in the example above, `terra`, the five colonies and their outposts move into the worktree box and leave the network.

## Entry

The Cobra command `run` in `internal/cli` runs `runRun`, which calls the `create` method of `internal/cli/lifecycle.go` with `workflow.BaysRun` and the branch. Options and state are those of `bay dock`, in `dock.md`, plus `--wait`, which `create` turns, with `containers.wait` of the config, into `bay.State.NoWait`.

## Workflows

`workflow.BaysRun` includes `workflow.BaysCleanupHint`, runs `workflow.BaysDock`, every workflow and step of `dock.md`, then `step.ContainersStart`. Then the `report` method of `internal/cli/lifecycle.go` prints the URLs, as for `bay dock`.

```mermaid
flowchart LR
  cli(["bay run feat/warp-drive"]) --> prep
  subgraph docked ["workflow.BaysDock"]
    prep["workflow.WorktreePrepare<br/>dock 1, offset, modes"] --> build["workflow.WorktreeBuild<br/>worktree, before commands, files, override"]
    build --> network["workflow.NetworkUp<br/>network, services of main in share"]
    network --> copy["workflow.CargoCopy<br/>volumes in copy, after commands"]
  end
  copy --> start["step.ContainersStart<br/>docker compose up -d --wait"]
  start --> report["report of internal/cli<br/>the URLs, after the workflow"]
  report --> done(["exit 0"])
  build -. "error once the worktree exists" .-> hint["workflow.BaysCleanupHint<br/>keeps the worktree, prints bay undock"]
```

## Steps in order

Steps 1 to 20 are those of `bay dock`, in `dock.md`. Then:

| #  | Step                   | Dry run  | Does                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | Writes     |
| -- | ---------------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- |
| 21 | `step.ContainersStart` | `DryRun` | `docker compose -p <BAY_PROJECT> up -d --wait`, through `engine.Engine.ComposeUp`. With `--no-wait` or `containers.wait: false`: `up -d`, through `engine.Engine.ComposeUpNoWait`. First takes its containers off each `_bay` network that no longer exists. After the up, puts its running containers back on the network of each other dock that shares them, with `reconnect dock <network> to <source>` and a `docker network connect <network> <service>` line per service. | containers |

`workflow.BaysDock` already docked the stack, so `workflow.NetworkUp` does not run again.

## Errors and --dry-run

- `workflow.BaysCleanupHint` wraps both `workflow.BaysRun` and `workflow.BaysDock`. Once `step.WorktreeCreate` made the worktree, any error keeps it, names the steps that finished, and adds the cleanup hint once: `bay undock feat/warp-drive --worktree --force`, or `bay undock feat/warp-drive` for an adopted worktree. Where `bay run` stops decides what is left:

  ```mermaid
  stateDiagram-v2
    direction LR
    state "workflow.WorktreePrepare done, nothing on disk yet" as planned
    state "workflow.WorktreeBuild done: worktree, before commands, files, override" as built
    state "workflow.NetworkUp done: network, services of main on it" as docked
    state "workflow.CargoCopy done: volumes, after commands" as copied
    state "step.ContainersStart done: containers up" as running
    state "nothing to clean up" as nothing
    state "worktree kept: bay undock feat/warp-drive --worktree --force" as kept
    [*] --> planned
    planned --> built
    built --> docked
    docked --> copied
    copied --> running
    running --> [*]
    planned --> nothing: error
    built --> kept: error
    docked --> kept: error
    copied --> kept: error
  ```

- With `--dry-run`, `step.ContainersStart` prints `would run docker compose -p <BAY_PROJECT> up -d --wait`, or `up -d` without `--wait` under `--no-wait` or `containers.wait: false`. Before it, a container that still names a `_bay` network that no longer exists gets `would disconnect <container> from <network>, which no longer exists`.

## Types

Those of `bay dock`, in `dock.md`, plus `engine.Engine.ComposeUp`, or `engine.Engine.ComposeUpNoWait` without `--wait`.
