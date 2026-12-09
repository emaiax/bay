# bay exec

`bay exec [<branch> | <dock>] -- <command>` replaces the bay process with a command run in a worktree with its variables. Behavior: `docs/spec/commands.md`, section `bay exec`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

The variables reach the command:

```console
$ bay exec feat/warp-drive -- sh -c 'echo $COMPOSE_PROJECT_NAME $BAY_PORT_SOL_3000'
orbit-feat-warp-drive 21524
```

Exit code: 0.
