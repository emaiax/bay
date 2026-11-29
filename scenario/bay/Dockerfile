# The dev container of bay: Go and git for the tests (the golang image ships git), golangci-lint, and the Docker CLI
# with Compose, for the tests that run the real `docker compose config`, and buildx, for compose build.
FROM docker:29.10.1-cli AS docker

FROM golangci/golangci-lint:v2.15.0 AS lint

FROM golang:1.27.4-trixie
COPY --from=docker /usr/local/bin/docker /usr/local/bin/docker
COPY --from=docker /usr/local/libexec/docker/cli-plugins/ /usr/local/libexec/docker/cli-plugins/
COPY --from=lint /usr/bin/golangci-lint /usr/local/bin/golangci-lint
# The go volume of compose.yaml holds the module, build and lint caches, so they survive a rebuild of the image.
ENV GOCACHE=/go/cache GOLANGCI_LINT_CACHE=/go/lint-cache
WORKDIR /bay
