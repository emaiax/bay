# A volume in mode share that main does not have: bay stops before it changes anything, as Compose would fail only at
# the up. Main loses sol_bundle by removing sol and fleet, its only users, and gets both back at the end.
. "$(dirname "$0")/../lib.sh"
group "share: a volume in mode share that main lacks"
need_main
branch=feat/smoke-share
project=orbit-feat-smoke-share
trap 'need_main; remove_worktree $branch; remove_worktree feat/smoke-share-new' EXIT

output=$("$BAY" dock $branch --yes 2>&1) && exit_code=0 || exit_code=$?
exits "bay dock exits 0 while main has the volume" 0 "$output"

hide docker compose -p orbit rm -sf sol fleet
hide docker volume rm orbit_sol_bundle
message="volume orbit_sol_bundle of main does not exist, so bundle cannot share it"
before=$(container_states orbit)

output=$("$BAY" start $branch --yes 2>&1) && exit_code=0 || exit_code=$?
exits "bay start exits 1" 1 "$output"
contains "bay start names the volume and the item" "$message" "$output"
check "bay start started nothing in the worktree" "" "$(docker compose -p $project ps -aq)"
check "bay start leaves main as it was" "$before" "$(container_states orbit)"

output=$("$BAY" run feat/smoke-share-new --yes 2>&1) && exit_code=0 || exit_code=$?
exits "bay run exits 1" 1 "$output"
contains "bay run names the volume and the item" "$message" "$output"
check "bay run makes no worktree" no "$(worktree_exists orbit-feat-smoke-share-new)"
check "bay run leaves main as it was" "$before" "$(container_states orbit)"
finish
