# The first half of the orbit examples: dock, start, ps, print-urls, inspect, env, exec, link, ls, switch and stop.
. "$(dirname "$0")/../lib.sh"
echo "## 0 main up"; hide docker compose -p orbit up -d; docker compose -p orbit ps --format '{{.State}}' | sort | uniq -c
echo "## 1 dock"
run_bay dock feat/warp-drive --dry-run --yes
run_bay dock feat/warp-drive --yes
run_bay dock . --yes
run_bay dock develop --yes
run_bay dock feat/warp-drive --yes
echo "## 2 start ps urls"
run_bay start feat/warp-drive
sleep 20
run_bay ps feat/warp-drive
run_bay ps feat/warp-drive --share
run_bay print-urls feat/warp-drive
run_bay print-urls develop
run_bay print-urls 1
echo "## 3 inspect env exec"
run_bay inspect feat/warp-drive
run_bay inspect feat/warp-drive --json
run_bay inspect 0
run_bay env feat/warp-drive
run_bay env feat/warp-drive --export
run_bay exec feat/warp-drive -- sh -c 'echo $COMPOSE_PROJECT_NAME $BAY_PORT_SOL_3000'
echo "## 4 link ls"
run_bay link feat/warp-drive
run_bay ls --modes --volumes
run_bay ls --path
run_bay switch feat/warp-drive
run_bay switch 0
hide docker stop orbit-feat-warp-drive-sol-1
run_bay ls --containers
echo "## 5 stop ls ps"
run_bay stop feat/warp-drive
run_bay events feat/warp-drive --since 30s --until 0s
# Two worktrees that git made, which bay has no state file for: one on a branch, one on a detached HEAD.
hide git worktree add -q .worktrees/sketch -b feat/sketch
hide git worktree add -q --detach .worktrees/probe-a
run_bay ls --all
run_bay switch feat/sketch
# From inside the worktree, its row is the one with *.
(cd .worktrees/orbit-feat-warp-drive && run_bay ls)
hide git worktree remove .worktrees/probe-a
hide git worktree remove .worktrees/sketch
hide git branch -D feat/sketch
run_bay ps feat/warp-drive
