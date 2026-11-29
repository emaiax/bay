#!/bin/sh
# A copied colony still subscribes to its upstream in main, by its container name, which the network of a worktree
# cannot resolve. Starts only the databases and points each subscription to the upstream of this project.
set -eu

# colony:upstream, in the order of docker-compose.yml.
LINKS="proxima:terra barnard:terra sirius:terra gliese:proxima trappist:gliese"

docker compose up -d --wait terra proxima barnard sirius gliese trappist
for link in $LINKS; do
  colony=${link%%:*}
  upstream=${link#*:}
  docker compose exec -T "$colony" psql -v ON_ERROR_STOP=1 -U postgres -d orbit -c \
    "ALTER SUBSCRIPTION ${colony}_sub CONNECTION 'host=${COMPOSE_PROJECT_NAME}-${upstream}-1 port=5432 user=postgres password=orbit dbname=orbit'"
done
