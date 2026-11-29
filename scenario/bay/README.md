# bay scenario

This directory builds `bay-dev`, the image of the `dev` container that `compose.yaml` at the repo root runs for main and for each worktree. `docs/develop.md` shows how to use it.

The image has:

- Go, from `golang:1.27.4-trixie`, with the build cache in `/go/cache`, the module cache in `/go/pkg/mod` and the lint cache in `/go/lint-cache`, all on the `go` volume
- `golangci-lint`, from `golangci/golangci-lint:v2.15.0`
- git, for the tests that build repos in a temp dir
- the Docker CLI with the Compose and buildx plugins, from `docker:29.9.3-cli`, for the tests that run the real `docker compose config`

## Limits

- Main and every worktree use one image, `bay-dev`. After a change to `scenario/bay/Dockerfile`, run `just build` in that checkout.
- Each checkout has its own `go` volume, so a new worktree downloads its modules once. Run `just down` to remove the volume of a checkout.
- Git commands inside the container fail in a worktree: its `.git` file points to the path of main on the host. The tests build their own repos in a temp dir, so they do not need it. Run git on the host.
- The container mounts `/var/run/docker.sock`, so a command inside it can run `bay` against another stack, such as `scenario/orbit/`. The socket gives root on the Docker host. The unit tests do not need it: they only run `docker compose config`, which reads files.
