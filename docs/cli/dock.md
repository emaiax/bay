# bay dock

`bay dock <branch>` creates the worktree of `<branch>` with its own Compose project, docks it to main, copies its cargo and leaves its containers down. Behavior: `docs/spec/commands.md`, section `bay dock`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

Main runs, `feat/warp-drive` exists on no remote, and `--yes` takes the mode of each item from the config:

```console
$ bay dock feat/warp-drive --yes
  0.1s  cargo      resolve sources    skip: every share from main
  0.1s  worktree   create             origin/develop -> orbit-feat-warp-drive
  0.1s  worktree   create             ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
  0.1s  cargo      run before         skip: no before command
  0.1s  cargo      bring files        kept idp-users.yaml in the worktree
  0.1s  cargo      bring files        linked .tool-versions from develop
  0.1s  cargo      bring files        linked apps/sol/.tool-versions from develop
  0.1s  cargo      rewrite files      apps/bridge/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:14000 -> localhost:22524
  0.1s  cargo      rewrite files      apps/portal/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:13000 -> localhost:21524
  0.1s  cargo      rewrite files      apps/sol/.env: bay block, 2 ports moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:26604
  0.1s  cargo      rewrite files        localhost:18081 -> localhost:26605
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
  0.1s  cargo      copy volumes       11 fresh that compose up creates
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

Exit code: 0. git brings `idp-users.yaml`, so `bay` keeps it. Both `.tool-versions` get a link to the file of main, and each `apps/*/.env` the ports of dock 1 in place of those of main, then the `vars` of `.bay.yaml`. The services in mode `share` or `skip` get no URL: they run in main or not at all, so the worktree runs only `launchpad`, `relay`, `portal`, `bridge`, `sol` and the workers. The containers stay down: `bay start feat/warp-drive` starts them.

The plan, with nothing created:

```console
$ bay dock feat/warp-drive --dry-run --yes
[cargo resolve sources] skip: every share from main
dry run: nothing created
would add worktree ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive from origin/develop
dock 1, ports of main + 8524
modes idp-users=copy tool-versions=share dotenv=copy portal-local=copy db_data=skip archive_data=skip bundle=share db=share infra=share archive=share survey=share dashboards=skip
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
  0.1s  cargo      resolve sources    skip: every share from main
  0.1s  worktree   create             feat/star-map, checked out already
  0.1s  worktree   create             ~/code/orbit-star-map
  0.1s  cargo      run before         skip: no before command
  0.1s  cargo      bring files        kept idp-users.yaml in the worktree
  0.1s  cargo      bring files        linked .tool-versions from develop
  0.1s  cargo      bring files        linked apps/sol/.tool-versions from develop
  0.1s  cargo      rewrite files      apps/bridge/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:14000 -> localhost:26867
  0.1s  cargo      rewrite files      apps/portal/.env: bay block, 1 port moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:13000 -> localhost:25867
  0.1s  cargo      rewrite files      apps/sol/.env: bay block, 2 ports moved, 5 vars set
  0.1s  cargo      rewrite files        localhost:18080 -> localhost:30947
  0.1s  cargo      rewrite files        localhost:18081 -> localhost:30948
  0.1s  cargo      rewrite files      apps/portal/.env.local: bay block, 1 port moved
  0.1s  cargo      rewrite files        localhost:13000 -> localhost:25867
  0.1s  worktree   write override     docker-compose.override.yml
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
  0.1s  cargo      connect services   connect dock orbit-feat-star-map_bay to main
  0.1s  cargo      copy volumes       11 fresh that compose up creates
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

feat/star-map, dock 3, feat-star-map.orbit.localhost

  bridge     :8081   http://feat-star-map.orbit.localhost:30948
  launchpad  :6379   http://feat-star-map.orbit.localhost:29246
  portal     :8080   http://feat-star-map.orbit.localhost:30947
  relay      :4000   http://feat-star-map.orbit.localhost:26867
  sol        :3000   http://feat-star-map.orbit.localhost:25867

Variables: bay env feat/star-map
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
bay: ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive is a worktree of bay already. Run bay start feat/warp-drive
```

Exit code: 1 for each.

## What runs where

`bay dock feat/warp-drive` starts no container of the worktree. With the modes of the config, it leaves this:

```mermaid
flowchart LR
  subgraph main ["main, project orbit, main dock, running"]
    db[("db: terra, its five colonies and their outposts")]
    infra["infra: customs, comms, hangar, cartographer"]
    archive["archive"]
    survey["survey: survey-north, survey-south"]
  end
  net{{"network orbit-feat-warp-drive_bay"}}
  subgraph wt ["feat/warp-drive, project orbit-feat-warp-drive, dock 1"]
    tree["worktree .worktrees/orbit-feat-warp-drive<br/>files, env files, override, state file"]
    none["no container, until bay start"]
  end
  db --- net
  infra --- net
  archive --- net
  survey --- net
  net -.- none
```

## Where the worktree goes

`bay dock` asks git which checkout holds the branch, then picks the directory before the fetch and the questions, so a refusal creates nothing. `step.WorktreeFindTarget` and `step.WorktreeCheckBranch` decide:

1. No checkout holds the branch: the worktree goes to `.worktrees/<project>-<name>` of main, `.worktrees/orbit-feat-warp-drive` for `feat/warp-drive`. `<name>` is the branch in lowercase, with every character other than `a-z`, `0-9` and `-` turned into `-`. `step.WorktreeCreate` runs `git worktree add` there.
2. A git worktree outside main holds the branch, with no state file of bay: `bay dock` adopts it. It works in that directory and runs no `git worktree add`, as `~/code/orbit-star-map` in the example above. `bay undock` of an adopted worktree removes the stack and keeps the directory and the branch.
3. `step.WorktreeCreate` writes the state file, with the dock, the offset and the modes. That file is what makes a worktree one of bay: every other command reads it.

`bay dock` refuses a directory that has a stack already, or that it cannot tell the origin of:

| Situation                                                          | Message, exit 1                                                                          | Why it stops, and what to run                                                                                                                                                                                                   |
| ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The worktree of the branch has a state file of bay                 | `<path> is a worktree of bay already. Run bay start <branch>`                            | The stack exists. A second `bay dock` would pick another dock, rewrite the env files and the override, and copy the volumes over it. Run `bay start <branch>` to start it, or `bay reset <branch>` after a change to the config |
| Main has the branch checked out                                    | `<branch> is checked out in <main>. Work there, or use another branch`                   | git refuses one branch in two worktrees, so `git worktree add` would fail anyway. Switch main to another branch first, or pick another branch                                                                                   |
| An adopted worktree has its own Compose override                   | `<override> exists, and bay writes its own. Remove it, then run bay dock <branch> again` | Compose reads that file, so it would win over the override of bay, or bay would write through a symlink into a tracked file                                                                                                     |
| `.worktrees/<project>-<name>` exists, and git ties no branch to it | `<path> exists. Run bay undock <branch> --worktree, or pick another branch`              | It is left from a removal that did not finish. `bay dock` never writes over a directory it cannot account for                                                                                                                   |

```mermaid
flowchart TD
  start(["bay dock feat/warp-drive"]) --> holder{"which checkout holds the branch?"}
  holder -->|"none"| dir{".worktrees/orbit-feat-warp-drive exists?"}
  dir -->|"no"| add(["git worktree add there"])
  dir -->|"yes"| leftover(["refused: run bay undock"])
  holder -->|"main"| inmain(["refused: checked out in main"])
  holder -->|"another worktree"| state{"has a state file of bay?"}
  state -->|"yes"| started(["refused: run bay start"])
  state -->|"no"| override{"has its own override?"}
  override -->|"yes"| own(["refused: remove the override"])
  override -->|"no"| adopt(["adopted, no git worktree add"])
```

The example above shows the first two refusals, `bay dock develop` and the second `bay dock feat/warp-drive --yes`.

## Entry

The Cobra command `dock` in `internal/cli` runs `runDock`, which calls the `create` method of `internal/cli/lifecycle.go` with `workflow.BaysDock` and the branch. `create` builds a `cli.Answers` with `cli.NewAnswers`, sets `Branch`, `Answers` and `DryRun` on a `*bay.State` over the workspace, and calls `Run` on the workflow. Once the workflow returns, the `report` method of `internal/cli/lifecycle.go` prints the URLs as `bay print-urls` prints them, through `cli.URLs`, then `Variables: bay env <branch>`, except with `--dry-run`.

| Option                                                        | State                                                                                                | Read by                         |
| ------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ------------------------------- |
| `--inherit ID=MODE`, repeatable, and `--inherits ID=MODE,...` | the `inherit` and `inherits` arguments of `cli.NewAnswers`                                           | `step.CargoResolveModes`        |
| `--yes`                                                       | the `pick` of `cli.NewAnswers`: the mode of the config, or a `cli.Question` on a terminal without it | `step.CargoResolveModes`        |
| `--dry-run`                                                   | `DryRun`                                                                                             | `workflow.BaysDock`, every step |

## Workflows

`workflow.BaysDock` includes `workflow.BaysCleanupHint`. With `--dry-run`, it makes the export directory before `workflow.WorktreePrepare` and removes it at the end. `workflow.WorktreePrepare` runs only steps with no `DryRun` and creates nothing.

```mermaid
flowchart LR
  cli(["bay dock feat/warp-drive"]) --> prepare
  subgraph prepare ["workflow.WorktreePrepare, creates nothing"]
    direction TB
    find["step.WorktreeFindTarget"] --> branch["step.WorktreeCheckBranch"] --> fetch["step.WorktreeFetchOrigin"]
    fetch --> modes["step.CargoResolveModes"] --> sources["step.CargoResolveSources"] --> ref["step.WorktreePickRef"] --> checkref["step.WorktreeCheckRef"]
    checkref --> volumes["step.CargoCheckSharedVolumes"] --> shared["step.CargoCheckSharedServices"]
    shared --> pick["step.StackPickDock"] --> sbuild["step.StackBuild"]
  end
  subgraph build ["workflow.WorktreeBuild"]
    direction TB
    create["step.WorktreeCreate"] --> before["step.CargoRunBefore"] --> bring["step.CargoBringFiles"]
    bring --> rewrite["step.CargoRewriteFiles"]
    rewrite --> wo["step.WorktreeWriteOverride"] --> co["step.WorktreeCheckOverride"]
  end
  subgraph network ["workflow.NetworkUp"]
    direction TB
    net["step.NetworkCreate"] --> connect["step.CargoConnectServices"]
  end
  subgraph copy ["workflow.CargoCopy"]
    direction TB
    vols["step.CargoCopyVolumes"] --> cmds["step.CargoRunAfter"]
  end
  prepare --> build
  build --> network
  network --> copy
  copy --> report["report of internal/cli<br/>the URLs, after the workflow"]
  build -. "error once step.WorktreeCreate ran" .-> hint["workflow.BaysCleanupHint<br/>keeps the worktree, prints bay undock"]
```


## Steps in order

| #  | Step                            | Dry run  | Does                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Writes                                                         |
| -- | ------------------------------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| 1  | `step.WorktreeFindTarget`       | `Run`    | The worktree that has the branch, wherever it is, with `Adopt`, or `<main>/.worktrees/<BAY_PROJECT>`. Before the fetch and the questions, fails with `no Compose file in <main>`, `<branch> is not a valid branch name`, `<path> is a worktree of bay already`, `<override> exists, and bay writes its own`, or `<path> exists. Run bay undock <branch> --worktree, or pick another branch`                                                                                     | `Path`, `Adopt`                                                |
| 2  | `step.WorktreeCheckBranch`      | `Run`    | The branch is free in every checkout but the one adopted. Before the fetch and the questions, fails with `<branch> is checked out in <path>. Work there, or use another branch`                                                                                                                                                                                                                                                                                                 | nothing                                                        |
| 3  | `step.WorktreeFetchOrigin`      | `Run`    | `git fetch origin`, with `--dry-run` too                                                                                                                                                                                                                                                                                                                                                                                                                                        | remote-tracking refs                                           |
| 4  | `step.CargoResolveModes`        | `Run`    | The mode of each cargo: `--inherit` and `--inherits`, then the question, which offers share from main and from each dock that runs the item, then the config. The first to read `bay.Workspace.MainCompose`, which runs `docker compose config` in main once                                                                                                                                                                                                                    | `Modes`                                                        |
| 5  | `step.CargoResolveSources`      | `Run`    | The dock of each `<id>=share@<dock>`, followed to the dock that runs the item `fresh`, or to main. Fails when the dock is main, has no docked worktree, does not run the item, or ends a chain at a dock that is gone: `docs/spec/ports.md`, section "Services shared from a dock"                                                                                                                                                                                              | `Sources`                                                      |
| 6  | `step.WorktreePickRef`          | `Run`    | The local branch, then `origin/<branch>`, then a new branch from `worktree.Repo.DefaultRef`                                                                                                                                                                                                                                                                                                                                                                                     | `Ref`, `GitAdd`                                                |
| 7  | `step.WorktreeCheckRef`         | `Run`    | The ref does not commit the override, or fails with `<ref> commits <override>, which bay writes. Untrack it with: git rm --cached <override>`                                                                                                                                                                                                                                                                                                                                   | nothing                                                        |
| 8  | `step.CargoCheckSharedVolumes`  | `Run`    | Main has each volume in mode `share`, or fails with `volume <name> of main does not exist, so <id> cannot share it. Start main once (docker compose up in main), or give <id> the mode fresh`. Runs before step 8 starts anything in main. A volume that a service in mode `share` mounts in main counts as there, since `bay` starts that service and its up makes the volume                                                                                                  | nothing                                                        |
| 9  | `step.CargoCheckSharedServices` | `Run`    | Each service in mode `share` runs in main or in the dock it comes from, through `providers` and `runningIn` of `internal/bay/step/main_services.go`. One that is down starts there, or under `--dry-run` prints `would start <services> in <main or the branch>`. Before it starts one, it takes the containers of that project off each `_bay` network that no longer exists. After it starts one, it puts that service back on the network of each other dock that shares it. | nothing                                                        |
| 10 | `step.StackPickDock`            | `Run`    | The lowest dock from 1 no worktree uses, and the offset whose ports are free, hashed from the project and the name, or from the dock with `ports.offset: step`. `Free` replaces the check of the host in the tests                                                                                                                                                                                                                                                              | `Dock`, `Offset`                                               |
| 11 | `step.StackBuild`               | `Run`    | The `bay.Stack` of the new worktree. With `--dry-run`, exports the ref into `Export` for Compose to read                                                                                                                                                                                                                                                                                                                                                                        | `Stack`                                                        |
| 12 | `step.WorktreeCreate`           | `DryRun` | `git worktree add`, unless adopted, the state file, the exclude line of the override                                                                                                                                                                                                                                                                                                                                                                                            | worktree, `<git dir of the worktree>/bay`, `.git/info/exclude` |
| 13 | `step.CargoRunBefore`           | `DryRun` | The `before` commands of each cargo for `dock`, then for its mode, through `cargo.Shell`. A failure stops `bay dock` before it brings a file or touches main                                                                                                                                                                                                                                                                                                                    | what the commands do                                           |
| 14 | `step.CargoBringFiles`          | `DryRun` | Each entry of `files`: `share` links it, `copy` copies it, a file the worktree already has stays, such as one the ref tracks. `cargo.FileCargo.Placement` decides                                                                                                                                                                                                                                                                                                               | files of the worktree                                          |
| 15 | `step.CargoRewriteFiles`        | `DryRun` | Each entry of `files` with `dotenv: true`, copied from main or created, then the ports (with `host: true`, the host of each http URL too), `vars` and the bay block                                                                                                                                                                                                                                                                                                             | env files                                                      |
| 16 | `step.WorktreeWriteOverride`    | `DryRun` | The Compose override: project, ports of the dock, `scale: 0` on `share` services, network, `share` volumes. Fails first, also under `--dry-run`, on a port moved outside 1 to 65535                                                                                                                                                                                                                                                                                             | the override                                                   |
| 17 | `step.WorktreeCheckOverride`    | `DryRun` | A plain `docker compose` in the worktree reads the override, or fails with `Compose does not read <override>:`. Its `DryRun` is empty                                                                                                                                                                                                                                                                                                                                           | nothing                                                        |
| 18 | `step.NetworkCreate`            | `DryRun` | `<BAY_PROJECT>_bay`, when a service is in mode `share`                                                                                                                                                                                                                                                                                                                                                                                                                          | Docker network                                                 |
| 19 | `step.CargoConnectServices`     | `DryRun` | Each container in mode `share`, of main or of the dock it comes from, on the network, with the service name as alias. A service it starts first leaves each `_bay` network that no longer exists.                                                                                                                                                                                                                                                                               | network membership                                             |
| 20 | `step.CargoCopyVolumes`         | `DryRun` | Each volume in mode `copy` that main has, with the containers of main that use it stopped. A volume main lacks is skipped and starts empty. Its line counts the volumes it copied and the fresh ones that `docker compose up` creates, then names each one                                                                                                                                                                                                                      | Docker volumes                                                 |
| 21 | `step.CargoRunAfter`            | `DryRun` | The `after` commands of each cargo for its mode, then for `dock`, through `cargo.Shell`                                                                                                                                                                                                                                                                                                                                                                                         | what the commands do                                           |

## Errors and --dry-run

- A failure in `workflow.WorktreePrepare` leaves nothing behind.
- From `step.WorktreeCreate` on, `workflow.BaysCleanupHint` keeps the worktree and adds `The worktree stays for diagnosis. Clean up with: bay undock <branch> --worktree --force`, or `bay undock <branch>` for an adopted worktree, which keeps it.
- With `--dry-run`, `workflow.BaysDock` makes a temporary directory before `workflow.WorktreePrepare` and removes it at the end, after an error too. `step.StackBuild` exports the ref there, so Compose never reads the untracked files of main.

Where `bay dock` stops decides what is left:

```mermaid
stateDiagram-v2
  direction LR
  state "workflow.WorktreePrepare done, nothing on disk yet" as planned
  state "workflow.WorktreeBuild done: worktree, before commands, files, override" as built
  state "workflow.NetworkUp done: network, services of main on it" as docked
  state "workflow.CargoCopy done: volumes, after commands" as copied
  state "report of internal/cli done: the URLs" as reported
  state "nothing to clean up" as nothing
  state "worktree kept: bay undock feat/warp-drive --worktree --force" as kept
  [*] --> planned
  planned --> built
  built --> docked
  docked --> copied
  copied --> reported
  reported --> [*]
  planned --> nothing: error
  built --> kept: error
  docked --> kept: error
  copied --> kept: error
```


## Types

| Type                                                                     | Used for                                                                                                                                                                                                   |
| ------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cli.Answers`, `cli.Question`                                            | The mode of each cargo with `ask`, and the start of the services of main in mode `share`                                                                                                                   |
| `worktree.Repo`, `worktree.Checkouts`, `worktree.Checkout`               | git, the main checkout, the checkout of the new worktree                                                                                                                                                   |
| `worktree.State`                                                         | The state file `step.WorktreeCreate` writes, `bay` in the git dir of the worktree: branch, dock, offset, modes, base                                                                                       |
| `bay.Stack`                                                              | Project, network, Compose config and variables of the worktree                                                                                                                                             |
| `compose.Compose`                                                        | The `docker compose config` of main, from `bay.Workspace.MainCompose`, and of the worktree, from `bay.Stack.Compose`                                                                                       |
| `compose.Override`, `compose.Plan`                                       | The override `step.WorktreeWriteOverride` writes and `step.WorktreeCheckOverride` checks                                                                                                                   |
| `compose.Ports`                                                          | The published ports of the files, moved by the offset: the ports of the override and of the dotenv files                                                                                                   |
| `compose.Files`                                                          | The Compose file of main and the name of the override, which `step.WorktreeFindTarget`, `step.WorktreeCheckRef`, `step.WorktreeCreate`, `step.WorktreeWriteOverride` and `step.WorktreeCheckOverride` read |
| `cargo.Render`, `cargo.Files`, `cargo.PathProblem`, `cargo.CleanPath`    | The dotenv files, the globs of `files` and the rules of their paths                                                                                                                                        |
| `cli.URLs`                                                               | The URLs that `report` prints before the `bay env` line, once the workflow returns                                                                                                                         |
| `cargo.Shell`                                                            | Runs the `before` and `after` commands, and expands the `vars` of the dotenv files with bash                                                                                                               |
| `worktree.Name`, `worktree.Project`, `worktree.Network`, `worktree.Host` | `BAY_NAME`, `BAY_PROJECT`, the network and the host                                                                                                                                                        |
| `engine.Engine`, `engine.Docker`, `engine.Podman`                        | Every call to Docker or Podman                                                                                                                                                                             |
