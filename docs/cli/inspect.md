# bay inspect

`bay inspect [<branch> | <dock>]` prints the state of a docked worktree: its dock, offset, project, host, paths and base, then the mode of each item and where a shared item comes from. `--json` prints the state file as it is. On main, which has no state file, it prints what bay derives and the docks that share each item from it. Behavior: `docs/spec/commands.md`, section `bay inspect`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

Dock 1, with each item in the mode of the config:

```console
$ bay inspect feat/warp-drive
branch     feat/warp-drive
dock       1
offset     8524
project    orbit-feat-warp-drive
host       feat-warp-drive.orbit.localhost
path       ~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
base       1772dd0db33ffc8c4dd2302f192cc85c45e5e10f
state      ~/code/bay/scenario/orbit/.git/worktrees/orbit-feat-warp-drive/bay

ITEM             MODE     FROM
idp-users        copy
tool-versions    share    main
dotenv           copy
portal-local     copy
db_data          skip
archive_data     skip
bundle           share    main
api              fresh
workers          fresh
queue            fresh
front            fresh
db               share    main
infra            share    main
archive          share    main
survey           share    main
outposts         skip
dashboards       skip
```

Exit code: 0. `base` is the commit of `origin/develop` when the worktree was docked: orbit makes a new one on each `just orbit-reset`, so it changes from run to run. The items in mode `share` come from main: a dock that shares from another names that dock in `FROM`.

The state file itself, for `jq`:

```console
$ bay inspect feat/warp-drive --json
{
  "branch": "feat/warp-drive",
  "dock": 1,
  "offset": 8524,
  "modes": {
    "idp-users": "copy",
    "tool-versions": "share",
    "dotenv": "copy",
    "portal-local": "copy",
    "db_data": "skip",
    "archive_data": "skip",
    "bundle": "share",
    "api": "fresh",
    "workers": "fresh",
    "queue": "fresh",
    "front": "fresh",
    "db": "share",
    "infra": "share",
    "archive": "share",
    "survey": "share",
    "outposts": "skip",
    "dashboards": "skip"
  },
  "base": "1772dd0db33ffc8c4dd2302f192cc85c45e5e10f",
  "owns": {
    "worktree": true,
    "branch": true
  }
}
```

Exit code: 0.

Main has no state file. `bay inspect 0`, or the branch of main, prints what bay derives for it, then the items that docks share from it:

```console
$ bay inspect 0
branch     develop
dock       0 (main)
offset     none
project    orbit
host       orbit.localhost
path       ~/code/bay/scenario/orbit
base       -
state      -

ITEM             SHARED WITH
tool-versions    feat/warp-drive
bundle           feat/warp-drive
db               feat/warp-drive
infra            feat/warp-drive
archive          feat/warp-drive
survey           feat/warp-drive
```

Exit code: 0. A dock that shares an item from another dock is left out: that item comes from the other dock. `--json` prints its branch, dock, project, host and path as one object, with `shared` by item, its keys sorted.
