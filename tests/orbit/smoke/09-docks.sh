# A dock shares db from another dock that runs it fresh, and a third reaches it through the second. The source refuses
# bay undock while they use it, and goes with --force.
. "$(dirname "$0")/../lib.sh"
group "docks: db shared from another dock"
need_main
api=feat/smoke-api
front=feat/smoke-front
admin=feat/smoke-admin
trap 'remove_worktree $admin; remove_worktree $front; remove_worktree $api' EXIT

output=$("$BAY" run $api --yes --inherit db=fresh --inherit db_data=fresh 2>&1) && exit_code=0 || exit_code=$?
exits "bay run of the source exits 0" 0 "$output"

output=$("$BAY" run $front --yes --inherit db=share@$api 2>&1) && exit_code=0 || exit_code=$?
exits "bay run with share@ exits 0" 0 "$output"
contains "it names the source" "db from $api" "$output"
check "terra runs only in the source" "" "$(docker compose -p orbit-feat-smoke-front ps -q terra)"
terra=$(docker compose -p orbit-feat-smoke-api ps -q terra)
ip=$(docker inspect -f '{{(index .NetworkSettings.Networks "orbit-feat-smoke-front_bay").IPAddress}}' "$terra")
check "terra of the source is on the network of the dock" yes "$([ -n "$ip" ] && echo yes || echo no)"
contains "sol of the dock resolves terra of the source" "$ip" \
  "$(docker compose -p orbit-feat-smoke-front exec -T sol nslookup terra. 2>&1)"

port=$("$BAY" env $api | sed -n 's/^BAY_PORT_TERRA_5432=//p')
check "terra of the source has a port of its own" yes "$([ -n "$port" ] && [ "$port" != 15432 ] && echo yes || echo no)"
contains "the .env of sol in the dock points terra at the source" "TERRA_URL=postgres://localhost:$port/terra" \
  "$(cat .worktrees/orbit-feat-smoke-front/apps/sol/.env)"
contains "bay env of the dock gives the port of the source" "BAY_PORT_TERRA_5432=$port" "$("$BAY" env $front)"
contains "bay print-urls of the dock prints terra on the source" "http://feat-smoke-api.orbit.localhost:$port" \
  "$("$BAY" print-urls $front)"

output=$("$BAY" exec $api -- docker compose up -d --force-recreate --no-deps terra 2>&1) && exit_code=0 || exit_code=$?
exits "terra of the source is made again" 0 "$output"
terra=$(docker compose -p orbit-feat-smoke-api ps -q terra)
check "terra made again is on no network of the dock" "" \
  "$(docker inspect -f '{{with index .NetworkSettings.Networks "orbit-feat-smoke-front_bay"}}{{.IPAddress}}{{end}}' "$terra")"
output=$("$BAY" link $front 2>&1) && exit_code=0 || exit_code=$?
exits "bay link of the dock exits 0" 0 "$output"
ip=$(docker inspect -f '{{with index .NetworkSettings.Networks "orbit-feat-smoke-front_bay"}}{{.IPAddress}}{{end}}' "$terra")
check "terra made again is on the network of the dock" yes "$([ -n "$ip" ] && echo yes || echo no)"
contains "sol of the dock resolves terra made again" "$ip" \
  "$(docker compose -p orbit-feat-smoke-front exec -T sol nslookup terra. 2>&1)"

output=$("$BAY" dock $admin --yes --inherit db=share@$front 2>&1) && exit_code=0 || exit_code=$?
exits "bay dock through a dock that shares db exits 0" 0 "$output"
contains "it follows the chain to the source" "db from $api through $front" "$output"
state=$(cat "$(git -C .worktrees/orbit-feat-smoke-admin rev-parse --absolute-git-dir)/bay")
contains "the state file records the source" "\"from\": \"$api\"" "$state"
contains "and the dock it went through" "\"via\": [\"$front\"]" "$state"

api_dock=$("$BAY" env $api | sed -n 's/^BAY_DOCK=//p')
front_dock=$("$BAY" env $front | sed -n 's/^BAY_DOCK=//p')
output=$("$BAY" ls 2>&1)
contains "bay ls shows the source of the dock" "db ← $api_dock " "$output"
contains "and the chain of the dock through it" "db ← $api_dock via $front_dock" "$output"
contains "and how many docks share from the source" "2 docks" "$output"
contains "bay ps --share of the dock lists terra of the source" "orbit-feat-smoke-api" "$("$BAY" ps $front --share)"

output=$("$BAY" undock $api 2>&1) && exit_code=0 || exit_code=$?
exits "bay undock of the source exits 1" 1 "$output"
contains "it names a dock that shares from it" "$front shares db from this dock" "$output"
contains "and the dock that reaches it through that one" "$admin shares db from this dock" "$output"

output=$("$BAY" undock $front 2>&1) && exit_code=0 || exit_code=$?
exits "bay undock of a dock the chain only went through exits 0" 0 "$output"
check "terra of the source keeps running" yes "$([ -n "$(docker compose -p orbit-feat-smoke-api ps -q terra)" ] && echo yes || echo no)"

output=$("$BAY" undock $api --force 2>&1) && exit_code=0 || exit_code=$?
exits "bay undock --force of the source exits 0" 0 "$output"
contains "it warns the dock that loses db" "$admin loses db. Run bay link $admin" "$output"

output=$("$BAY" dock feat/smoke-main --yes --inherit db=share@develop 2>&1) && exit_code=0 || exit_code=$?
exits "share@ of main exits 1" 1 "$output"
contains "and says to use share" "develop is main. Use db=share" "$output"
check "it makes no worktree" no "$(worktree_exists orbit-feat-smoke-main)"
finish
