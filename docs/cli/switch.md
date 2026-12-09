# bay switch

`bay switch [<branch> | <dock>] [--all]` prints the path of a worktree, for the function of `bay shell-init` to `cd` into. With no argument on a terminal, it picks the worktree from a menu. Behavior: `docs/spec/commands.md`, sections `bay switch` and `bay shell-init`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

By branch, after `bay dock feat/warp-drive`:

```console
$ bay switch feat/warp-drive
~/code/bay/scenario/orbit/.worktrees/orbit-feat-warp-drive
```

Exit code: 0. Dock `0` is main:

```console
$ bay switch 0
~/code/bay/scenario/orbit
```

Exit code: 0. A worktree that git made, which bay has no state file for, by its branch:

```console
$ bay switch feat/sketch
~/code/bay/scenario/orbit/.worktrees/sketch
```

Exit code: 0. Each line is only the path: the function of `bay shell-init` reads it and changes to it. The menu of `bay switch` with no argument needs a terminal, so the recorder does not run it.
