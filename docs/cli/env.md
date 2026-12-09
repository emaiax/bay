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
BAY_INHERIT_DB=share
BAY_INHERIT_INFRA=share
BAY_INHERIT_ARCHIVE=share
BAY_INHERIT_SURVEY=share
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
export BAY_NAME=feat-warp-drive BAY_DOCK=1 BAY_PROJECT=orbit-feat-warp-drive COMPOSE_PROJECT_NAME=orbit-feat-warp-drive BAY_HOST=feat-warp-drive.orbit.localhost BAY_MAIN=~/code/bay/scenario/orbit BAY_CONFIG_DIR=~/code/bay/scenario/orbit BAY_INHERIT_IDP_USERS=copy BAY_INHERIT_TOOL_VERSIONS=share BAY_INHERIT_DOTENV=copy BAY_INHERIT_PORTAL_LOCAL=copy BAY_INHERIT_DB_DATA=skip BAY_INHERIT_ARCHIVE_DATA=skip BAY_INHERIT_BUNDLE=share BAY_INHERIT_DB=share BAY_INHERIT_INFRA=share BAY_INHERIT_ARCHIVE=share BAY_INHERIT_SURVEY=share BAY_INHERIT_DASHBOARDS=skip BAY_PORT_BRIDGE_8081=26605 BAY_PORT_LAUNCHPAD_6379=24903 BAY_PORT_PORTAL_8080=26604 BAY_PORT_RELAY_4000=22524 BAY_PORT_SOL_3000=21524
```

Exit code: 0.

## Entry

The Cobra command `env` in `internal/cli` loads the `bay.Cargo` with the `cargo` method of `internal/cli/target.go` and prints `bay.Cargo.Vars` through `bay.Vars.Shown`, without the unset ones. No workflow, no step.

| Option     | Effect                                                                                                                |
| ---------- | --------------------------------------------------------------------------------------------------------------------- |
| `--export` | One line from `cli.envExport`, which also unsets the stale variables that `bay.Stale` finds in the environment of bay |

## How the variables are built

1. `bay.Cargo.Vars` reads the ports from `bay.Cargo.Compose`, the `docker compose config` of the worktree, when its directory exists. Otherwise `BAY_PORT_*` is missing.
2. `dock.Moved` shifts each port by the offset, through `dock.Override.Env`.
3. `dockEnv` of `internal/bay/cargo.go` builds `COMPOSE_PROJECT_NAME`, `BAY_*` and `BAY_INHERIT_*`.
4. `bay.child` adds, as unset, each `BAY_*` of the environment of bay that the worktree does not set, so a child process does not inherit a stale one.

```mermaid
flowchart LR
  dir{"the directory of the worktree exists?"}
  dir -->|"yes"| compose["bay.Cargo.Compose<br/>docker compose config of the worktree"]
  dir -->|"no"| noports["no BAY_PORT_*"]
  compose --> ports["dock.Moved<br/>BAY_PORT_*, each port moved by the offset"]
  ports --> vars["dockEnv<br/>COMPOSE_PROJECT_NAME, BAY_*, BAY_INHERIT_*"]
  noports --> vars
  vars --> child["bay.child<br/>each stale BAY_* of the environment, as unset"]
  child --> out(["cli.envLines<br/>bay env prints them, --export as one line"])
```


## Types

| Type                                                                                      | Used for                             |
| ----------------------------------------------------------------------------------------- | ------------------------------------ |
| `bay.Cargo`, `parser.Compose`                                                             | The Compose config and the variables |
| `dockEnv`, `bay.child`, `bay.Stale`, `dock.Override`, `bay.Dock.Project`, `bay.Dock.Host` | The variables and their names        |
| `cli.envLines`, `cli.envExport`                                                           | The lines and the export line        |
| `engine.Engine`                                                                           | `ComposeConfig`                      |
