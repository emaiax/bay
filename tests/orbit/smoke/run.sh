#!/usr/bin/env bash
# Runs every smoke group in order, or the groups named: run.sh [--verbose] [stack] [worktree] [lua] [reset] [cleanup] [hooks] [dotenv] [share] [docks] [apps].
# Stops at the first group that fails, and resets orbit on exit. --verbose shows the output that the groups hide.
set -euo pipefail
smoke_dir=$(cd "$(dirname "$0")" && pwd)
groups=()
for arg in "$@"; do
  if [ "$arg" = --verbose ]; then export ORBIT_VERBOSE=1; else groups+=("$arg"); fi
done
[ ${#groups[@]} -gt 0 ] || groups=(stack worktree lua reset cleanup hooks dotenv share docks apps)
group_files=()
for group_name in "${groups[@]}"; do
  group_file=$(ls "$smoke_dir"/[0-9][0-9]-"$group_name".sh 2>/dev/null) || { echo "smoke: no group $group_name" >&2; exit 2; }
  group_files+=("$group_file")
done

reset_orbit() {
  if [ "${ORBIT_VERBOSE:-}" = 1 ]; then
    (cd "$smoke_dir/../../.." && just --yes orbit-reset)
  else
    local output
    output=$(cd "$smoke_dir/../../.." && just --yes orbit-reset 2>&1) ||
      { echo "smoke: orbit-reset failed:" >&2; printf '%s\n' "$output" >&2; return 1; }
  fi
}
# The groups start main and leave it up, so reset on exit, also when a group fails.
trap reset_orbit EXIT
for group_file in "${group_files[@]}"; do
  bash "$group_file"
done
echo "smoke: ${#groups[@]} group(s) passed"
