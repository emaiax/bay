# orbit scenario

This directory builds `orbit`, the fictional large repo of `docs/spec/examples.md`: a program that colonizes the galaxy. It is the main test case of `bay`: every feature runs against it. It reproduces the parts of a large stack that `bay` must handle: 30 services, 31 published ports, logical replication from `terra` to five colonies in a chain (`terra` feeds `proxima`, `barnard` and `sirius`, `proxima` feeds `gliese`, `gliese` feeds `trappist`), an outpost per colony that depends on its replica, data migrations, an api that depends on most of the stack, a one-shot job that other services depend on, files outside git, two bundle volumes that an api and its worker share, and `lua`, a snapshot image that restores `terra_data` and `archive_data` faster than a copy. `.bay.yaml` is its config, which `README.md` at the repo root shows.

Every service except the six databases is a `busybox` container that only listens on its ports.

## Map of the stack

`terra` holds the master registry of worlds, and each colony keeps a replica of it, fed by the colony one hop closer to home. Each colony runs the minimal set: its database and an outpost that reads it. Every other service runs around `sol`, the api. The colonies take their names from real stars, and the chain follows their real distance from the sun: Proxima Centauri at 4.24 ly, Barnard's Star at 5.96 ly, Sirius at 8.6 ly, Gliese 667 at 23.6 ly and TRAPPIST-1 at 40.7 ly.

Every service, in the order of `docker-compose.yml`. The volume is the one the service mounts.

| Service             | Role                                                                                                                  | Host ports in main | Volume              | Depends on                                                                         |
| ------------------- | --------------------------------------------------------------------------------------------------------------------- | ------------------ | ------------------- | ---------------------------------------------------------------------------------- |
| `terra`             | master registry of worlds: worlds, outposts, missions, `schema_migrations`. Publishes `worlds`                        | 15432              | `terra_data`        |                                                                                    |
| `proxima`           | colony, replicates `worlds` from `terra`                                                                              | 15433              | `proxima_data`      | `terra`                                                                            |
| `barnard`           | colony, replicates `worlds` from `terra`                                                                              | 15434              | `barnard_data`      | `terra`                                                                            |
| `sirius`            | colony, replicates `worlds` from `terra`                                                                              | 15435              | `sirius_data`       | `terra`                                                                            |
| `gliese`            | colony, replicates `worlds` from `proxima`                                                                            | 15436              | `gliese_data`       | `proxima`                                                                          |
| `trappist`          | colony at the frontier, replicates `worlds` from `gliese`                                                             | 15437              | `trappist_data`     | `gliese`                                                                           |
| `proxima-outpost`   | outpost of `proxima`, reads its replica                                                                               | 13001              |                     | `proxima`                                                                          |
| `barnard-outpost`   | outpost of `barnard`, reads its replica                                                                               | 13002              |                     | `barnard`                                                                          |
| `sirius-outpost`    | outpost of `sirius`, reads its replica                                                                                | 13003              |                     | `sirius`                                                                           |
| `gliese-outpost`    | outpost of `gliese`, reads its replica                                                                                | 13004              |                     | `gliese`                                                                           |
| `trappist-outpost`  | outpost of `trappist`, reads its replica                                                                              | 13005              |                     | `trappist`                                                                         |
| `sol`               | the api, mission control                                                                                              | 13000              | `sol_bundle`        | `terra`, `proxima`, `barnard`, `launchpad`, `customs`, `comms`, `archive`, `fleet` |
| `relay`             | relay station in front of `sol`, the gateway                                                                          | 14000              | `relay_bundle`      | `sol`                                                                              |
| `fleet`             | worker of `sol`, runs its missions                                                                                    |                    | `sol_bundle`        | `terra`, `proxima`, `barnard`, `launchpad`, `comms`                                |
| `courier`           | worker of `relay`                                                                                                     |                    | `relay_bundle`      | `launchpad`                                                                        |
| `launchpad`         | launch queue of the workers                                                                                           | 16379              | `launchpad_data`    |                                                                                    |
| `portal`            | portal of the colonists                                                                                               | 18080              |                     | `sol`, `probe`                                                                     |
| `bridge`            | console of the operators                                                                                              | 18081              |                     | `sol`, `probe`                                                                     |
| `probe`             | one-shot job: maps the sectors for the front ends, then exits 0                                                       |                    |                     |                                                                                    |
| `customs`           | identity of the colonists, reads `idp-users.yaml`                                                                     | 18085              |                     |                                                                                    |
| `comms`             | transmissions: SMTP and its panel                                                                                     | 11025, 11080       |                     |                                                                                    |
| `hangar`            | file hangar, over SFTP                                                                                                | 12222              | `hangar_data`       |                                                                                    |
| `cartographer`      | draws the star charts that `sol` hands out                                                                            | 18089              |                     |                                                                                    |
| `archive`           | archive of the program: object storage and its console                                                                | 19000, 19001       | `archive_data`      |                                                                                    |
| `survey-north`      | sky survey of the north, joins the cluster of `survey-south`                                                          | 17000, 17100       | `survey_north_data` | `survey-south`                                                                     |
| `survey-south`      | sky survey of the south                                                                                               | 17001, 17101       | `survey_south_data` |                                                                                    |
| `blueprints-portal` | parts catalog of `portal`                                                                                             | 16006              |                     | `probe`                                                                            |
| `blueprints-bridge` | parts catalog of `bridge`                                                                                             | 16007              |                     | `probe`                                                                            |
| `fleet-monitor`     | queue panel of `fleet`, reads the `launchpad` of its network                                                          | 18087              |                     |                                                                                    |
| `courier-monitor`   | queue panel of `courier`, reads the `launchpad` of its network                                                        | 18088              |                     |                                                                                    |
| `lua`               | snapshot `orbit-lua:v1` of `terra_data` and `archive_data`. Never runs: its profile keeps it out of `up` and `config` |                    |                     |                                                                                    |

## Start the stack

The steps below run orbit without bay. "Run bay on orbit" runs it through bay.

Run these commands from this directory. Always pass `-p`: an inherited `COMPOSE_PROJECT_NAME` in the shell selects a different project.

1. Run `just copy-env-files && just copy-local-files`. Expected: no output, and `git status --ignored` lists the three `.env` and both `.tool-versions` as ignored.
2. Run `docker compose -p orbit up -d`. Expected: 29 containers running, and `probe` exited with code 0.
3. Run `docker compose -p orbit exec -T trappist psql -U postgres -d orbit -tAc "SELECT count(*) FROM worlds"`. Expected: `8`, the worlds of `db/terra.sql`, through `proxima` and `gliese`.
4. Run `COMPOSE_PROJECT_NAME=orbit just migrate`. Expected: `applied 001_add_outposts`, `applied 002_add_missions`, `applied 003_add_frontier_worlds`.
5. Run the query of step 3 again. Expected, within a few seconds: `13`. 003 adds the frontier worlds on `terra`, and every colony replicates them.

## Start from the snapshot

The real stack restores its databases and its object storage from a snapshot image pulled from a registry, because a copy of `terra_data` takes too long. orbit builds that image, `lua`, from `db/terra.sql` and the first two migrations, in `db/snapshot/Dockerfile`. It restores into the volumes of `COMPOSE_PROJECT_NAME`, so the same recipes work in main and in a worktree.

Run these steps on a project with no volumes, for example after "Remove the stack".

1. Run `COMPOSE_PROJECT_NAME=orbit just restore-db-snapshot restore-s3-snapshot`. Expected: `restored terra_data`, then `restored archive_data`. The first run builds `orbit-lua:v1`, every other run reuses it.
2. Run `docker compose -p orbit up -d`. Expected: 29 containers running, and `probe` exited with code 0. `terra` skips `db/terra.sql`, because its data directory is not empty.
3. Run `docker compose -p orbit exec -T trappist psql -U postgres -d orbit -tAc "SELECT count(*) FROM worlds"`. Expected: `8`. Each colony starts empty, subscribes to its upstream and copies `worlds`.
4. Run `COMPOSE_PROJECT_NAME=orbit just migrate`. Expected: `applied 003_add_frontier_worlds` only. The snapshot holds 001 and 002 in `schema_migrations`.
5. Run the query of step 3 again. Expected, within a few seconds: `13`.
6. Run `COMPOSE_PROJECT_NAME=orbit just restore-db-snapshot`. Expected: `terra_data is not empty`, and exit 1. A restore never writes over data.

## Run bay on orbit

`bay` needs a git repo, so this directory gets one of its own: `just orbit-init`, from the root of `bay`, runs `git init` here on branch `develop`, points `origin` at the repo itself, commits the files, and runs `just copy-env-files false && just copy-local-files`. `bay` keeps tracking every file of this directory. The repo inside is only for tests.

1. From the root of `bay`, run `just orbit-init`. Expected: `orbit: scenario/orbit is a git repo on develop`.
2. `cd scenario/orbit`, then run `docker compose -p orbit up -d`. Expected: 29 containers running, and `probe` exited with code 0.
3. Run `../../bin/bay dock feat/x --yes`, or any other command of `bay`. Use `../../bin/bay`, not the `bay` on `PATH`: it runs the code of this checkout. Expected: a line per action, then `Variables: bay env feat/x`. The worktree lives in `.worktrees/orbit-feat-x/`.
4. To start over, from the root of `bay`, run `just orbit-reset`. It asks, then removes every Compose project, volume and network named `orbit` or `orbit-*`, removes `.git` and `.worktrees` of this directory, and runs `just orbit-init` again.

### The service items of .bay.yaml

`.bay.yaml` splits the services into items a worktree takes one by one. A plain `bay dock` runs the four app items fresh and shares the rest of main, except `outposts` and `dashboards`, which it skips. Pick another mode with `--inherit <item>=<mode>`, as in `bay dock feat/x --inherit api=share --inherit front=fresh`.

| Item         | Services                                     | `ask`        | Default | Why it is apart                                                    |
| ------------ | -------------------------------------------- | ------------ | ------- | ------------------------------------------------------------------ |
| `api`        | `sol`, `probe`                               | share, fresh | fresh   | a front end branch can use main's api                              |
| `workers`    | `fleet`, `courier`                           | share, fresh | fresh   | an api branch that does not change the jobs can use main's workers |
| `queue`      | `launchpad`                                  | share, fresh | fresh   | it goes with whoever runs the workers                              |
| `front`      | `relay`, `portal`, `bridge`                  | share, fresh | fresh   | an api branch can use main's front ends                            |
| `db`         | the 6 databases                              | share, fresh | share   | the replication chain moves together                               |
| `outposts`   | the 5 outposts                               | skip, fresh  | skip    | nothing depends on them, and each only reads its colony's replica  |
| `infra`      | `customs`, `comms`, `hangar`, `cartographer` |              | share   | the infrastructure around `sol`                                    |
| `archive`    | `archive`                                    | share, fresh | share   | a worktree can run its own, restored from `lua`                    |
| `survey`     | `survey-north`, `survey-south`               |              | share   | the two nodes index the sky together                               |
| `dashboards` | the 2 parts catalogs and the 2 queue panels  | skip, fresh  | skip    | optional                                                           |

With `workers` and `queue` shared and `api` fresh, the `sol` of the worktree puts its jobs on the queue of main, and the workers of main run them against the databases of main.

### Commit in bay, never in orbit

Inside this directory, `git` is the repo of orbit: a `git commit` there stays in that repo and never reaches `bay`. Commit every change to orbit from the root of `bay`, as any other file.

`bay dock` branches from `develop` of the orbit repo, so a new worktree has the files as `just orbit-init` committed them. To test a change in a worktree, run `just orbit-reset`, which commits the files of today. `.bay.yaml` and the `.env` files are read from this directory, so a change to them applies at once.

### Check orbit and bay on it

From the root of `bay`, run `just orbit-smoke`. `tests/orbit/README.md` lists its groups and what each one checks.

## Recipes

`justfile` has stand-ins for the tasks of the real repo. They use the Compose project of the shell, so set `COMPOSE_PROJECT_NAME=orbit` first. Run `just` with no argument to list them.

| Recipe                      | What it does                                                                                                       |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `copy-env-files [override]` | Copies each `apps/*/.env.example` to `.env`. `just copy-env-files false` keeps the files that exist                |
| `copy-local-files`          | Copies `.tool-versions.example` and `apps/sol/.tool-versions.example` to the file without `.example`               |
| `migrate`                   | Applies each `db/migrate/*.sql` file that is not in `schema_migrations` of `terra`                                 |
| `snapshot`                  | Builds `orbit-lua:v1`, unless it exists                                                                            |
| `restore-db-snapshot`       | Unpacks `terra_data` of the snapshot into the empty `terra_data` of the project. Exits 1 on a volume with data     |
| `restore-s3-snapshot`       | Unpacks `archive_data` of the snapshot into the empty `archive_data` of the project. Exits 1 on a volume with data |

Several recipes run in one call, as `just restore-db-snapshot restore-s3-snapshot`, but a recipe with an argument takes the next word: `just copy-env-files copy-local-files` passes `copy-local-files` as `override`. Chain those with `&&`.

## Known failures that the scenario reproduces

These are the failures that `bay` must fix. Both were reproduced on 2026-11-17 with Docker 29.9.3 and Compose 5.7.0.

| Failure                          | How to reproduce                                                                                                                                                                                                  | Result                                                                                                                                                                                                                                                                      |
| -------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Replication stops in a copy      | Stop the databases of `orbit`, copy the six `orbit_*_data` volumes to `orbit-copy_*_data` with `docker run ... cp -a`, then run `docker compose -p orbit-copy up -d terra proxima barnard sirius gliese trappist` | `proxima` logs `could not translate host name "orbit-terra-1" to address`, `gliese` the same for `orbit-proxima-1`. `ALTER SUBSCRIPTION <colony>_sub CONNECTION 'host=<upstream> ...'` fixes it. `.bay.yaml` runs `db/uplink.sh` as the `after` of `db_data` in mode `copy` |
| Copied volumes survive `down -v` | Create the copy volumes with `docker volume create`, as above, then run `docker compose -p orbit-copy down -v`                                                                                                    | The three `orbit-copy_*_data` volumes still exist. Compose removes only the volumes that have its labels                                                                                                                                                                    |

## Remove the stack

Run `docker compose -p orbit down -v`. Expected: no container and no volume that starts with `orbit`.
