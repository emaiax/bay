# Examples

This file holds whole config examples checked by `internal/bay/config/contract_test.go`.

## A small repo: bay

`bay` itself (`scenario/bay/` and `compose.yaml`) runs one dev container with a shared `go` volume, downloading only what a branch adds to `go.mod` in `after.share`:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/emaiax/bay/main/schema/v1/config.json
version: 1
project: bay

cargo:
  volumes:
    # every worktree shares the Go module and build caches of main, so a new worktree downloads only what its go.mod adds
    go:
      mode: share
      after:
        share: docker compose run --rm dev go mod download
```

## A large repo: orbit

`orbit` (`scenario/orbit/`) is a 30-service sandbox with 31 published ports, a master database (`terra`) with five logical-replication colonies, workers, front ends, a one-shot job (`probe`) and a snapshot profile (`lua`). Its `~/.config/bay/orbit.yaml` example:

```yaml
# ~/.config/bay/orbit.yaml
version: 1
project: orbit
base: develop

cargo:
  files:
    # just copy-env-files creates them from the samples. bay moves each localhost:<port> of main to the worktree.
    dotenv:
      name: apps/*/.env
      mode: copy
      dotenv: true
  services:
    db:
      names: [terra, proxima, barnard, sirius, gliese, trappist]
      mode: share
      ask: [share, fresh]
      after:
        fresh:
          - docker compose up -d --wait terra
          - just migrate
    # nothing depends on the outposts, so a worktree skips them
    outposts:
      names: [proxima-outpost, barnard-outpost, sirius-outpost, gliese-outpost, trappist-outpost]
      mode: skip
      ask: [skip, fresh]
  volumes:
    db_data:
      names: [terra_data, proxima_data, barnard_data, sirius_data, gliese_data, trappist_data]
      mode: copy
      ask: [copy, fresh]
      after:
        copy: '"$BAY_CONFIG_DIR/orbit/uplink.sh"'
    bundle:
      names: [sol_bundle, relay_bundle]
      mode: share
      ask: [share, copy, fresh]

```

`uplink.sh` starts the databases and runs `ALTER SUBSCRIPTION ... CONNECTION 'host=<upstream> ...'` on each copied colony so replication points to the worktree's own upstream containers instead of main.
