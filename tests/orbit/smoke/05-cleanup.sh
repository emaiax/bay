# bay stop, start, undock and prune leave nothing of a worktree behind.
. "$(dirname "$0")/../lib.sh"
group "cleanup: stop, start, undock and prune"
need_main
branch=feat/smoke-undock
project=orbit-feat-smoke-undock
merged_branch=feat/smoke-merged
merged_project=orbit-feat-smoke-merged
trap 'remove_worktree $branch; remove_worktree $merged_branch' EXIT

hide "$BAY" run $branch --yes
hide "$BAY" stop $branch
check "stop keeps the 8 containers, stopped" "exited=8" "$(container_states $project)"
contains "start runs them again" "7 of 8 containers up" "$("$BAY" start $branch 2>&1)"
output=$("$BAY" undock $branch --remove-worktree 2>&1) && exit_code=0 || exit_code=$?
exits "undock --remove-worktree exits 0" 0 "$output"
check "undock removes the worktree" no "$(worktree_exists $project)"

# prune removes a worktree whose branch is pushed and merged into develop.
hide "$BAY" dock $merged_branch --yes
git -C .worktrees/$merged_project commit -q --allow-empty -m "smoke"
git -C .worktrees/$merged_project push -q -u origin $merged_branch
git merge -q --no-ff -m "merge $merged_branch" $merged_branch
output=$("$BAY" prune --yes 2>&1) && exit_code=0 || exit_code=$?
exits "prune --yes exits 0" 0 "$output"
check "prune removes the merged worktree" no "$(worktree_exists $merged_project)"

check "no project of the smoke is left" "" "$(docker compose ls -aq | grep '^orbit-feat-smoke-' || true)"
check "no volume of the smoke is left" "" "$(docker volume ls -q | grep '^orbit-feat-smoke-' || true)"
check "no network of the smoke is left" "" "$(docker network ls --format '{{.Name}}' | grep '^orbit-feat-smoke-' || true)"
finish
