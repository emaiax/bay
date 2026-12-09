# The commands of the events dock and undock: infra, in mode share, registers the callback of each worktree with the
# customs of main and removes it on undock, so the list of customs ends as it began.
. "$(dirname "$0")/../lib.sh"
group "hooks: after.share registers the worktree, before.undock removes it"
need_main
branch=feat/smoke-hooks
saved_config=$(mktemp)
export ORBIT_CALLBACKS
ORBIT_CALLBACKS=$(mktemp)
cp .bay.yaml "$saved_config"
trap 'cp "$saved_config" .bay.yaml; rm -f "$saved_config" "$ORBIT_CALLBACKS"; remove_worktree $branch' EXIT

# customs of main knows its own callback, and each worktree adds its own.
echo "main http://localhost:18080/auth/callback" > "$ORBIT_CALLBACKS"
callback='$BAY_NAME http://$BAY_HOST:$BAY_PORT_SOL_3000/auth/callback'
awk -v cb="$callback" '{ print }
  /^      names: \[customs, comms, hangar, cartographer\]/ {
    print "      after:"
    print "        share: echo \"" cb "\" >> \"$ORBIT_CALLBACKS\""
    print "      before:"
    print "        undock: grep -vxF \"" cb "\" \"$ORBIT_CALLBACKS\" > \"$ORBIT_CALLBACKS.new\"; mv \"$ORBIT_CALLBACKS.new\" \"$ORBIT_CALLBACKS\""
  }' .bay.yaml > .bay.yaml.tmp
mv .bay.yaml.tmp .bay.yaml
before=$(cat "$ORBIT_CALLBACKS")

hide "$BAY" dock $branch --yes
sol_port=$("$BAY" env $branch | sed -n 's/^BAY_PORT_SOL_3000=//p')
registered="feat-smoke-hooks http://feat-smoke-hooks.orbit.localhost:$sol_port/auth/callback"
check "bay dock registers the worktree after main" "$before
$registered" "$(cat "$ORBIT_CALLBACKS")"

contains "bay undock --dry-run plans the command" "would run infra.before:undock" "$("$BAY" undock $branch --dry-run 2>&1)"
# With the worktree left out of the list, a reset that ran the commands would add it back.
echo "$before" > "$ORBIT_CALLBACKS"
hide "$BAY" reset $branch --skip-hooks --yes
check "bay reset --skip-hooks runs no command" "$before" "$(cat "$ORBIT_CALLBACKS")"
echo "$registered" >> "$ORBIT_CALLBACKS"
hide "$BAY" reset $branch --yes
check "bay reset removes the callback, then adds it again" "$before
$registered" "$(cat "$ORBIT_CALLBACKS")"

output=$("$BAY" undock $branch --remove-worktree 2>&1) && exit_code=0 || exit_code=$?
exits "bay undock exits 0" 0 "$output"
check "and the list of customs ends as it began" "$before" "$(cat "$ORBIT_CALLBACKS")"
finish
