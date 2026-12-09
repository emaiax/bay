# bay inspect

`bay inspect [<branch> | <dock>]` prints the state of a docked worktree: its dock, offset, project, host, paths and base, then the mode of each item and where a shared item comes from. `--json` prints the state file as it is. Behavior: `docs/spec/commands.md`, section `bay inspect`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

Dock 1, with each item in the mode of the config:

```console
$ bay inspect feat/warp-drive
branch     feat/warp-drive
dock       1
offset     18524
project    orbit-feat-warp-drive
host       feat-warp-drive.orbit.localhost
path       ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
base       d0ed7ce3b1a9c64f2e8b5a7c0d4e19f3a6b2c851
state      ~/code/bay/scenario/orbit/.git/worktrees/orbit-feat-warp-drive/bay

ITEM             MODE     FROM
idp-users        copy
tool-versions    share    main
dotenv           copy
portal-local     copy
db_data          skip
archive_data     skip
bundle           share    main
db               share    main
infra            share    main
archive          share    main
survey           share    main
dashboards       skip
```

Exit code: 0. `base` is the commit of `origin/develop` when the worktree was docked: orbit makes a new one on each `just orbit-reset`, so it changes from run to run. The items in mode `share` come from main: a dock that shares from another names that dock in `FROM`.

The state file itself, for `jq`:

```console
$ bay inspect feat/warp-drive --json
{
  "branch": "feat/warp-drive",
  "dock": 1,
  "offset": 18524,
  "modes": {
    "idp-users": "copy",
    "tool-versions": "share",
    "dotenv": "copy",
    "portal-local": "copy",
    "db_data": "skip",
    "archive_data": "skip",
    "bundle": "share",
    "db": "share",
    "infra": "share",
    "archive": "share",
    "survey": "share",
    "dashboards": "skip"
  },
  "base": "d0ed7ce3b1a9c64f2e8b5a7c0d4e19f3a6b2c851"
}
```

Exit code: 0.
