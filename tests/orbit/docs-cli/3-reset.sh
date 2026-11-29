# bay reset: a worktree made with no dashboards item, then the config of main gets it back.
. "$(dirname "$0")/../lib.sh"
hide docker compose -p orbit up -d
saved_config=$(mktemp)
cp .bay.yaml "$saved_config"
trap 'cp "$saved_config" .bay.yaml; rm -f "$saved_config"' EXIT
drop_dashboards_item
hide run_bay dock feat/warp-drive --yes
cp "$saved_config" .bay.yaml
run_bay reset feat/warp-drive --keep-volumes --yes
run_bay reset feat/warp-drive --keep-volumes --inherit dashboards=fresh --yes
run_bay start feat/warp-drive
run_bay reset feat/warp-drive --keep-volumes --inherit dashboards=skip --yes
run_bay start feat/warp-drive
run_bay ps feat/warp-drive
run_bay reset feat/warp-drive --keep-volumes --inherit bundle=copy --yes
run_bay reset feat/warp-drive --inherit bundle=copy --yes
