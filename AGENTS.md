# AGENTS.md

`bay` (`bay`) is a Go CLI (Cobra, `charmbracelet/huh`, typed Command Pattern pipeline) that creates a git worktree with its own Docker Compose stack and removes both cleanly.

`docs/spec/` decides behavior. `docs/go.md` decides how the code is written. `docs/bay.md` inventories every pipeline and step. The code wins when a doc disagrees: fix the doc in the same PR.

## Repository map

| Path                              | Responsibility                                                                                  |
| --------------------------------- | ----------------------------------------------------------------------------------------------- |
| `cmd/bay/`                        | Minimal entrypoint (`main.go`) and top-level wiring                                             |
| `internal/cli/`                   | Cobra commands, flags, tables, `huh` prompts with non-TTY fallback, and exit codes              |
| `internal/pipeline/`              | Generic `Step[T]` and `Pipeline[T]` runner, `--dry-run`, `Done:` tracking, and trace            |
| `internal/bay/`                   | `Workspace`, `Stack`, workflows (`internal/bay/workflow`) and steps (`internal/bay/step`)       |
| `internal/config/`, `schema/v1/`  | YAML/JSON loader, pure Go validator, defaults, manifest, and JSON Schema (`config.json`)        |
| `internal/compose/`               | Compose config parser, override generation, port shifting, dock, and CRC32 hashing              |
| `internal/cargo/`                 | File, volume, and service cargo, dotenv rewriting, globbing, and `bash` hooks                   |
| `internal/worktree/`              | Git repo/checkout lookup, state file (`$(git rev-parse --absolute-git-dir)/bay`), and stale env |
| `internal/engine/`                | `Engine` interface, Docker CLI implementation (`os/exec`), and Podman stub                      |
| `scenario/orbit/`, `tests/orbit/` | Disposable 30-service integration sandbox, smoke tests, and `docs/cli/` recorder                |

## Commands

```sh
just setup                         # build the dev image and download the modules (Go and golangci-lint live there)
just check                         # go test + golangci-lint in the container (required for PRs)
just test                          # run full unit and contract test suite
just test ./internal/config/...    # fast check: JSON Schema vs config.Load + whole YAML examples
just lint                          # run Go linters
just colors                        # print every kind of log line in color, to check a change of palette
just orbit-smoke                   # real-container tests against scenario/orbit, on request and before a release
just orbit-docs                    # re-record docs/cli/*.md from real orbit runs, on request and before a release
just shell                         # then go run ./cmd/bay help <command> to inspect flags and help text safely
```

## Before you edit

| Before you                                       | Read                                                                                                                   |
| ------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------- |
| Change what a command does                       | `docs/spec/commands.md` (the section of that command)                                                                  |
| Add or change a step or workflow                 | `docs/bay.md`, `docs/pipelines.html` and `docs/cli/<command>.md` for every command that runs it; update in the same PR |
| Change any file in `cmd/` or `internal/`         | `docs/go.md`                                                                                                           |
| Change `scenario/orbit/` or Docker-touching code | `tests/orbit/README.md`. `just orbit-smoke` runs on request and before a release, not on each PR                       |
| Change what a command prints                     | Edit `docs/cli/<command>.md` by hand to match. `just orbit-docs` re-records them on request and before a release       |
| Change a color, a glyph or the layout of the log | `docs/log-design.html` and `docs/spec/runtime.md`, section "Terminal output"; then `just colors`                       |
| Change a script in `tests/orbit/`                | `tests/orbit/README.md`. Run its smoke or recorder suite only on request                                               |
| Open a PR                                        | `docs/go.md`: `just check` (`go test` + `golangci-lint`) must pass                                                     |

## Rules and gotchas

- **Stable interface**: keep the 19 commands (plus the hidden `completion` and `shell-init`), exact command matching, exit codes (`0` ok, `1` operational error, `2` usage or config error, `130` interrupted by Ctrl-C), the state file JSON format (including the legacy `slot` fallback), and `crc32.ChecksumIEEE` port hashing. Scripts call bay by these, and worktrees made before a change keep their docks and ports only while the state file and the hash stay.
- **Never run `bay dock`, `bay run` or `bay undock` inside this repo**: it would create or remove a worktree and Compose stack of `bay` itself. Test against `scenario/orbit/` or unit tests.
- **Schema and doc examples stay in sync**: contract tests in `internal/config/` validate every whole `version: 1` YAML block in `README.md`, `docs/spec/examples.md`, `.bay.yaml`, and `scenario/orbit/.bay.yaml` against both `schema/v1/config.json` and `config.Load`.
- **Dry-run and failure semantics**: every `pipeline.Step[T]` must either be read-only (runs `Run` under `--dry-run`) or implement `DryRun` (mutating step, never mutates under `--dry-run`). Steps do not implement automatic rollback: `CleanupHint` intentionally keeps failed worktrees for diagnosis and prints the cleanup command.
- **Non-interactive safety**: `charmbracelet/huh` prompts must fall back cleanly when stdin is not a TTY or when `--yes` / `--inherit` is passed, so scripts and `orbit-smoke` never hang.
- **Orbit is disposable**: edit `scenario/orbit/` only to reproduce a case `bay` must handle. `just orbit-smoke` and `just orbit-docs` reset it on exit (including after failures). Never leave orbit containers running or store work in it.
- **Orbit test scripts**: silence noisy output with `hide` from `tests/orbit/lib.sh`, never bare `>/dev/null`, so `--verbose` still shows it. In `tests/orbit/docs-cli/`, stdout is read by the recorder and must hold only what the docs print.
- **Docs style**: English, one raw line per paragraph, no em dashes or curly quotes, and aligned Markdown tables.
- **Commits and PRs**: write commit messages and PR text in English.
- **Go agent skills**: `.agents/skills/` holds a curated subset of `eduardo-sl/go-agent-skills`. Where a community skill disagrees with `docs/go.md` or `.golangci.yml` (such as stdlib-only unit tests, `cli.Log` instead of `log/slog`, Cobra without globals or `init()`, and `.bay.yaml` with `forbidigo`), `docs/go.md` and `.golangci.yml` supersede the skill.
