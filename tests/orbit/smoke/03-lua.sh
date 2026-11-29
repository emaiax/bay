# A worktree with fresh databases and archive, restored from lua instead of copied from main.
. "$(dirname "$0")/../lib.sh"
group "lua: fresh databases and archive restored from the snapshot"
need_main

branch=feat/smoke-lua
project=orbit-feat-smoke-lua
trap 'remove_worktree $branch' EXIT

output=$("$BAY" run $branch --yes --inherit db=fresh --inherit db_data=fresh --inherit archive=fresh 2>&1) && exit_code=0 || exit_code=$?

exits "bay run exits 0" 0 "$output"
contains "terra_data comes from lua" "restored terra_data" "$output"
contains "archive_data comes from lua" "restored archive_data" "$output"
contains "only 003 is left to apply" "applied 003_add_frontier_worlds" "$output"
lacks "001 is in the snapshot already" "applied 001_add_outposts" "$output"
contains "the worktree runs 14 of its 15 containers" "14 of 15 containers up" "$output"
eventually "trappist of the worktree replicates the 13 worlds" 13 worlds $project trappist
check "the archive holds a chart per world of the snapshot" 8 "$(docker run --rm -v ${project}_archive_data:/archive busybox sh -c 'ls /archive/orbit-charts/worlds | wc -l' | tr -d ' ')"

output=$(cd .worktrees/$project && COMPOSE_PROJECT_NAME=$project just restore-db-snapshot 2>&1) && exit_code=0 || exit_code=$?

exits "a second restore exits 1" 1 "$output"
contains "and says why" "terra_data is not empty" "$output"
finish
