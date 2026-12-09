# bay dock and bay run with the modes of the config: the worktree runs its own apps and reaches main for the rest.
. "$(dirname "$0")/../lib.sh"
group "worktree: bay run with the modes of the config"
need_main
branch=feat/smoke-wt
project=orbit-feat-smoke-wt
trap 'remove_worktree $branch' EXIT

output=$("$BAY" dock $branch --dry-run --yes 2>&1)
contains "the dry run says it creates nothing" "dry run: nothing created" "$output"
check "the dry run makes no worktree" no "$(worktree_exists $project)"

output=$("$BAY" run $branch --yes 2>&1) && exit_code=0 || exit_code=$?
exits "bay run exits 0" 0 "$output"
contains "the worktree runs 7 of its 8 containers" "7 of 8 containers up" "$output"
contains "probe is the one that exited, with 0" "Exited: probe (0)" "$output"

sol_port=$("$BAY" env $branch | sed -n 's/^BAY_PORT_SOL_3000=//p')
check "the portal of the worktree calls the sol of the worktree" "API_URL=http://localhost:$sol_port" \
  "$(grep '^API_URL=' .worktrees/$project/apps/portal/.env)"
check "the .env.local of the portal comes from its tracked sample, with the port of the worktree" \
  "API_URL=http://localhost:$sol_port" "$(grep '^API_URL=' .worktrees/$project/apps/portal/.env.local)"
# terra. with the dot: busybox nslookup tries only the search domain of the host, which a CI runner has.
check "sol of the worktree resolves terra of main" 0 \
  "$(hide docker compose -p $project exec -T sol nslookup terra. && echo 0 || echo 1)"
check "terra runs only in main" "" "$(docker compose -p $project ps -q terra)"
contains "print-urls lists sol on its port" ":$sol_port" "$("$BAY" print-urls $branch)"
dock=$("$BAY" env $branch | sed -n 's/^BAY_DOCK=//p')
check "env of its dock number is env of its branch" "$("$BAY" env $branch)" "$("$BAY" env "$dock")"

# A worktree that git made, which bay has no state file for.
hide git worktree add -q .worktrees/smoke-plain -b feat/smoke-plain
hide git worktree add -q --detach .worktrees/smoke-loose
output=$("$BAY" ls --all 2>&1)
contains "bay ls --all lists the worktree of git with no dock" "-       feat/smoke-plain" "$output"
contains "bay ls --all still lists the docked worktree" "$branch" "$output"
contains "bay ls --all names a detached worktree by its commit and folder" "(detached $(git rev-parse --short=7 HEAD)) smoke-loose" "$output"
contains "bay ls marks main when it runs in main" "* main" "$output"
check "bay ls in the worktree marks its row" 1 "$(cd .worktrees/$project && "$BAY" ls | grep -c "^\* [0-9]")"
lacks "bay ls leaves it out" "feat/smoke-plain" "$("$BAY" ls 2>&1)"
hide git worktree remove .worktrees/smoke-loose
hide git worktree remove .worktrees/smoke-plain
hide git branch -D feat/smoke-plain
finish
