# Main runs the whole stack, and terra replicates its worlds out to the frontier.
. "$(dirname "$0")/../lib.sh"
group "stack: main runs, and terra replicates to the frontier"
need_main

eventually "main runs 29 containers, and probe exited" "exited=1 running=29" container_states orbit
check "probe exited 0" 0 "$(docker inspect -f '{{.State.ExitCode}}' orbit-probe-1)"
COMPOSE_PROJECT_NAME=orbit hide just migrate
check "terra has 13 worlds once migrated" 13 "$(worlds orbit terra)"
for colony in proxima barnard sirius gliese trappist; do
  eventually "$colony replicates the 13 worlds" 13 worlds orbit "$colony"
done
check "a second migrate applies nothing" "" "$(COMPOSE_PROJECT_NAME=orbit just migrate)"
finish
