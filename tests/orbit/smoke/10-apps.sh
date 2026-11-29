# A front end branch: the worktree runs the front ends and the outposts, and shares the api, the workers, the queue
# and the databases of main.
. "$(dirname "$0")/../lib.sh"
group "apps: a front end dock shares the api of main"
need_main
branch=feat/smoke-apps
project=orbit-feat-smoke-apps
trap 'remove_worktree $branch' EXIT

output=$("$BAY" run $branch --yes --inherit api=share --inherit workers=share --inherit queue=share \
  --inherit front=fresh --inherit outposts=fresh 2>&1) && exit_code=0 || exit_code=$?
exits "bay run exits 0" 0 "$output"
contains "the worktree runs the 3 front ends and the 5 outposts" "8 of 8 containers up" "$output"
check "sol runs only in main" "" "$(docker compose -p $project ps -q sol)"
check "launchpad runs only in main" "" "$(docker compose -p $project ps -q launchpad)"
contains "the portal of the worktree calls the sol of main" "API_URL=http://localhost:13000" \
  "$(grep '^API_URL=' .worktrees/$project/apps/portal/.env)"
# sol. and proxima. with the dot: busybox nslookup tries only the search domain of the host, which a CI runner has.
check "portal of the worktree resolves sol of main" 0 \
  "$(hide docker compose -p $project exec -T portal nslookup sol. && echo 0 || echo 1)"
check "an outpost of the worktree resolves its colony of main" 0 \
  "$(hide docker compose -p $project exec -T proxima-outpost nslookup proxima. && echo 0 || echo 1)"
finish
