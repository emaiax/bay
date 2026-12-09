# The second half: run, a worktree outside the repo, stop and start of main, undock and prune.
. "$(dirname "$0")/../lib.sh"
# The worktree of feat/star-map lives outside the repo, so orbit-reset never removes it.
trap 'git worktree remove --force ~/code/orbit-star-map 2>/dev/null; git branch -q -D feat/star-map 2>/dev/null || true' EXIT
echo "## 6 run"
run_bay run feat/colony-ship --inherits db=fresh,db_data=copy --yes
run_bay run feat/x --dry-run --yes
echo "## 7 star-map"
git worktree add -q -b feat/star-map ~/code/orbit-star-map
run_bay dock feat/star-map --yes
run_bay ps feat/star-map
echo "## 8 stop/start develop"
run_bay stop develop
run_bay start develop
echo "## 9 undock"
run_bay undock feat/star-map --dry-run
run_bay undock feat/star-map
run_bay undock feat/warp-drive --remove-worktree --dry-run
run_bay undock feat/warp-drive --remove-worktree
echo "## 10 prune"
git -C .worktrees/orbit-feat-colony-ship commit -q --allow-empty -m "colony ship"
git -C .worktrees/orbit-feat-colony-ship push -q -u origin feat/colony-ship
git merge -q --no-ff -m "merge feat/colony-ship" feat/colony-ship
run_bay prune
run_bay prune --yes
run_bay ls
