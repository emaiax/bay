# Develop bay

Tests and linting run in disposable Docker containers managed by `just`, so the host only needs `git`, Docker Compose v2, and `just`. Run `just` to list all recipes. Each worktree (main or one under `.worktrees/`) gets its own Go cache volume; see `scenario/bay/README.md` for image details. Create worktrees with `git worktree`, not `bay dock`.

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
git fetch origin && git worktree add .worktrees/feat-x -b feat-x origin/main
cd .worktrees/feat-x

just setup                                     # populate this worktree's Go module cache
just test ./internal/bay/config/... -run TestLoad  # run targeted tests (edits apply live, no rebuild)
just check                                     # run full tests and linter (required for PRs)
git push -u origin feat-x                      # run git on the host, not inside the container
```

After the PR merges, remove the volume and worktree:

```sh
cd .worktrees/feat-x && just down
cd ../.. && git worktree remove .worktrees/feat-x
```

Other recipes: `just lint` runs `golangci-lint` alone, `just shell` opens a temporary shell in the dev container, and `just build` rebuilds the image after changes to `scenario/bay/Dockerfile`.

## Cut a release

Releases are cut on GitHub by pushing a `v*` tag, which `.github/workflows/release.yml` publishes.

## Run bay on orbit

`just orbit-init` initializes `scenario/orbit` as a local git repo for `bay`, and `just orbit-reset` tears down all orbit stacks and recreates it. See `scenario/orbit/README.md` to run `bay` on orbit and `tests/orbit/README.md` for `just orbit-smoke` and `just orbit-docs`. Commit orbit changes in `bay`, never inside `scenario/orbit`.
