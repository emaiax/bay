# Ports, override and shared services

This file defines how `bay` shifts host ports, writes and verifies the Compose override, and connects worktrees to shared services.

## Ports

`bay` reads published ports via `docker compose config` and shifts every worktree host port by one offset so the distance between ports stays constant. Main always has offset 0.

If a worktree port already equals main's shifted port, `bay` treats it as main's base port rather than shifting it a second time. That happens when Compose interpolates a variable from the worktree `.env` that `bay` already rewrote (such as `PORT` in `${PORT:-4000}:4000`). A port that the branch changed to a different value is shifted as it is.

`ports.offset` chooses how a new worktree picks its offset:

| `ports.offset`  | Offset                                                                                                                                       |
| --------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `hash`, default | `1000 + crc32("<project>/<BAY_NAME>") % room` where `room` keeps the highest port at or below 32767 (below the Linux/macOS ephemeral ranges) |
| `step`          | `dock * ports.step` (10 by default). Example: with `step: 100`, 8080 becomes 8180 on dock 1                                                  |

Example override for `feat/warp-drive` in `orbit` (hashed offset 8524):

```yaml
name: "orbit-feat-warp-drive"
services:
  sol:
    ports: !override
      - "21524:3000"
  survey-north:
    ports: !override
      - "25524:7000"
      - "25624:7100"
```

For each published port, `bay` exports `BAY_PORT_<SERVICE>_<CONTAINER_PORT>` (for example `BAY_PORT_SOL_3000=21524`).

### Port rules

1. Collision checks cover every published port against main, other worktrees and the host.
2. With `hash`, collisions retry `<project>/<BAY_NAME>#1`, `#2`, up to 100 tries.
3. With `step`, docks whose shifted ports collide with main or another worktree are skipped.
4. Ports without a host number (for example `127.0.0.1::5432`) stay unchanged.
5. Services in mode `share` or `skip` do not start in the worktree, so their ports are skipped.
6. `bay` reads the worktree's base Compose file without its override, so ports are always base + offset.
7. The offset is saved in the state file so config changes do not move existing worktrees. To reassign an offset, run `bay undock <branch>` then `bay dock <branch>`.

## Compose override

### Where the override lives

`bay` writes the override beside the first Compose file found among `compose.yaml`, `compose.yml`, `docker-compose.yaml` and `docker-compose.yml`, inserting `.override` before the extension (for example `docker-compose.override.yml`).

1. On worktree creation, `bay` appends `/<override path>` to `$(git rev-parse --git-common-dir)/info/exclude` once (creating `info/` if missing). `bay undock` keeps the line for other worktrees.
2. If the target ref commits the override file, `bay dock` exits 1 before creating anything and names the file.
3. A `files` entry or glob matching a Compose override is invalid config and exits 2.

### Compose must read the override

After writing files and the override, `bay` runs plain `docker compose config` in the worktree with no `-f`, `-p` or `COMPOSE_PROJECT_NAME`. The output must contain:

- `<BAY_PROJECT>` as the project name
- every shifted worktree port (never main's)
- `scale: 0` on every `share` or `skip` service
- network `<BAY_PROJECT>_bay` on every other service when `share` services exist

If any check fails, `bay dock` exits 1 and names the cause: Compose ignoring `!override`, `COMPOSE_FILE` skipping the override, or a conflicting `COMPOSE_PROJECT_NAME` in `.env`.

## Shared services

### How a service in mode `share` works

The override sets `scale: 0` on each `share` service so `depends_on` stays valid without starting it in the worktree. `bay` creates `<BAY_PROJECT>_bay`, attaches it as an external network to every non-`share` worktree service, and connects the source's `share` containers to it using the service name as alias. Other services of the source never join, so DNS names resolve cleanly to the source for `share` services and to the worktree for everything else.

Rules and network lifecycle:

1. Every `share` service must run in its source (see "Services of main in mode share" below). A refusal exits 1 before `bay dock` creates anything.
2. Recreating a container in main or in a source dock drops its network attachment, while restarting keeps it. After each `docker compose up` it runs, `bay` reconnects the running shared containers of that project to every dock that shares them and logs `[network reconnect docks] dock <network> to <source>` (`main` or the dock the services come from), with a `docker network connect <network> <service>` line per service. A recreate made outside `bay` (such as plain `docker compose up` in main) requires running `bay link` or `bay start` on each affected dock.
3. `bay undock` disconnects the source's containers (running or stopped) and removes the network after removing worktree containers. Missing connections or networks are ignored.
4. A container still attached to a removed `_bay` network fails to start with `network <id> not found`. Before each `docker compose up`, `bay` disconnects such containers from any missing `*_bay` network (a recreated network with the same name still counts as missing because the container holds the old ID) and logs `<n> containers from <network>, which no longer exists` under `[network disconnect missing]` before the up of the worktree, or `disconnect <n> containers from <network>, which no longer exists` under `[cargo start services]` before the up of a shared service, with a `docker network disconnect <network> <container>` line per container. Under `--dry-run`, it prints `would disconnect <container> from <network>, which no longer exists` for each. Networks not ending in `_bay` are left untouched.
5. Do not use `profiles` (breaks `depends_on`) or join main's network directly (causes duplicate DNS aliases).
6. Services using `network_mode` cannot join the bay network or reach shared services.
7. Compose still creates empty volumes for `scale: 0` services; `bay undock` removes them with the project's volumes.

### Services of main in mode share

When a `share` service is down in main, `bay dock`, `bay run`, `bay reset`, `bay start` and `bay link` start it automatically:

- Command: `docker compose -p <project> up -d --wait <services>` in main, without asking and regardless of `--yes`.
- Wait behavior: `--wait` always stays on, even under `--no-wait` or `containers.wait: false`, because the worktree reaches those services over its network as soon as its own containers start.
- Dry-run: prints `would start <services> in main` and starts nothing.

### Services shared from a dock

A service item in mode `share` defaults to main, or can name a source dock via `--inherit <id>=share@<branch>` or `<id>=share@<dock>` in `bay dock`, `bay run` and `bay reset`. Target resolution matches every other command (branch, `BAY_NAME` or dock number; exit 2 if a number matches both). Only service items accept a source: volumes and files always share from main.

```sh
bay run feat/api --inherit db=fresh
bay run feat/frontend --inherit db=share@feat/api
```

#### Chain resolution

The source is the dock that actually runs the item `fresh`. If the named dock shares the item itself, `bay` follows its state file until it reaches the dock running it `fresh`, or main if the chain ends in a plain `share`.

Chain resolution runs once at dock time. The state file records both the final source and the intermediate docks, so a dock can share through another dock in one command:

```sh
bay run feat/megazord --inherits db=share@feat/api,archive=share@feat/files
bay run feat/admin --inherit db=share@feat/megazord   # db comes from feat/api, through feat/megazord
```

#### Error and edge cases

| Situation                                                | What `bay` does                                                                |
| -------------------------------------------------------- | ------------------------------------------------------------------------------ |
| `share@<x>` on an item whose `ask` lacks `share`         | Exits 2, as for any mode the item cannot take                                  |
| `share@<x>` on a volume or a file item                   | Exits 2 with `share@ takes a service item: volumes and files share from main`  |
| `<x>` is main                                            | Exits 1 with `<x> is main. Use <id>=share`                                     |
| `<x>` has no docked worktree, or is the dock being reset | Exits 1, naming `<x>`                                                          |
| `<x>` runs the item in mode `skip`, or does not have it  | Exits 1 with `<x> does not run <id>. Share it from a dock that runs it fresh`  |
| The chain comes back to the dock being reset             | Exits 1, naming the docks it went through                                      |
| The chain ends at a dock that is no longer docked        | Exits 1, naming that dock: reset `<x>` to give it another source               |
| The source's containers of the item are down             | Same auto-start as "Services of main in mode share", targeting the source dock |

#### Network and state

- The source dock's containers join `<BAY_PROJECT>_bay` under their service names while keeping their own networks, so they still reach services in their own dock.
- The consumer's state file stores `sources` keyed by item id: `from` holds the source dock's branch (omitted when the chain ends in main) and `via` holds the intermediate branches (omitted when none).
- A missing `sources` map, or an item absent from it, means the item shares from main.
- `bay reset` keeps the recorded source for an item that stays in `share` after checking that the source still runs it; `--inherit <id>=share` resets it back to main.
- Commands after `bay dock` use the recorded source and never re-walk the chain. Intermediate docks are not sources, so changes to them only affect downstream docks on their next `bay reset`.

```json
{
  "branch": "feat/admin",
  "dock": 3,
  "offset": 300,
  "modes": {
    "db": "share"
  },
  "sources": {
    "db": {
      "from": "feat/api",
      "via": ["feat/megazord"]
    }
  }
}
```

#### Ports and URLs for dock-shared services

- Dotenv files, `BAY_PORT_*` and `bay print-urls` use the host ports published by the source dock (computed from its Compose files and offset), so browsers and host tools reach the containers the dock actually uses.
- `bay print-urls` prints those ports on the source dock's host, and a dotenv file with `host: true` uses that host too (`docs/spec/config.md`, "Move the host of each URL").
- Internal Compose hosts (such as `terra:5432`) stay unchanged because the network alias already points to the source.
- Services shared from main keep main's ports.
- If the source is no longer docked or no longer runs the item `fresh`, main's ports remain in place since `bay start` and `bay link` refuse to start against a missing source.
