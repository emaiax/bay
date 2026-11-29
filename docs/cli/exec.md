# bay exec

`bay exec [<branch> | <dock>] -- <command>` replaces the bay process with a command run in a checkout with its variables. Behavior: `docs/spec/commands.md`, section `bay exec`.

## Example with orbit

The sandbox of `docs/cli/README.md`, section "The orbit examples".

The variables reach the command:

```console
$ bay exec feat/warp-drive -- sh -c 'echo $COMPOSE_PROJECT_NAME $BAY_PORT_SOL_3000'
orbit-feat-warp-drive 21524
```

Exit code: 0.

## Entry

No workflow, no step.

1. `internal/cli` splits `argv` at `--` before Cobra parses it, since Cobra drops `--`. No `--` is `exec needs -- before the command`, nothing after it is `exec needs a command after --`: both a `config.Error`, exit 2.
2. The Cobra command `exec` in `internal/cli` builds the `bay.Stack` with the `stack` method of `internal/cli/target.go`, from the branch.
3. `syscall.Exec` replaces the process with the command, with `bay.Stack.Environ` of `bay.Stack.Vars` as its environment and `bay.Stack.Path` as its directory. A file with no `#!` line runs with `/bin/sh`. A command that cannot start becomes a `bay.Error`, `<command>: <reason>`, exit 1.

```mermaid
flowchart LR
  argv(["bay exec feat/warp-drive -- bin/rails console"]) --> split{"the -- split of internal/cli<br/>a -- with a command after it?"}
  split -->|"no"| usage(["config.Error, exit 2"])
  split -->|"yes"| stack["stack of internal/cli<br/>bay.Workspace.Stack(feat/warp-drive)"]
  stack --> exec["syscall.Exec(bin/rails console, bay.Stack.Vars)<br/>in the path of the checkout"]
  exec -->|"cannot start"| err(["bay.Error, exit 1"])
  exec -->|"starts"| replaced(["the command replaces bay"])
```


The variables are those of `bay env`, built as `env.md` describes.

## Types

| Type                    | Used for                   |
| ----------------------- | -------------------------- |
| `internal/cli`          | The split at `--`          |
| `bay.Stack`             | The variables and the path |
| The classes of `env.md` | The variables              |
