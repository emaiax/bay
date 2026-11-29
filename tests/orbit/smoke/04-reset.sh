# bay reset after .bay.yaml in main gains an item: with --keep-volumes the moves that copy nothing pass and a move that
# needs data stops, and without it the same move passes on the dock the worktree had.
. "$(dirname "$0")/../lib.sh"
group "reset: a new item in the config of main"
need_main
branch=feat/smoke-reset
saved_config=$(mktemp)
cp .bay.yaml "$saved_config"
trap 'cp "$saved_config" .bay.yaml; rm -f "$saved_config"; remove_worktree $branch' EXIT

# The worktree is made with no dashboards item, then the config of main gets it back.
drop_dashboards_item
hide "$BAY" dock $branch --yes
cp "$saved_config" .bay.yaml

output=$("$BAY" reset $branch --keep-volumes --inherit dashboards=fresh --yes 2>&1) && exit_code=0 || exit_code=$?
exits "reset --keep-volumes to dashboards=fresh exits 0" 0 "$output"
contains "and the worktree starts the 4 dashboards" "11 of 12 containers up" "$("$BAY" start $branch 2>&1)"
hide "$BAY" reset $branch --keep-volumes --inherit dashboards=skip --yes
contains "reset --keep-volumes to dashboards=skip drops them" "7 of 8 containers up" "$("$BAY" start $branch 2>&1)"
output=$("$BAY" reset $branch --keep-volumes --inherit bundle=copy --yes 2>&1) && exit_code=0 || exit_code=$?
exits "reset --keep-volumes to bundle=copy exits 1: it needs data" 1 "$output"

ports_before=$("$BAY" env $branch | grep '^BAY_PORT_' | sort)
output=$("$BAY" reset $branch --inherit bundle=copy --yes 2>&1) && exit_code=0 || exit_code=$?
exits "reset to bundle=copy exits 0" 0 "$output"
check "and the worktree keeps its ports" "$ports_before" "$("$BAY" env $branch | grep '^BAY_PORT_' | sort)"
contains "and the state file has bundle=copy" '"bundle": "copy"' "$(cat "$(git -C ".worktrees/orbit-feat-smoke-reset" rev-parse --path-format=absolute --git-dir)/bay")"
finish
