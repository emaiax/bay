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

Pushing a `v*` tag on `main` triggers `.forgejo/workflows/release.yml` (GoReleaser) to build `darwin`/`linux` (`amd64`/`arm64`) archives, `checksums.txt`, and release notes. Tags with a suffix (such as `v0.2.0-rc.1`) publish as pre-releases. The tagged commit must be on the first-parent history of `main`.

1. In a PR, set `release = "0.2.0";` in `flake.nix` (without the `v`). GoReleaser fails if the tag does not match it.
2. Optional local dry run: `nix shell --inputs-from . nixpkgs#go_1_27 nixpkgs#goreleaser -c goreleaser release --snapshot --clean` (writes to `dist/`, publishes nothing).
3. If an RC exists for this version, delete its Forgejo release and tag (`git push origin :refs/tags/v0.2.0-rc.1`) so final release notes include commits before the RC.
4. After the PR merges, tag and push from `main`:

```sh
git fetch origin && git tag -a v0.2.0 -m v0.2.0 origin/main && git push origin v0.2.0
```

5. Check `fj actions tasks` (logs at `https://github.com/emaiax/bay/actions`), then download your archive and `checksums.txt` from `https://github.com/emaiax/bay/releases/tag/v0.2.0` and verify:

```sh
shasum -a 256 -c --ignore-missing checksums.txt
./bay version   # prints v0.2.0+<commit>
```

If a release fails before publishing, remove the tag (`git push origin :refs/tags/v0.2.0 && git tag -d v0.2.0`), fix the cause in a PR, and re-tag. Do not move an already published tag without deleting its Forgejo release first.

## Run bay on orbit

`just orbit-init` initializes `scenario/orbit` as a local git repo for `bay`, and `just orbit-reset` tears down all orbit stacks and recreates it. See `scenario/orbit/README.md` to run `bay` on orbit and `tests/orbit/README.md` for `just orbit-smoke` and `just orbit-docs`. Commit orbit changes in `bay`, never inside `scenario/orbit`.
