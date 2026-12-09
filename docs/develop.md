# Develop bay

Tests and linting run in disposable Docker containers managed by `just`, so the host only needs `git`, Docker Compose v2, `just` and `bay` on the `PATH`. Run `just` to list all recipes. Each branch is a worktree that `bay dock` makes under `.worktrees/`, and `.bay.yaml` shares the Go module cache volume of main with it; see `scenario/bay/README.md` for image details. Agents never run `bay dock`, `bay run` or `bay undock` here: `AGENTS.md` says why.

## Setup

From the repo root:

```sh
just doctor   # verify git, docker, and docker compose
just setup    # build dev image and download Go modules
just check    # run tests and linter
```

## Work on a branch

```sh
# from main
bay dock feat-x                                    # worktree in .worktrees/bay-feat-x, with main's Go module cache
bay switch feat-x                                  # cd there; needs eval "$(bay shell-init zsh)" in your shell rc

just test ./internal/bay/config/... -run TestLoad  # run targeted tests (edits apply live, no rebuild)
just check                                         # run full tests and linter (required for PRs)
git push -u origin feat-x                          # run git on the host, not inside the container
```

After the PR merges, remove the stack, the worktree and the branch from main:

```sh
bay undock feat-x --remove-worktree
```

Other recipes: `just lint` runs `golangci-lint` alone, `just shell` opens a temporary shell in the dev container, and `just build` rebuilds the image after changes to `scenario/bay/Dockerfile`.

## CI

| Workflow      | Runs on                                                           | Does                                                                         |
| ------------- | ----------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `check.yml`   | every PR and every push to main                                   | `just test` and `just lint` as two parallel jobs, both required to merge     |
| `nix.yml`     | a PR or push to main that changes `go.mod`, `go.sum` or the flake | `nix build`, which fails on a `vendorHash` that `go.sum` left behind         |
| `smoke.yml`   | by hand on a branch, and from `release.yml`                       | the orbit smoke, one parallel job per group, each on a fresh VM              |
| `release.yml` | a `v*` tag on the first-parent history of main                    | the smoke, then GoReleaser, with no `just check`: main merged only green PRs |

The smoke runs on no PR and no push. Run it on a branch with `gh workflow run smoke --ref <branch>` after a change to `scenario/orbit/` or to a command that touches Docker.

## Run bay on orbit

`just orbit-init` initializes `scenario/orbit` as a local git repo for `bay`, and `just orbit-reset` tears down all orbit stacks and recreates it. See `scenario/orbit/README.md` to run `bay` on orbit and `tests/orbit/README.md` for `just orbit-smoke` and `just orbit-docs`. Commit orbit changes in `bay`, never inside `scenario/orbit`.
