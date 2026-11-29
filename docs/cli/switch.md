# bay switch

`bay switch [<branch> | <dock>] [--all]` prints the path of a checkout, for the function of `bay shell-init` to `cd` into. With no argument on a terminal, it picks the checkout from a menu. Behavior: `docs/spec/commands.md`, sections `bay switch` and `bay shell-init`.

## How it runs

1. `cli.Run` reads the line and runs `runSwitch` of `internal/cli/switch.go`. It runs no workflow and loads no config: it finds the repo of the current directory with `worktree.FindRepo` and reads its checkouts with `worktree.Checkouts`, which read git and the state files.
2. With a branch, `BAY_NAME` or dock, `Checkouts.Find` gives the checkout, as for every other command. A branch with no state file, which the other commands have no use for, falls back to the undocked worktrees of `Checkouts.All`.
3. With no argument and stdin a terminal, `switchChoices` builds the menu: main and the docked worktrees by dock, then with `--all` the undocked ones by branch, as `bay ls` sorts them. `huh` draws it on stderr, with the cursor on the checkout of the current directory.
4. The path goes to stdout, alone on its line. When stdout is a terminal, no function reads it, so a hint follows on stderr.

## How it fails

| Situation                                | Exit | Message                                                                  |
| ---------------------------------------- | ---- | ------------------------------------------------------------------------ |
| No argument and stdin is not a terminal  | 2    | `bay switch needs a branch or a dock when stdin is not a terminal`       |
| A branch or dock with no checkout        | 1    | `no worktree for "<branch>". Run bay ls`                                 |
| A dock and a worktree that differ        | 2    | the message of every command, `docs/spec/commands.md`                    |
| Ctrl-C in the menu                       | 130  | `switch: no answer`, and nothing on stdout, so the function does not cd  |
| Outside a git repo                       | 1    | the error of git                                                         |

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
