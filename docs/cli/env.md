# bay env

`bay env [<branch> | <dock>]` prints the variables of a worktree, one per line, or one `export` line for `eval` with `--export`. Behavior: `docs/spec/commands.md`, section `bay env`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

Dock 1, with each item in the mode of the config:

```console
$ bay env feat/warp-drive
BAY_NAME=feat-warp-drive
BAY_DOCK=1
BAY_PROJECT=orbit-feat-warp-drive
COMPOSE_PROJECT_NAME=orbit-feat-warp-drive
BAY_HOST=feat-warp-drive.orbit.localhost
BAY_MAIN=~/code/bay/scenario/orbit
BAY_CONFIG_DIR=~/code/bay/scenario/orbit
BAY_INHERIT_IDP_USERS=copy
BAY_INHERIT_TOOL_VERSIONS=share
BAY_INHERIT_DOTENV=copy
BAY_INHERIT_PORTAL_LOCAL=copy
BAY_INHERIT_DB_DATA=skip
BAY_INHERIT_ARCHIVE_DATA=skip
BAY_INHERIT_BUNDLE=share
BAY_INHERIT_API=fresh
BAY_INHERIT_WORKERS=fresh
BAY_INHERIT_QUEUE=fresh
BAY_INHERIT_FRONT=fresh
BAY_INHERIT_DB=share
BAY_INHERIT_INFRA=share
BAY_INHERIT_ARCHIVE=share
BAY_INHERIT_SURVEY=share
BAY_INHERIT_OUTPOSTS=skip
BAY_INHERIT_DASHBOARDS=skip
BAY_PORT_BRIDGE_8081=26605
BAY_PORT_LAUNCHPAD_6379=24903
BAY_PORT_PORTAL_8080=26604
BAY_PORT_RELAY_4000=22524
BAY_PORT_SOL_3000=21524
```

Exit code: 0.

With `--export`, for `eval "$(bay env feat/warp-drive --export)"`:

```console
$ bay env feat/warp-drive --export
export BAY_NAME=feat-warp-drive BAY_DOCK=1 BAY_PROJECT=orbit-feat-warp-drive COMPOSE_PROJECT_NAME=orbit-feat-warp-drive BAY_HOST=feat-warp-drive.orbit.localhost BAY_MAIN=~/code/bay/scenario/orbit BAY_CONFIG_DIR=~/code/bay/scenario/orbit BAY_INHERIT_IDP_USERS=copy BAY_INHERIT_TOOL_VERSIONS=share BAY_INHERIT_DOTENV=copy BAY_INHERIT_PORTAL_LOCAL=copy BAY_INHERIT_DB_DATA=skip BAY_INHERIT_ARCHIVE_DATA=skip BAY_INHERIT_BUNDLE=share BAY_INHERIT_API=fresh BAY_INHERIT_WORKERS=fresh BAY_INHERIT_QUEUE=fresh BAY_INHERIT_FRONT=fresh BAY_INHERIT_DB=share BAY_INHERIT_INFRA=share BAY_INHERIT_ARCHIVE=share BAY_INHERIT_SURVEY=share BAY_INHERIT_OUTPOSTS=skip BAY_INHERIT_DASHBOARDS=skip BAY_PORT_BRIDGE_8081=26605 BAY_PORT_LAUNCHPAD_6379=24903 BAY_PORT_PORTAL_8080=26604 BAY_PORT_RELAY_4000=22524 BAY_PORT_SOL_3000=21524
```

Exit code: 0.
