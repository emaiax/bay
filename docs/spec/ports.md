# Ports, override and shared services

This file defines how `bay` shifts host ports, writes and checks the Compose override, and connects worktrees to main's `share` services.

## Ports

`bay` reads published ports via `docker compose config` and shifts every worktree host port by one offset so the distance between ports stays constant. A worktree port that equals main's port already shifted counts as main's: Compose read it from a var of the worktree `.env` that bay wrote, such as `PORT` in `${PORT:-4000}:4000`, and shifting it again would move it twice. A port the branch changed otherwise is shifted as it is. Main has offset 0. `ports.offset` chooses how a new worktree picks its offset:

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

For each published port, `bay` exports `BAY_PORT_<SERVICE>_<CONTAINER_PORT>` (e.g. `BAY_PORT_SOL_3000=21524`).

1. Collision checks cover every published port against main, other worktrees and the host.
2. With `hash`, collisions retry `<project>/<BAY_NAME>#1`, `#2`, up to 100 tries.
3. With `step`, docks whose shifted ports collide with main or another worktree are skipped.
4. Ports without a host number (e.g. `127.0.0.1::5432`) stay unchanged.
5. Services in mode `share` or `skip` do not start in the worktree, so their ports are skipped.
6. `bay` reads the checkout's base Compose file without its override, so ports are always base + offset.
7. The offset is saved in the state file so config changes do not move existing worktrees. To reassign an offset, run `bay undock <branch>` then `bay dock <branch>`.

## Where the override lives

`bay` writes the override beside the first Compose file found among `compose.yaml`, `compose.yml`, `docker-compose.yaml` and `docker-compose.yml`, inserting `.override` before the extension (e.g. `docker-compose.override.yml`).

1. On worktree creation, `bay` appends `/<override path>` to `$(git rev-parse --git-common-dir)/info/exclude` once (creating `info/` if missing). `bay undock` keeps the line for other worktrees.
2. If the target ref commits the override file, `bay dock` exits 1 before creating anything and names the file.
3. A `files` entry or glob matching a Compose override is invalid config, exit 2.

## Compose must read the override

After writing files and the override, `bay` runs plain `docker compose config` in the worktree with no `-f`, `-p` or `COMPOSE_PROJECT_NAME`. The output must contain `<BAY_PROJECT>`, every shifted worktree port (never main's), `scale: 0` on every `share` or `skip` service, and network `<BAY_PROJECT>_bay` on every other service when `share` services exist. Otherwise `bay dock` exits 1 and names the cause (Compose ignoring `!override`, `COMPOSE_FILE` skipping the override, or a conflicting `COMPOSE_PROJECT_NAME` in `.env`).

## Services of main in mode share

When a `share` service is down in main, `bay dock`, `bay run`, `bay reset`, `bay start` and `bay link` start it with `docker compose -p <project> up -d --wait <services>` in main, with no question and whatever `--yes` says. They keep `--wait` under `--no-wait` and `containers.wait: false`: the worktree reaches them over its network as soon as its own containers start, so they must be up first. Under `--dry-run` they print `would start <services> in main` and start nothing.

## Services shared from a dock

A service item in mode `share` comes from main, or from a dock that `--inherit <id>=share@<branch>` or `<id>=share@<dock>` names, in `bay dock`, `bay run` and `bay reset`. The dock finds its checkout as every command does: a branch, its `BAY_NAME` or a dock number, exit 2 when a number is both. Only service items take a source: volumes and files share from main.

```sh
bay run feat/api --inherit db=fresh
bay run feat/frontend --inherit db=share@feat/api
```

The source is the dock that runs the item. When the dock named shares the item itself, `bay` follows what its state file records, to the dock that runs the item `fresh`, or to main when the chain ends in a plain `share`. It follows the chain once, when it docks, and the state file keeps the source and the docks it went through, so a dock that shares from a dock that shares from a third one names it in one go:

```sh
bay run feat/megazord --inherits db=share@feat/api,archive=share@feat/files
bay run feat/admin --inherit db=share@feat/megazord   # db comes from feat/api, through feat/megazord
```

| Situation                                                  | What `bay` does                                                                                |
| ---------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `share@<x>` on an item whose `ask` lacks `share`           | Exits 2, as for any mode the item cannot take                                                  |
| `share@<x>` on a volume or a file item                     | Exits 2 with `share@ takes a service item: volumes and files share from main`                  |
| `<x>` is main                                              | Exits 1 with `<x> is main. Use <id>=share`                                                     |
| `<x>` has no docked worktree, or is the dock being reset   | Exits 1, naming `<x>`                                                                          |
| `<x>` runs the item in mode `skip`, or does not have it    | Exits 1 with `<x> does not run <id>. Share it from a dock that runs it fresh`                  |
| The chain comes back to the dock being reset               | Exits 1, naming the docks it went through                                                      |
| The chain ends at a dock that is no longer docked          | Exits 1, naming that dock: reset `<x>` to give it another source                               |
| The source's containers of the item are down               | The prompt of "Services of main in mode share", with the dock in place of main                 |

The source dock's containers of the item join `<BAY_PROJECT>_bay` under their service names, as main's do, and keep their own networks, so a shared service still reaches the services of its own dock. The state file of the dock gets `sources`, by item id: `from`, the branch of the source dock, missing when the chain ends in main, and `via`, the branches the chain went through, missing when there were none. A state file with no `sources`, or an item missing from it, shares from main. `bay reset` keeps the recorded source of an item that stays in `share`, after it checks the source still runs it; `--inherit <id>=share` takes it back to main. Every command after `bay dock` uses the recorded source and never follows the chain again: a dock the chain went through is not a source, and a change to it reaches the docks that went through it only on their next `bay reset`.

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

The ports in dotenv files, `BAY_PORT_*` and `bay print-urls` of a service shared from a dock are those the source dock publishes for the same container port, read from its own Compose files and offset, so a browser or a host tool reaches the containers the dock uses. `bay print-urls` prints them on the host of the source dock, and so does a dotenv file with `host: true` (`docs/spec/config.md`, "Move the host of each URL"). Internal Compose hosts such as `terra:5432` stay: the alias already reaches the source. A service shared from main keeps main's ports. A source no longer docked, or no longer running the item `fresh`, leaves main's ports in place, since `bay start` and `bay link` refuse it.

## How a service in mode `share` works

The override sets `scale: 0` on each `share` service so `depends_on` stays valid without starting it. `bay` creates `<BAY_PROJECT>_bay`, attaches it as an external network to every non-`share` worktree service, and connects main's `share` containers to it with the service name as alias. Main's other services never join, so service names resolve cleanly to either main (for `share`) or the worktree (for everything else).

1. Every `share` service must run in main (see Services of main in mode share above). A refusal exits 1 before `bay dock` creates anything.
2. Recreating a container in main, or in the dock an item shares from, drops its network attachment; restarting keeps it. After each `docker compose up` it runs, `bay` puts the running shared containers of that project back on the network of every dock that shares them, and logs `reconnect dock <network> to <source>`, `main` or the dock the services come from, with a `docker network connect <network> <service>` line per service. A recreate made outside `bay`, such as a plain `docker compose up` in main, needs `bay link` or `bay start` of each dock.
3. `bay undock` disconnects main's containers, running or stopped, and removes the network after removing worktree containers. Missing connections or networks are ignored.
4. A container that still names a `_bay` network that no longer exists cannot start: Docker fails with `network <id> not found`. Before each `docker compose up`, `bay` takes such containers off that network and logs `disconnect <n> containers from <network>, which no longer exists`, with a `docker network disconnect <network> <container>` line per container. Under `--dry-run` it prints `would disconnect <container> from <network>, which no longer exists` for each. A network made again under the same name counts as gone: the container still holds the old ID. Networks whose name does not end in `_bay` are not bay's and stay.
5. Do not use `profiles` (breaks `depends_on`) or join main's network directly (causes duplicate DNS aliases).
6. Services using `network_mode` cannot join the bay network or reach main's `share` services.
7. Compose still creates empty volumes for `scale: 0` services; `bay undock` removes them with the project's volumes.
