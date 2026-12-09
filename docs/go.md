# Go and Cobra guide

Rules and layout for `cmd/`, `internal/`, and `schema/`. Behavior lives in `docs/spec/`. When code and docs disagree, code wins: fix the doc in the same PR.

## Commands

Every `just` recipe runs in a disposable dev container (`docker compose -p bay run --rm`, or `bay-<dir>` in `.worktrees/`). Run `just setup` once per worktree to build the image and populate the Go module volume.

| Task                | Command                                              | Expected                                                      |
| ------------------- | ---------------------------------------------------- | ------------------------------------------------------------- |
| Check the host      | `just doctor`                                        | `doctor: ready. Next: just setup`                             |
| Set up the worktree | `just setup`                                         | the image builds and the modules download, exit 0             |
| Whole suite         | `just test`                                          | one `ok` line per package, no `FAIL`                          |
| One package         | `just test ./internal/bay/config/...`                | `ok` and `github.com/emaiax/bay/internal/bay/config` |
| One test            | `just test -run '^TestLoad$' ./internal/bay/config/` | `ok` and `github.com/emaiax/bay/internal/bay/config` |
| Lint                | `just lint`                                          | `0 issues.`                                                   |
| Lint with fixes     | `just lint --fix`                                    | the remaining issues, or `0 issues.`                          |
| PR gate             | `just check`                                         | `just test` then `just lint`, both pass, exit 0               |
| Run the CLI         | `just shell`, then `go run ./cmd/bay help`           | the list of commands, exit 0                                  |

Never hardcode dependency versions in this guide; they live in `go.mod` and `scenario/bay/Dockerfile`. The language level is Go 1.27.

## Stack

- Module path: `github.com/emaiax/bay`.
- Prefer the standard library (`os/exec`, `encoding/json`, `path/filepath`, `io/fs`, `hash/crc32`, `net`, `syscall`, `runtime/debug`, `errors`, `slices`, `maps`).
- Runtime deps: `spf13/cobra` + `spf13/pflag` (CLI/flags), `charmbracelet/huh` (TTY prompts), `go.yaml.in/yaml/v3` (YAML, not archived `gopkg.in/yaml.v3`), `bmatcuk/doublestar/v4` (`**`/brace globs), `golang.org/x/sys/unix` (signals, real cwd), `golang.org/x/term` (TTY detection/size), `mattn/go-runewidth` (log width).
- Test-only dep: `santhosh-tekuri/jsonschema/v6` for `internal/bay/config/contract_test.go`. `bay` never reads the JSON Schema at runtime.
- Add a new dependency only when stdlib would take more than a page of code, and justify it in the PR.

## Package boundaries

| Package                          | Responsibility                                                                    | Rule                                                                      |
| -------------------------------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `cmd/bay`                        | Process entrypoint: read env/streams/version, call `cli.Run`, exit                | Only package calling `os.Exit` or reading `os.Getenv`/`os.Std*`/`Getwd`   |
| `internal/cli`                   | Cobra commands, `huh` prompts, tables, URLs, exit codes, `bay exec`               | Asks and formats; no domain logic                                         |
| `internal/workflow`              | Workflow definitions (`workflows.go`) and `DockCleanupHint` (`cleanup_hint.go`)   | Pipelines only, no domain logic                                           |
| `internal/workflow/run`          | Shared `run.State`, `run.Console`, and pipeline aliases (`aliases.go`)            | Data and log helpers; no bay rules                                        |
| `internal/workflow/step/*`       | Steps grouped by resource (`cargo`, `container`, `dock`, `network`, `worktree`)   | Thin: read state, call `bay`, write state, log, define `Plan`             |
| `internal/bay`                   | Core domain: `Hangar`, `Repo`, `Dock`, `Cargo`, `StateFile`, `BAY_*`, `bay.Error` | No workflow state or console; external I/O only via `engine`/`git`/`Free` |
| `internal/bay/dock`              | Compose override, port shifting, CRC32 slot/offset, host port check (`Free`)      | No subprocesses                                                           |
| `internal/bay/config`            | `.bay.yaml` lookup, parse, pure-Go validation, defaults, manifest                 | Single `config.Load`, no terminal I/O                                     |
| `internal/bay/cargo`             | File/volume/service kinds, globbing, dotenv rewriting, `bash` hooks (`Shell`)     | No sockets; subprocesses only via `cargo.Shell`                           |
| `internal/git`                   | Git repo, worktrees, refs, branches                                               | Knows nothing of bay; only package running `git`                          |
| `internal/engine`                | `Engine` interface, Docker CLI impl, Podman stub                                  | Only package running `docker` or `podman`                                 |
| `internal/engine/compose/parser` | Parser for `docker compose config` JSON                                           | Stdlib only; knows nothing of bay                                         |
| `internal/pipeline`              | Generic `StepConfig[T]`, `WorkflowConfig[T]`, `--dry-run`, `Done:`, `.bay.env`    | Stdlib and `jsontext` only; knows nothing of bay                          |
| `internal/jsontext`              | `jsontext.Quote` for hand-written JSON and YAML                                   | Stdlib only                                                               |
| `schema/v1`                      | Hand-written JSON Schema (`config.json`) for editors                              | Kept in sync with `config.Load` via contract tests                        |

Imports point strictly down this table. `internal/bay` subpackages never import `internal/bay`; among them, `cargo` imports nothing of bay, `config` imports `cargo`, and `dock` imports `config` and `parser`. `git`, `engine`, and `parser` know nothing of bay. Go refuses an import cycle at build time, so a type that two levels need goes in the lower one.

Two names are both a step package and a package of `bay`: `cargo` and `dock`. `cargo.BringFiles` and `dock.Build` are steps of `internal/workflow/step/cargo` and `internal/workflow/step/dock`; `cargo.Shell` and `dock.Override` are the code of `internal/bay/cargo` and `internal/bay/dock`. When a doc leaves a name ambiguous, the step packages hold only the steps that `docs/bay.md` lists. (`engine` imports only `parser`). Swappable tools live in `internal/engine`; fixed tools live beside their domain (`git`, `cargo.Shell`, `dock.Free`).

## Files and types

- One package per directory; one file per type or concern in `snake_case`, with `<name>_test.go` beside it.
- Name every parameter, local, receiver, and named result after what it holds, never 1-2 letters and never shadowing an imported package (`cfg`, not `config`; `eng`, not `engine`; `state`, not `st`; `test` for table cases). `varnamelen` in `.golangci.yml` enforces this, with these sole exceptions:

| Short name | Allowed only for                   |
| ---------- | ---------------------------------- |
| `ctx`      | `context.Context`                  |
| `err`      | `error`                            |
| `ok`       | comma-ok `bool`                    |
| `t`, `b`   | `*testing.T` or `*testing.B`       |
| `i`, `j`   | loop index `int` (and nothing else)|

- Mutating steps are named `<group>.<VerbObject>` (`network.Create`, `cargo.BringFiles`), one step per direction. `Label` must equal `<group> <verb object>` lowercased; `TestStepLabelsMatchTheirNames` in `internal/workflow/steps_test.go` enforces it.

| Need                                  | Pattern                            | Example                                      |
| ------------------------------------- | ---------------------------------- | -------------------------------------------- |
| Stateless computation                 | Package function                   | `dock.SlotByHash`, `run.Counted`             |
| Stateful or collaborator-backed logic | Struct + `New<Type>(deps...)`      | `engine.NewDocker(log, cwd)`, `run.NewState` |
| Immutable value record                | Struct passed by value, no setters | `config.Config`, `bay.Cargo`, `dock.Plan`    |
| Disk/external lookup                  | Function returning `(T, error)`    | `bay.FindRepo`, `config.Locate`              |
| Swappable test collaborator           | Consumer-side interface            | `engine.Engine`, `run.Console`               |

## Go 1.27 conventions

- `gofmt` and `goimports` govern formatting (`just lint --fix`).
- Use generics only for `internal/pipeline`; domain types stay concrete.
- Prefer `slices`, `maps`, `strings`, `for i := range n`, `min`, and `max` over manual loops.
- Any function running a subprocess takes `context.Context` first so Ctrl-C propagates.
- Return `error` last and wrap with `fmt.Errorf("...: %w", err)` so `errors.As` works.
- In tests, use `t.TempDir()`, `t.Setenv`, `t.Chdir`, and `t.Context()`. Do not call `t.Parallel()` in tests using `t.Setenv` or `t.Chdir`.

## Dependencies and external tools

- Inject all external I/O (`engine`, `log`, `env`, `in`, `out`, `err`, `home`, `cwd`) via constructors or structs (`cli.Deps` in `cmd/bay/main.go`). Group 5+ external collaborators into a named struct (never named `Config`).
- `forbidigo` bans `os.Getenv`, `os.Environ`, `os.Std*`, `os.Getwd`, and `os.UserHomeDir` outside `cmd/bay/main.go` (and the `tests/orbit/docs-cli/` writer). `main` uses `unix.Getwd` so symlinks are resolved.
- No mutable package-level state; two `cli.Run` calls in one process must stay isolated. Only `main.version`, `main.revision`, and immutable `run.WorkflowStep`/`run.Workflow` vars are package-level.
- Always invoke external tools with `exec.CommandContext` and separate argv strings, never `sh -c` with interpolated user strings. Only `cargo.Shell` intentionally runs user `before`/`after` hooks via `bash -c`, passing `BAY_*` via `cmd.Env`.
- Each tool has one wrapper (`git`, `cargo.Shell`, `engine.Docker`) that turns `exec.ErrNotFound` into `<tool> not found in PATH` and returns stderr on failure.
- `syscall.Exec` is used only by `bay exec` in `internal/cli`, injected via `cli.Deps.Exec` so tests record the call instead of replacing the test binary.

## Pipeline and step contract

Every step is a `run.WorkflowStep` (`pipeline.StepConfig[run.State]`) declaring `Label`, `Run`, and either `ReadOnly: true` or `Plan`:

| Kind      | Declares         | Under `--dry-run` | Added to `Done:`                              |
| --------- | ---------------- | ----------------- | --------------------------------------------- |
| Read-only | `ReadOnly: true` | runs `Run`        | never                                         |
| Mutating  | `Plan`           | runs `Plan` only  | when `Run` returns `nil` (not `ErrUnchanged`) |

- A step does one piece of `docs/spec/` or one change: each step of `workflow.WorktreePrepare` makes one check or choice of `bay dock`, each mutating step brings up or takes down one resource.
- A step is a value. Only a step that runs a workflow is a function that returns its `StepConfig`, as `dock.RemovePrunable(remove)`: its package cannot import `internal/workflow`.
- `StepConfig.Check` rejects steps with both or neither. Never set `ReadOnly: true` to skip writing `Plan`. Return `pipeline.ErrUnchanged` when a mutating step had nothing to do.
- Share computation/validation between `Run` and `Plan` in one helper so `--dry-run` catches the same errors as a real run. Steps that read a prior step's output (such as `dock.CheckOverride`) return `nil` in `Plan`.
- Logging: the pipeline sets `Shared.Label` before each step. Use `state.Say` for a summary line, `state.List` for multiple items (never manually joined), `state.Skip` when nothing applied, and `state.Idle` when the config defines nothing for that step (shown only under `--verbose`). Wrap counts in `run.Count` and resource names in `run.Name`.
- `Done:` tracking: on failure outside `--dry-run`, the pipeline wraps the error once with `Done: <labels>` while preserving the underlying error type.
- No automatic rollback: failed runs keep partial state for diagnosis. `workflow.DockCleanupHint` wraps `DockCreate` and `DockRun` via `Around` to append the cleanup command once the worktree exists. It adds the line once, even when `DockCreate` runs inside `DockRun`, and keeps the error type. `bay.Failed.Hint` picks the line, so the workflow package reads no file and runs no git.
- Trace and `.bay.env`: keep the `action` and `workflow` keywords in debug trace lines (`start action ...`, `end action ...`, `fail action ...`). Under `--debug`, `pipeline.Debug` writes `.bay.env` in the worktree root and adds `/.bay.env` to `.git/info/exclude`.

## Errors and exit codes

| Situation                                                          | Error type                           | Exit |
| ------------------------------------------------------------------ | ------------------------------------ | ---- |
| Unknown command/flag, bad arg count, `--` outside `exec`           | `cli` usage error                    | 2    |
| Invalid config, bad `--inherit`/`--inherits`, missing Compose item | `config.Error`                       | 2    |
| Operational failure                                                | `bay.Error` or wrapped domain error  | 1    |
| Ctrl-C during command or prompt                                    | `context.Canceled` or `abortedError` | 130  |
| Closed stdout (`EPIPE` via `signal.Notify(SIGPIPE)`)               | write error                          | 1    |

- Only `cli.Run` maps errors to exit codes; only `main` calls `os.Exit`.
- `config.Error` and `bay.Error` are distinct types, and neither wraps the other: an `errors.As` for one misses the other. Check each by name with `errors.As`, never with `==` or a type switch on the bare value: `Done:` and the cleanup hint wrap it.
- A domain package cannot import `internal/bay`, so it returns a wrapped error with the message bay prints, which exits 1. `internal/bay`, `step`, `workflow` and `cli` return `bay.Error`.
- `config.validateFile` decodes via `yaml.Node` and reports every problem at once in one `config.Error`: `KnownFields(true)` would stop at the first unknown key.
- Never ignore errors (`errcheck` enforces it). Never `recover()` from a panic: it hides the bug the next reader needs to see.
- Without `signal.Notify` for `SIGPIPE`, Go kills the process on a write to a closed stdout before `cli.Run` picks a code ([os/signal](https://pkg.go.dev/os/signal#hdr-SIGPIPE)). bay exits 1 there: the output is cut short, so it is a failure.
- Follow `ST1005` (lowercase, no trailing punctuation) for internal `errors.New`/`fmt.Errorf`; use `bay.Error` for user-facing sentences that say what failed and what to run next.
- Validate preconditions before the first mutation (`workflow.WorktreePrepare` runs before `git worktree add`).

## Cobra, output, and prompts

- Declare every command as one row of `specs()` in `internal/cli/commands.go`. Route Cobra I/O to `deps.Out` and `deps.Err`.
- Required Cobra settings: `SilenceErrors` and `SilenceUsage` on root; `EnablePrefixMatching` false and `DisableSuggestions` true (exact matching, `cli` owns suggestions); `SetFlagErrorFunc` and `Args` return usage errors (exit 2); `CompletionOptions.HiddenDefaultCmd` true; `--version` defined by `cli` (not `Command.Version`, which adds `-v`); `cli.Run` splits `--` before Cobra parses; never set `FParseErrWhitelist.UnknownFlags`.
- Unknown flags stay errors: never set `FParseErrWhitelist.UnknownFlags`. With it, a typo like `--exprot` is ignored and the command runs.
- A command does not grow a flag that skips part of its work: add a command that runs the other workflow, as `bay dock` leaves the containers down and `bay run` starts them.
- Never use `StringSliceVar` for repeatable flags (it splits on commas). `--inherits` splits its own values in `bay.NewAnswers`.
- Completion reads only git and config, never the container engine or network.
- `bay` with no arguments prints help to stderr and exits 2.
- Route progress/status through `cli.Log`; write primary command output (`bay env`, `bay ls`, `--dry-run` plans) straight to `out` so `--quiet` does not hide it.
- Emit ANSI colors only on a TTY with empty `NO_COLOR`. Non-TTY output must be plain text.
- Prompt with `charmbracelet/huh` only when stdin is a TTY (reading `deps.In`, writing `deps.Err`). With `--yes`, explicit `--inherit`, or non-TTY stdin, take defaults without prompting. Map `huh.ErrUserAborted` to exit 130 and `io.EOF` to exit 1.

## Style

- `golangci-lint` v2 (`.golangci.yml`): `standard` plus `errcheck`, `exhaustive`, `forbidigo`, `makezero`, `nilerr`, `nolintlint`, `varnamelen`, `govet` (`nilness`), `gofmt`, and `goimports`. Fix every issue by hand; never add exclusions or raise complexity limits.
- `//nolint` must be single-line and include both linter name and reason.
- Keep comments under two lines and explain why, not what. Exported doc comments start with the symbol name.
- Code, comments, messages, and docs are in English.

## Tests

- Table-driven unit tests (`<name>_test.go`) with `t.Run(test.name, ...)`. Cross-package flows run through `cli.Run` in `internal/cli`; real containers run via `just orbit-smoke`.
- Use real git repos in `t.TempDir()` via each package's `gitRepo` helper, with `GIT_CONFIG_GLOBAL=/dev/null` and `GIT_CONFIG_NOSYSTEM=1`. A fake git hides real behavior: a test of `prune` once failed because `git fetch` recreates `origin/HEAD`.
- Use `enginetest.Fake` for engine calls except `docker compose config`, which runs real Compose (skipping with `t.Skip("docker compose not available")` if absent, and unsetting `COMPOSE_PROJECT_NAME`).
- Test every workflow under `--dry-run` against `enginetest.Fake` and assert zero mutating calls.
- Force errors via injected fakes, never by mutating package globals or `chmod 0o000` (the dev container runs as root).
- Assert exit code and error output together in one struct comparison.
- Contract tests in `internal/bay/config/contract_test.go` validate every full `version: 1` YAML block in `README.md`, `docs/spec/examples.md`, `.bay.yaml`, and `scenario/orbit/.bay.yaml` against both `schema/v1/config.json` and `config.Load`.
- Every review fix gets a regression test. No empty tests or unexplained `t.Skip`.

## Adding a step or command

To add a step:
1. Read the relevant `docs/spec/` section and `docs/bay.md`.
2. Add `internal/workflow/step/<group>/<name>.go` with `var <Name> = run.WorkflowStep{Label: "<group> <verb object>"}`, `Run`, and either `Plan` or `ReadOnly: true`.
3. Add table-driven tests beside it using `enginetest.Fake`.
4. Wire it into `internal/workflow/workflows.go`, `internal/workflow/steps_test.go`, `docs/bay.md`, and `docs/pipelines.html`.
5. Run `just check`.

To add a command:
1. Document behavior in `docs/spec/commands.md`.
2. Add its spec to `specs()` in `internal/cli/commands.go` and its handler in `internal/cli/`.
3. Test exit code and output through `cli.Run`.
4. Add `docs/cli/<command>.md` and an example in `tests/orbit/docs-cli/` (re-recorded via `just orbit-docs` on request or before release).
5. Run `just check`.

## Where this guide does not apply

`scenario/orbit/`, the orbit test app, and `scenario/bay/`, the dev container of this repo, follow their own Compose and Dockerfile. The shell scripts of `tests/orbit/` follow `tests/orbit/README.md`. golangci-lint reads only Go, so it never sees them.
