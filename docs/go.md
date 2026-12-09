# Go and Cobra guide

This guide decides how the Go code of `bay` is written: layout, rules and commands. Read it before you change `cmd/`, `internal/` or `schema/`. `docs/spec/` decides behavior and wins over this guide. The code wins over both: fix the guide in the same PR. The Go code does not exist yet, so this guide is the target every PR builds to.

## Commands

Every `just` recipe runs in a dev container of its own, through plain `docker compose -p bay run --rm` (`bay-<dir>` in a worktree under `.worktrees/`), and Compose removes the container when the command exits. Run `just setup` once first, to build the image and fill the `go` volume of the checkout.

| Task                | Command                                          | Expected                                                  |
| ------------------- | ------------------------------------------------ | --------------------------------------------------------- |
| Check the host      | `just doctor`                                    | `doctor: ready. Next: just setup`                         |
| Set up the checkout | `just setup`                                     | the image builds and the modules download, exit 0         |
| Whole suite         | `just test`                                      | one `ok` line per package, no `FAIL`                      |
| One package         | `just test ./internal/config/...`                | `ok` and `github.com/emaiax/bay/internal/config` |
| One test            | `just test -run '^TestLoad$' ./internal/config/` | `ok` and `github.com/emaiax/bay/internal/config` |
| Lint                | `just lint`                                      | `0 issues.`                                               |
| Lint with fixes     | `just lint --fix`                                | the remaining issues, or `0 issues.`                      |
| PR gate             | `just check`                                     | `just test` then `just lint`, both pass, exit 0           |
| Run the CLI         | `just shell`, then `go run ./cmd/bay help`       | the list of commands, exit 0                              |

`just check` must pass before a PR: it is `just test` plus `just lint`, the same two the review runs.

Go comes from the `golang` image of `scenario/bay/Dockerfile` and the `go` directive of `go.mod`, golangci-lint from the same Dockerfile, the dependencies from `go.mod` and `go.sum`. Never write a version number of a dependency in this guide: it goes stale the day `go.mod` changes. The language level is the one exception, because the code relies on it: Go 1.27.

## Stack

- `go.mod` declares `module github.com/emaiax/bay`. Every import of this repo starts with that path.
- The standard library first: `os/exec`, `encoding/json`, `path/filepath`, `io/fs`, `hash/crc32`, `net`, `syscall`, `runtime/debug`, `errors`, `slices` and `maps` cover most needs.
- Runtime dependencies: `spf13/cobra` parses commands and flags and prints help. `charmbracelet/huh` draws the questions on a terminal. `go.yaml.in/yaml/v3` parses `.bay.yaml`: it is the import path the YAML organization maintains ([yaml/go-yaml](https://github.com/yaml/go-yaml)), and `gopkg.in/yaml.v3` is archived ([go-yaml/yaml](https://github.com/go-yaml/yaml)). `bmatcuk/doublestar/v4` resolves the globs of `cargo.files` as `Dir.glob` does, with `**` and braces, which `path/filepath.Glob` lacks. `golang.org/x/sys/unix` gives the names of signals and the real cwd, which `syscall` lacks. `golang.org/x/term` checks whether a file descriptor is a terminal (`term.IsTerminal`) and reads its size (`term.GetSize`).
- Test-only: a JSON Schema validator for `internal/config/contract_test.go`, which checks `schema/v1/config.json` against `config.Load`. The PR that adds the test names the library. `bay` never reads the schema at run time.
- Add a dependency only when the standard library would need more than a page of code. Name the module and the reason in the PR.

## What each package is for

Each package has one intent, and a new type goes where its intent fits. This map is the target. "Files and types" lists what each package holds, and "Moves still pending" names each place where the code differs: the commit that makes a move removes its line.

| Package                 | Intent                                                                                                                             | Rule                                                                           |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
| `cmd/bay`               | The process: reads the environment, the streams and the revision, calls `cli.Run`, exits with its code                             | The only code that calls `os.Exit` or reads `os.Getenv`, `os.Stdout` and kin   |
| `internal/cli`          | Talks to the person: the Cobra commands, the `huh` questions, the tables and URLs a command prints, the exit codes, and `bay exec` | Decides nothing: it asks and formats                                           |
| `internal/pipeline`     | `Step[T]` and `Pipeline[T]`: the order of steps, `--dry-run`, `Done:` tracking, trace and `.bay.env`                               | Standard library only: it knows no rule of bay                                 |
| `internal/bay/workflow` | The order of the steps of each command                                                                                             | Pipelines only, no logic                                                       |
| `internal/bay/step`     | One step: reads the state, calls the domain, writes the state, logs, and says what it would do under `--dry-run`                   | Thin: a rule of bay lives in the domain, never in the step                     |
| `internal/bay`          | The records of what a command touches, `Workspace` and `Stack`, and `bay.Error`                                                    | A process or a socket only through `engine`, `worktree.Git` and `compose.Free` |
| `internal/config`       | `.bay.yaml`: parse it, validate it, and build the `config.Config` record                                                           | One `config.Load`, no pipeline                                                 |
| `internal/cargo`        | What a worktree inherits from main, the rules of its modes, and the `bash` of `before` and `after`                                 | No socket; a process only through `cargo.Shell`                                |
| `internal/compose`      | What bay reads from and writes to the Compose files, the published ports, the dock of a worktree, and the port check of the host   | No process: an engine runs Compose                                             |
| `internal/worktree`     | Git: the repo, its checkouts, their state files, the `BAY_*` variables, and the names of projects, hosts and networks              | A process only through `worktree.Git`                                          |
| `internal/engine`       | The container tool that `engine:` picks, swappable behind `engine.Engine`                                                          | The only code that runs `docker` or `podman`                                   |
| `schema/v1`             | `config.json`, the JSON Schema of `.bay.yaml` for editors                                                                          | `bay` never reads it; contract tests keep it in step with `config.Load`        |

A tool goes in `internal/engine` when the config can swap it, and beside the domain that uses it when it cannot: `worktree.Git`, `cargo.Shell`, `compose.Free`.

Imports point down this list, never up: `cmd/bay` imports `internal/cli`, which imports `workflow`, `step`, `bay` and the domain packages. `step` and `workflow` import `pipeline`. A domain package (`config`, `cargo`, `compose`, `worktree`, `engine`) never imports `internal/bay`, `internal/cli` or `internal/pipeline`. Go refuses an import cycle at build time, so a type that two levels need goes in the lower one.

### Moves still pending

None. A move found later gets its line here.

## Files and types

- One package per directory. One file per type or concern, named after it in snake_case: `step.CargoBringFiles` lives in `internal/bay/step/cargo_bring_files.go`, its tests in `cargo_bring_files_test.go` beside it.
- Each file belongs to one package. A new type goes in the package it serves:

| Package                 | Holds                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/bay`               | `main.go`: builds `cli.Deps` from the process, calls `signal.Notify` for `SIGPIPE`, runs `cli.Run`, and passes its code to `os.Exit`. `var revision`, set by `-ldflags "-X main.revision=<short-sha>"`                                                                                                                                                                                                                                                                                                                                                                                              |
| `internal/cli`          | One `*cobra.Command` per bay command, built from its row of `specs()` and added to the root. `cli.Run` (exit codes, `--`, `--help`), `cli.Deps`, `cli.Usage`, `target.go` (the `Workspace` and `Stack` of a command), the prompts (`cli.Question` for an ask item, `cli.Confirm` for a yes or no question, yes by default), `cli.Answers` (the mode of each item, from `--inherit` or `cli.Question`), `cli.Log`, `cli.EnvLines`, `cli.Table`, `cli.CheckoutTable`, `cli.ContainerTable`, `cli.URLs` and the report of `bay dock`, `bay run` and `bay start`, and `bay exec` through `syscall.Exec` |
| `internal/pipeline`     | `pipeline.Step[T]`, `pipeline.Mutating[T]`, `pipeline.ReadOnly`, `pipeline.Pipeline[T]`, `pipeline.Shared` and `pipeline.Debug`                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `internal/bay/workflow` | `workflow.<Ns><Name>`, one pipeline per workflow: `workflow.BaysDock`, `workflow.BaysRun`, `workflow.WorktreePrepare`, and `workflow.BaysCleanupHint`, which wraps `BaysDock` and `BaysRun`. `docs/bay.md` lists what each one runs                                                                                                                                                                                                                                                                                                                                                                 |
| `internal/bay/step`     | `step.<Ns><Name>`, one type per step: `step.WorktreeCreate`, `step.NetworkCreate`, `step.CargoBringFiles`. `docs/bay.md` lists every step and where it runs                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `internal/bay`          | `bay.Workspace`: what one command works with and no checkout changes (repo, config, engine, env, log, out, the Compose files of main), built once per command by `cli`. `bay.Stack`: the Compose stack of one checkout, and the project, network and variables that follow. `bay.State`, the state `T` every workflow and step of a command shares: the `Workspace`, the `Stack`, the options such as `DryRun` and `Force`, and what the steps decide. `bay.Logger`, the interface `cli.Log` satisfies. `bay.Error`                                                                                 |
| `internal/config`       | `.bay.yaml`, with no terminal I/O: `config.Locate` finds it, `config.For(root, home)` locates and loads it, `config.Load` parses it with `config.Parse`, checks it with `config.Validate`, returning every problem at once as one `config.Error`, and builds it with `config.Build`. `config.Config` is the record, with `Cargo`, a `config.Manifest` of every cargo                                                                                                                                                                                                                                |
| `internal/cargo`        | One kind per list of the config: `cargo.FileCargo`, `cargo.VolumeCargo`, `cargo.ServiceCargo`, each with the modes and names it accepts. `cargo.Kinds` gives them in config order. `cargo.Item` is one entry of a list, with its `cargo.Kind`. `cargo.PathProblem` and `cargo.CleanPath` check and clean a name of `files`, `cargo.Files` resolves it in main, `cargo.Render` rewrites a dotenv file. `cargo.Shell` runs the `before` and `after` commands from the checkout root and expands one value of `vars`                                                                                   |
| `internal/compose`      | The parsed `docker compose config`, `compose.Override` with `compose.Plan`, `compose.Ports` (the published ports moved by an offset), `compose.Files` (the Compose file of a checkout and the name of its override), the dock of a worktree (`compose.DockByStep`, `compose.DockByHash` with `crc32.ChecksumIEEE`, `compose.DockOffset`, `compose.DockLabel`), and `compose.Free`, the only code that opens a socket: it binds a port with `SO_REUSEADDR` through `net.ListenConfig`, as Docker would                                                                                               |
| `internal/worktree`     | `worktree.Repo`, the git operations bay runs on the whole repo, each by name, so no step builds a git command. `worktree.Checkout` (main or a worktree, with `Head`, `Changes`, `Unpushed`, `Ignored`, `MergedInto` and its `State`), `worktree.Checkouts`, `worktree.State` (the JSON at `$(git rev-parse --absolute-git-dir)/bay`, with the legacy `slot` fallback), `worktree.Env`, the names of `worktree.Name`, `worktree.Project`, `worktree.Network` and `worktree.Host`, and `worktree.Git`, the only code that runs `git`                                                                  |
| `internal/engine`       | `engine.Engine`, the interface of every call the rest of `bay` makes, by group: compose, containers, volumes, networks. `engine.Docker`, the only code that runs `docker`, one file per group. `engine.Podman`, a stub whose every method returns an error. A new call goes into `engine.Engine` first                                                                                                                                                                                                                                                                                              |
| test helpers            | `internal/engine/enginetest`: `enginetest.Fake`, an `engine.Engine` that records each call. `internal/worktree/worktreetest`: builds a real git repo and its worktrees in `t.TempDir()`                                                                                                                                                                                                                                                                                                                                                                                                             |

- Name a value after its role, never after a package it would hide: `cfg`, not `config`; `eng`, not `engine`. A local `config` hides the package for the rest of the function.
- A step type does one piece of `docs/spec/` or one change: each step of `workflow.WorktreePrepare` makes one check or choice of `bay dock`, each mutating step brings up or takes down one resource.
- A mutating step names the change it makes, resource first, verb after: `step.NetworkCreate`, `step.CargoBringFiles`. A resource bay creates and removes gets one step for each, never one type with two directions. `Label()` returns the type name split at each capital and lowercased, `worktree create` for `step.WorktreeCreate`: a test in `internal/bay/step` checks every label against its type name.

| You need                                    | Use                                                    | Example                                               |
| ------------------------------------------- | ------------------------------------------------------ | ----------------------------------------------------- |
| Pure functions with no state                | package functions                                      | `compose.DockByHash`, `worktree.Project`              |
| State, or collaborators passed in           | a struct built by `New<Type>` with its collaborators   | `engine.NewDocker(log)`, `cli.NewLog(out, err)`       |
| A record with named fields                  | a struct                                               | `worktree.Checkout`                                   |
| A record that must not change once built    | a struct built once, passed by value, with no setter   | `config.Config`, `bay.Stack`, `compose.Plan`          |
| A finder or constructor that reads the disk | a function that returns `(T, error)`                   | `worktree.FindRepo(dir)`, `config.Locate(root, home)` |
| A collaborator a test swaps                 | an interface, declared by the package that consumes it | `engine.Engine`, `bay.Logger`                         |

## Go 1.27 conventions

- `gofmt` and `goimports` decide the layout. `just lint --fix` applies both.
- Generics for the pipeline only: `Step[T]` and `Pipeline[T]` keep the state typed. A domain type stays concrete.
- `slices`, `maps` and `strings` over hand-written loops for sorting, lookup and joining. `for i := range n` over a counted loop. `min` and `max` are builtins.
- Every function that runs a process takes a `context.Context` first, so Ctrl-C reaches `docker` and `git`.
- Return `error` last. Wrap with `fmt.Errorf("...: %w", err)` so `errors.As` still finds the type underneath.
- In tests: `t.TempDir()`, `t.Setenv`, `t.Chdir` and `t.Context()`. A test that calls `t.Setenv` or `t.Chdir` cannot call `t.Parallel()`: Go panics.

## Dependencies come in as fields

Every type that touches the outside world takes it from its constructor or its struct: the engine, the log, the env, `out`, `err`, `in`, `home`, `cwd`. Tests pass a fake, a `bytes.Buffer` or a `strings.Reader`. `cmd/bay/main.go` passes the real thing through `cli.Deps`.

- Read `os.Getenv`, `os.Environ`, `os.Stdout`, `os.Stderr`, `os.Stdin`, `os.Getwd` or `os.UserHomeDir` only in `cmd/bay/main.go`: a test can pass a field, not undo a read in a function body. `main` takes the cwd from `unix.Getwd`, the real path with symlinks resolved, since `os.Getwd` returns `$PWD`. `forbidigo` in `.golangci.yml` rejects them in every other package.
- No package-level variables for state. Two runs in one process must not see each other: a test in `internal/cli` runs `bay env` twice through `cli.Run` with the same `cli.Deps` and checks each gets its own variables. `main.revision` is the one package variable: the linker sets it, and `main` only reads it.
- Five or more collaborators become one struct, passed as one argument: otherwise every caller repeats the five, and a sixth touches every call site and test. Count only the outside world: `repo` and `config` are the data the type works on. Name the struct after what it carries, never `Config`, which is the record of `.bay.yaml`.

  Bad: `NewNetwork(repo, cfg, eng, log, out, env, act)`
  Good: `bay.Workspace{Repo: repo, Config: cfg, Engine: eng, Env: env, Log: log, Out: out}`, one value every step reads from `bay.State`

## Running outside tools

- Run a command through `exec.CommandContext` with one argument per word, never through `sh -c` with a built string: a branch named `feat/x; rm -rf ~` must stay one argument.

  Bad: `exec.Command("sh", "-c", "git -C "+path+" log "+ref)`
  Good: `worktree.NewGit(path).Capture(ctx, "log", ref)`

- `cargo.Shell` runs the `before` and `after` commands of `.bay.yaml` through `bash -c` on purpose: the text is the user's. It passes the `BAY_*` variables through `cmd.Env`, never formatted into the command.
- Each tool has one wrapper that turns `exec.ErrNotFound` into `<tool> not found in PATH`: `worktree.Git`, `cargo.Shell`, `engine.Docker`. Add a call to the wrapper, never a second `exec.Command` call site.
- A failed command returns an `error` that carries its stderr. Never return `false` or a zero value alone for a failure the caller must handle: the caller forgets to check.
- `syscall.Exec` is only for `bay exec`, in `internal/cli`, which replaces the process on purpose. It takes no directory and no `PATH` lookup: `cli` finds the command with its own `lookPath`, which follows execvp (`access(X_OK)`, a name with a slash is a path), and `cli.Deps.Exec` changes to the checkout root first. A single string runs as `Kernel.exec` runs it, through `sh` when it needs a shell, and a file with no `#!` line runs with `sh`. It returns only when the command cannot start, as `<command>: <error>`. `cli.Deps` carries it as a function, so a test records the call instead of replacing the test binary.

## The step and pipeline contract

`pipeline.Step[T]` is one step over the state `T` of a command:

```go
type Step[T any] interface {
	Label() string
	Run(ctx context.Context, state *T) error
}

// A step with a side effect implements Mutating: DryRun prints what Run would do and changes nothing.
type Mutating[T any] interface {
	Step[T]
	DryRun(ctx context.Context, state *T) error
}
```

A step is one of two kinds, and says which:

| Kind      | Declares                                  | Under `--dry-run`  | Counts in `Done:`      |
| --------- | ----------------------------------------- | ------------------ | ---------------------- |
| Read-only | embeds `pipeline.ReadOnly`                | runs `Run`         | never                  |
| Mutating  | implements `DryRun` (`pipeline.Mutating`) | runs `DryRun` only | once `Run` returns nil |

The state of every command embeds `pipeline.Shared`, which holds `DryRun`, the `Done` list and the `Debug` func of the trace. `pipeline.Pipeline[T]` runs its steps in order and stops at the first error. It is itself a `Step[T]`, so a workflow runs another workflow as one of its steps with the same state. Under `--dry-run` a step that is neither kind, or both, returns an error before it runs: a forgotten `DryRun` stops the command instead of making the change. Go satisfies interfaces implicitly, so without the `ReadOnly` mark a mutating step that forgets `DryRun` would look read-only and run for real. Never embed `pipeline.ReadOnly` to skip writing `DryRun`: the mark says the step has no side effect.

```go
type CargoDropVolumes struct{}

func (CargoDropVolumes) Label() string { return "cargo drop volumes" }

func (s CargoDropVolumes) Run(ctx context.Context, st *bay.State) error {
	for _, volume := range st.DropVolumes {
		if err := st.Workspace.Engine.RemoveVolume(ctx, volume); err != nil {
			return err
		}
	}
	st.Say(s, "drop "+bay.Counted(len(st.DropVolumes), "volume")+" of the dock")
	return nil
}

func (CargoDropVolumes) DryRun(_ context.Context, st *bay.State) error {
	for _, volume := range st.DropVolumes {
		st.Plan("would remove volume " + volume)
	}
	return nil
}
```

- `Say` logs what the step did under its label, `[network create] <network>`. A step whose engine calls name each item, as `network connect` names each service, logs only a summary with `Say`: the tree prints a line per call. Any other step that acted on several items passes them to `List` as a slice, never joined into one string, with a func that builds its line: `List(s, "services", names, func(what string) string { return "connected " + what + " to " + network })` prints `connected terra to <network>` for one, and `connected 2 services to <network>` with a line per name for more, so the log decides the layout. A step with nothing to do logs `[<label>] skip: <reason>` in both modes. A step with nothing to do because the config has none of it, such as a hook, calls `Idle` instead, which the tree shows only under `--verbose`. Wrap a count in `bay.Count` and the name of a resource in `bay.Name`: the tree paints them bold and cyan, and every other output prints them bare.
- What both modes compute or check goes in an unexported function that `Run` and `DryRun` both call, such as the name check of `step.CargoCopyVolumes`. A check that runs only in `Run` lets `--dry-run` pass where the real run fails.
- A check that reads what an earlier step wrote, like `step.WorktreeCheckOverride`, implements `DryRun` that returns nil: under `--dry-run` there is nothing to read.
- The `DryRun` line names the same change `Run` makes. A plan line the real run does not match is a bug.

### Done tracking

The pipeline keeps one `Done` list per command, shared by nested pipelines. After a mutating step's `Run` returns nil outside `--dry-run`, it appends the step's label. When a step fails, the pipeline wraps the error once, at that step, as `fmt.Errorf("%w\nDone: %s", err, strings.Join(done, ", "))`: the type underneath survives for the exit code, and the message names what already changed. An empty list adds nothing. Under `--dry-run` the list stays empty.

### No automatic rollback

No step undoes another, and `pipeline` has no rollback hook. A failure keeps what exists, so the person can see what went wrong, and prints how to remove it. Do not add a rollback to a step: a half-removed worktree hides the cause of the failure.

`workflow.BaysCleanupHint` wraps `workflow.BaysDock` and `workflow.BaysRun`. Once the worktree exists, an error gets one more line, `The worktree stays for diagnosis. Run bay undock <branch> --remove-worktree --force`, or `bay undock <branch>` for an adopted worktree once `step.WorktreeCreate` wrote its state file. It adds the line once, even when `BaysDock` runs inside `BaysRun`, and keeps the error type. It is the `Around` func of those pipelines, which runs their steps and may change the error they return.

### Trace and .bay.env

`pipeline.Pipeline[T]` logs at debug, through the `Debug` func of `pipeline.Shared`, when each step and pipeline starts, ends or fails: `start action worktree create`, `end action worktree create (12ms)`, `fail action worktree create: <first line of the error>`, and `workflow bays dock` for a pipeline. These strings are output that `.bay.env` and scripts read: keep the `action` and `workflow` words even where the Go type is a step or a pipeline.

`pipeline.Debug` writes `.bay.env` with `--debug`, at the end of the command, failed or not, in the root of the checkout of `cwd`, and adds `/.bay.env` to `.git/info/exclude`. It holds `BAY_DEBUG_COMMAND`, `BAY_DEBUG_EXIT`, `BAY_DEBUG_ERROR`, `BAY_DEBUG_AT`, one `BAY_CONTEXT_<KEY>` per field of the state, keyed by the snake_case of the field, and the variables of `bay env`, or `BAY_DEBUG_VARS_ERROR`. `docs/spec/runtime.md` decides the format. `cli.Run` creates one `pipeline.Debug` per command and hands it the checkout root: no package variable holds the last state.

## Errors and exit codes

| Situation                                                                                                           | Return                                                                    | Exit |
| ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ---- |
| Unknown command, unknown flag, wrong number of arguments, `--` outside `exec`                                       | a usage error from `cli`, wrapping what Cobra returned                    | 2    |
| Invalid config, invalid `--inherit` or `--inherits` value, a config item that names something Compose does not have | `config.Error`                                                            | 2    |
| Anything else that stops the command                                                                                | `bay.Error`, or a wrapped error from a domain package                     | 1    |
| Ctrl-C during a command or a prompt                                                                                 | `context.Canceled` or `abortedError`                                      | 130  |
| A write to a closed stdout                                                                                          | the write returns `EPIPE`, because `main` called `signal.Notify(SIGPIPE)` | 1    |

- `cli.Run` alone maps an error to its code: Ctrl-C gives 130, usage and `config.Error` give 2, any other error 1, nil 0. Only `main` calls `os.Exit`. A `RunE` returns its error and never exits.
- `config.Error` and `bay.Error` are distinct types, and neither wraps the other: an `errors.As` for one misses the other. Check each by name with `errors.As`, never with `==` or a type switch on the bare value: `Done:` and the cleanup hint wrap it.
- A domain package cannot import `internal/bay`, so it returns a wrapped error with the message bay prints, which exits 1. `internal/bay`, `step`, `workflow` and `cli` return `bay.Error`.
- `config.Validate` collects every problem before it returns, as one `config.Error` with one line each, and keeps its cross-field rules and moved-key hints. Decode with `yaml.Node` and report unknown keys from the validator: `KnownFields(true)` stops at the first one.
- Never discard an error: no `_ = f()`, no unchecked return. `errcheck` enforces it. Never `recover()` from a panic: it hides the bug the next reader needs to see.
- Without `signal.Notify` for `SIGPIPE`, Go kills the process on a write to a closed stdout before `cli.Run` picks a code ([os/signal](https://pkg.go.dev/os/signal#hdr-SIGPIPE)). bay exits 1 there: the output is cut short, so it is a failure.
- Every message says what failed and what to do next, in one line when it fits. `errors.New` and `fmt.Errorf` follow `ST1005` (lowercase, no trailing punctuation); user-facing sentences that start with a capital or end with a period use `bay.Error`.

  Bad: `errors.New("invalid state")`
  Good: `fmt.Sprintf("%s exists. Run bay undock %s --remove-worktree, or pick another branch", path, branch)`

- Check everything a command needs before its first change. `workflow.WorktreePrepare` runs before `git worktree add`, so a failed check leaves nothing behind. A failure after the first change keeps what exists and prints how to remove it.

## Cobra

`internal/cli` builds the root `*cobra.Command` and one subcommand per bay command. `cli.Run(ctx, argv, deps)` runs it and returns the exit code. Cobra writes to `deps.Out` and `deps.Err` through `SetOut` and `SetErr`, never to `os.Stdout`.

- Declare each command as one row of `specs()` in `internal/cli/commands.go`: its name, its usage, which `bay help` prints and so names every argument (`undock [BRANCH | DOCK]`), its description, its number of arguments, its options, its run function and, for a command over the engine, `group: engineCommands`. `cli` builds one `*cobra.Command` per row, in the order of `specs()`, which is the order `bay help` lists each group in.
- Keep these settings:

| Setting                                                        | Why                                                                                                                                                                               |
| -------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `SilenceErrors` and `SilenceUsage` on the root                 | `cli.Run` prints `bay: <message>` once and picks the exit code                                                                                                                    |
| `cobra.EnablePrefixMatching` stays false, `DisableSuggestions` | Only the exact name runs a command. An unknown one gets bay's message and the `Did you mean?` line of `cli`, never Cobra's                                                        |
| `SetFlagErrorFunc` and each `Args` return a usage error        | A usage error exits 2 by type, never by matching Cobra's text                                                                                                                     |
| `CompletionOptions.HiddenDefaultCmd`                           | Cobra adds `completion` for the shells, and `cli` sends it and `__complete` to Cobra with every command. `bay help` lists only the 17 commands of `specs()` that are not `hidden` |
| `--version` defined by `cli`, not through `Command.Version`    | `Command.Version` also adds `-v`, which bay does not accept                                                                                                                       |
| Help and usage text set by `cli`                               | `bay help` and `bay <command> --help` print the layout that `docs/cli/` records                                                                                                   |
| `--` split off by `cli.Run` before Cobra parses                | `exec a -- sh` and `exec -- a sh` must differ; any other command rejects `--`                                                                                                     |

- Completion reads git and the config only, never the engine or the network, through `completeArgs` and `completeModes` of `internal/cli/completion.go`. The `arg` of each spec says what its arguments complete: `argCheckout` the checkouts, `argBranch` the branches of the repo, `argCommand` the commands. Each switch completes one form, `--X`, or `--skip-X` for an option with `defaultOn`, or the forms its `forms` names, as `--wait` and `--no-wait`, whose default follows the config: the others are `Hidden`, which only completion reads.
- Unknown flags stay errors: never set `FParseErrWhitelist.UnknownFlags`. Without it, a typo like `--exprot` is ignored and the command runs.
- A flag that takes a value several times appends each value as given, never through `StringSliceVar`: the slice form splits on commas, so `--inherit a=b,c` would become two values. `--inherits` splits its values itself, in `cli.NewAnswers`, where an empty part gets its own error.
- A boolean option takes a `true` or `false` word right after it as its value: `bay prune --yes false` asks. `docs/spec/commands.md` lists the words.
- A command does not grow a flag that skips part of its work: add a command that runs the other workflow, as `bay dock` leaves the containers down and `bay run` starts them.
- `bay` with no arguments prints the help to stderr and exits 2.
- `bay version` and `bay --version` print `<release>+<short-sha>`, through `cli.Version`. The release comes from `main.version`, set with `-ldflags "-X main.version=v0.1.0"`, else from the `Main.Version` of `debug.ReadBuildInfo()` when it names a tag (a `go install ...@v0.1.0`), else `v0.0.0`. The sha comes from `main.revision`, set with `-ldflags "-X main.revision=$(git rev-parse --short HEAD)"`, else from the `vcs.revision` of `debug.ReadBuildInfo()`, cut to the short form. Without a sha, bay prints the release alone.

## Output and prompts

- Every message about the work goes through `cli.Log`, at the level of `verbosity`, `--verbose`, `--debug` or `--quiet`. The output a command exists for, such as the lines of `bay env` or the table of `bay ls`, goes straight to `out`, so `--quiet` never hides it. The plan lines of `--dry-run` go to `out` too.
- Output that does not go to a terminal is plain text with no ANSI code. `docs/cli/` and `just orbit-smoke` check it.
- A stream gets color only when it is a terminal and `NO_COLOR` is empty. `cli.Log` writes the ANSI codes itself: no color library. `docs/spec/runtime.md` names the colors.
- `huh` asks only when stdin is a terminal. With `--yes`, `--inherit` for that item, or no terminal, each question takes its default without asking, so scripts and `just orbit-smoke` never hang. The form reads `deps.In` and writes `deps.Err`, through `WithInput` and `WithOutput`.
- Ctrl-C returns `huh.ErrUserAborted`, which `cli` turns into `<question>: no answer` and exits 130. End of input returns `io.EOF`, which `cli` turns into `<question>: no answer`, a `bay.Error` (exit 1).

## Style

- golangci-lint v2 with `.golangci.yml` (`version: "2"`): the `standard` linters plus `errcheck`, `exhaustive`, `forbidigo`, `makezero`, `nilerr`, `nolintlint`, and `govet` with `nilness`, and the `gofmt` and `goimports` formatters. No exclusion list for existing code, and none gets added: fix every issue by hand.
- A complexity finding means split the function by what it does. Never raise a limit in `.golangci.yml` to fit one file.
- `//nolint` only on one line, with the linter and the reason: `//nolint:errcheck // Close of a read-only file`. `nolintlint` rejects one without both.
- A comment says why the code exists, in at most two lines. A doc comment on an exported name starts with that name.
- Code, comments, messages and docs are in English.

## Tests

- Tests live beside the code, `x_test.go` in the package they test. A flow across packages runs through `cli.Run` in `internal/cli`, and `just orbit-smoke` runs bay against real containers.
- Write tests table-driven: a slice of cases with a `name`, run each with `t.Run(tc.name, ...)`. A new case is one more row.
- Use a real git repo in `t.TempDir()`, built with `internal/worktree/worktreetest`. A fake git hides real behavior: a test of `prune` once failed because `git fetch` recreates `origin/HEAD`.
- Run git in tests with `GIT_CONFIG_GLOBAL=/dev/null` and `GIT_CONFIG_NOSYSTEM=1` in its env, so a `.env` the user ignores everywhere does not change what the tests see.
- Fake the engine with `enginetest.Fake`, except `docker compose config`. The fake records each call, and the test checks the list. `compose config` runs for real, and the test calls `t.Skip("docker compose not available")` when `docker compose version` fails, so the tests check the merge rules against the real Compose. Pass it an env without `COMPOSE_PROJECT_NAME`, which Compose reads.
- Run every workflow under `--dry-run` with `enginetest.Fake` and check the fake recorded no call that changes anything.
- Force an error through a dependency, as the fake engine returning it. Never swap a package variable to stub a function: it is a global. The dev container runs as root, so a `chmod 0o000` file stays readable and cannot force a permission error.
- Check output and exit code together: compare `struct{ code int; err string }{2, "bay: ...\n"}` in one `!=`. Two separate checks let a wrong message pass with the right code.
- Contract tests live in `internal/config/contract_test.go`: every whole `version: 1` YAML block in `README.md`, `docs/spec/examples.md`, `.bay.yaml` and `scenario/orbit/.bay.yaml` must pass both `schema/v1/config.json` and `config.Load`. Run them alone with `just test ./internal/config/...`. Expected: `ok` and `github.com/emaiax/bay/internal/config`.
- Every fix from a review gets a test that fails without it.
- No placeholder tests: no `t.Skip` without a reason, no empty test function. A test that cannot be written yet is a note in the PR.

## Add a step

1. Read the section of `docs/spec/` the step serves and its row in `docs/bay.md`.
2. Create `internal/bay/step/<ns>_<name>.go` with the type `step.<Ns><Name>` and its `Label()`.
3. Write `Run`. If it changes anything, write `DryRun`, which names the same change. Otherwise embed `pipeline.ReadOnly`.
4. Write `<ns>_<name>_test.go`: table-driven, with `enginetest.Fake`, one case per mode.
5. Add the step to its workflow in `internal/bay/workflow`.
6. Update `docs/bay.md`. If the output changes, edit `docs/cli/` to match by hand: `just orbit-docs` re-records it on request and before a release.
7. Run `just check`. Expected: both recipes pass, exit 0.

## Add a command

1. Write its section in `docs/spec/commands.md`.
2. Create `internal/cli/<command>.go` with the function that builds its `*cobra.Command`, and add it to the root.
3. In `RunE`, get the `Workspace` and `Stack` from `target.go`, run its workflow, and print through `report`.
4. Test it through `cli.Run` in `internal/cli`: output and exit code together.
5. Write `docs/cli/<command>.md` by hand and add its example to `tests/orbit/docs-cli/`: `just orbit-docs` re-records it on request and before a release.
6. Run `just check`. Expected: both recipes pass, exit 0.

## Where this guide does not apply

`scenario/orbit/`, the orbit test app, and `scenario/bay/`, the dev container of this repo, follow their own Compose and Dockerfile. The shell scripts of `tests/orbit/` follow `tests/orbit/README.md`. golangci-lint reads only Go, so it never sees them.
