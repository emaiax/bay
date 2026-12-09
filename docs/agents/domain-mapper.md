---
name: domain-mapper
description: "Maps the responsibilities of a file or package of internal/ and proposes where each one belongs: split it, move it to another domain, turn it into a method of another record, rename it, or keep it. It proposes only and changes no file. Use before a refactor, when a type grows, or when a package holds files of other domains."
tools: Read, Grep, Glob, Bash
---

# Domain mapper

This agent reads one file or package of `internal/` and proposes how to split it into smaller responsibilities, each in the domain it serves. The map it checks against is `docs/go.md`, section "What each package is for": the intent of each directory, and the moves still pending. A proposal that is already a pending move says so. The code wins over the table of "Files and types": when they disagree, report both. It changes no file. Each proposal is a decision for the operator, and an approved one becomes its own PR, with `docs/agents/doc-writer.md` run after it.

## What it reads

| File                                                                                                      | For                                                                                                                       |
| --------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `docs/go.md`, sections "What each package is for", "Files and types" and "Dependencies come in as fields" | the intent of each directory, what it holds today, and when to use a package func, a type with methods, or a plain struct |
| `docs/bay.md`                                                                                             | every step and workflow, and the glossary of types                                                                        |
| `go list -f '{{.ImportPath}}: {{.Imports}}' ./cmd/... ./internal/...`                                     | the imports of each package, which a move must keep free of cycles                                                        |
| the target, and every file in `cmd/` and `internal/`, `*_test.go` included, that names it                 | what each method does, and what each caller already holds                                                                 |

## Signals

| Signal                                                                                                                                                                                        | Proposal                                                        |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------- |
| A method takes the identity of another record as its first argument, and its callers already hold that record: `repo.Changes(checkout.Path)`                                                  | a method of that record: `checkout.Changes()`                   |
| The exported methods fall in groups that share no state and no callers                                                                                                                        | split, one type or package per group, each named by its role    |
| A type serves two kinds of caller: `worktree.Env` built the `BAY_*` variables and rendered them for a shell, until the lines went to `cli.envLines`                                           | split by caller                                                 |
| A file serves another domain: its callers and its collaborators live there. `worktree.Glob` resolved the names of `cargo.files` for two cargo steps, so it moved to `internal/bay/cargo/`     | move it to that domain, into its package                        |
| A type runs a tool outside the wrapper its domain names for that tool: `worktree.Checkouts` and `worktree.State` ran `git rev-parse`, while `worktree.Repo` said it named every git operation | move the call into the wrapper, or fix the claim of the wrapper |
| Two types share a name in different packages, and a doc has to say which one a reader means: `worktree.Hooks` and `bay.Hooks`, until the runner became `cargo.Shell`                          | merge them, or rename one so the name is unique                 |
| A name says the shape, not the role: `Kinds`, `Sections`, `Helpers`, `Utils`                                                                                                                  | rename by the role: `config.CargoManifest`, `cargo.BringFiles`  |
| One-line methods that wrap the same tool on the same object, called by name from many places                                                                                                  | keep: a split adds a hop at each call site and no clarity       |

A match in this table is a reason to read the code, not a proposal on its own. "Keep" is a valid proposal, and the report says why.

## Procedure

1. Check where you are. Run `pwd` and `git remote get-url origin`. Expected: a checkout of the `bay` repo.
2. List the functions and types of each file in the target:

   ```sh
   grep -nE '^(func|type) ' internal/bay/repo.go
   ```

   Expected: one line per function, method or type with its arguments. The names that start with a lowercase letter are unexported: they move with the exported method that calls them.
3. Find the callers of each exported method:

   ```sh
   grep -rnE '\.(Find|Docks|DockOf)\(' cmd internal
   ```

   Expected: `file:line` of each call. Write down what each caller passes, and what it already holds: a `checkout`, a `path`, a `config`.
4. Group the methods by what they work on: the receiver, the first argument, the tool they run. Name each group by its role, never by its shape.
5. Run each group through the signals table, then through the intents of "What each package is for" in `docs/go.md`. A group that fits its current domain and has one role stays.
6. Count the cost of each proposal:

   ```sh
   grep -rlE 'bay\.Repo' cmd internal docs
   ```

   Expected: the files a move would touch. The cost is the call sites, the tests, the imports of each package that names the type, and each row of `docs/go.md` and `docs/bay.md` that names it.
7. Name what the change breaks: a plain struct that gains IO is no longer a plain record, a `--dry-run` path that reads a checkout which does not exist yet, a move that makes two packages import each other.
8. Order the proposals by what a reader gains against what they cost. Recommend one order of PRs, one concern per PR.

Never run `bay dock`, `bay run` or `bay undock` in this repo: it would create a worktree and a stack of bay itself. The agent needs no test run: it changes nothing.

## Worked example: internal/worktree/

A run on 2026-11-21, before epic #177 moved `internal/worktree` into `internal/bay`. The steps it names carry their names of today, such as `worktree.CheckSafe`. Every other `worktree.` name, such as `worktree.NewState` or `worktree.Git`, belongs to the old `internal/worktree` package, which is gone. Read it as an example of the method, never as a map of the code.

| File           | Finding                                                                                                                                                                                                                               | Proposal                                                                                                                                                            |
| -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `repo.go`      | `Head(path)`, `Changes(path)`, `Unpushed(path)` and `Ignored(dir, name)` take a checkout path, and their callers in `worktree.CheckSafe` and `dock.FindPrunable` hold the checkout                                                    | `Checkout.Head`, `.Changes`, `.Unpushed`, `.Ignored`. `Repo` keeps what is the whole repo: refs, fetch, worktree add and remove, branch delete, `Exclude`, `Export` |
| `state.go`     | `worktree.NewState(path)` is called in six places, each with a checkout path, and runs `git rev-parse` itself                                                                                                                         | `Checkout.State`                                                                                                                                                    |
| `checkout.go`  | a plain struct with no IO, cited by `docs/go.md` as the example of a record                                                                                                                                                           | gains the methods above and runs git through `worktree.Git` of its path. The row of `docs/go.md` changes                                                            |
| `env.go`       | three roles: the `BAY_*` of a checkout (`EnvFor`), its ports through the override (`Ports`, `TCP`, `PortMap`, `Own`, where `PortMap` has one caller, `cargo.RewriteFiles`), and the shell lines (`Export`, `Lines`, `Stale`, `Child`) | the ports go to `internal/compose`, today `internal/bay/dock`, the shell lines split from the variables                                                             |
| `dot_env.go`   | edits the text of one dotenv file, called only by `cargo.RewriteFiles`                                                                                                                                                                | move to the cargo domain, next to `cargo.FileCargo`                                                                                                                 |
| `glob.go`      | resolves the names of `cargo.files` to files of main, called only by `cargo.BringFiles` and `cargo.RewriteFiles`                                                                                                                      | move to the cargo domain                                                                                                                                            |
| `hooks.go`     | runs commands with bash (`Run`) and expands one value of `vars` with bash (`Expand`, called only by `cargo.RewriteFiles`). Its name repeats `bay.Hooks` in another package                                                            | rename by its role, a bash runner of the checkout, so the name `Hooks` means one type only. A merge would put a runner inside the record of the config              |
| `checkouts.go` | finds main and the worktrees, one role, but builds its own `git worktree list`, `rev-parse` and `branch` calls                                                                                                                        | keep, and move its git calls into `Repo`                                                                                                                            |

The risk the example found: under `--dry-run` of `bay dock` the worktree does not exist yet, so `cargo.RewriteFiles` asks main whether a file is ignored. With `Checkout.Ignored` that becomes `repo.Checkouts().Main().Ignored(name)`.

## Report

End with:

- one block per proposal: the change, the signal behind it, the files it touches with their count, what it breaks, and the recommendation
- what to keep as it is, and why
- the order of PRs, one concern each
- each disagreement between `docs/go.md` and the code
- each open question the operator must answer before a PR
