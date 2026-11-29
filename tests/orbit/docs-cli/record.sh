#!/usr/bin/env bash
# Records the orbit examples of docs/cli: resets orbit, runs the three scripts into logs, then write.go replaces the
# section "Example with orbit" of each command file with what they printed.
# Usage: record.sh [--verbose]. --verbose prints the resets and the scripts as they run, with the output they hide.
set -euo pipefail
case "${1:-}" in
  "") verbose=false ;;
  --verbose) verbose=true; export ORBIT_VERBOSE=1 ;;
  *) echo "usage: record.sh [--verbose]" >&2; exit 2 ;;
esac
docs_cli_dir=$(cd "$(dirname "$0")" && pwd)
export DOCS_CLI_LOGS=${DOCS_CLI_LOGS:-$(mktemp -d)}

# Without --verbose, each reset goes to orbit-reset.log beside the logs of the scripts, so a failure keeps its output.
reset_orbit() {
  if $verbose; then
    (cd "$docs_cli_dir/../../.." && just --yes orbit-reset)
  else
    (cd "$docs_cli_dir/../../.." && just --yes orbit-reset) >> "$DOCS_CLI_LOGS/orbit-reset.log" 2>&1 ||
      { echo "docs-cli: orbit-reset failed, see $DOCS_CLI_LOGS/orbit-reset.log" >&2; return 1; }
  fi
}
# The scripts leave stacks and a worktree up, so reset again on exit, also when one of them fails.
trap reset_orbit EXIT
reset_orbit
for script in 1-lifecycle 2-run-undock-prune 3-reset; do
  echo "docs-cli: $script"
  if $verbose; then
    # stderr skips the log: it holds what the scripts hide, which write.go must not read as a run
    bash "$docs_cli_dir/$script.sh" | tee "$DOCS_CLI_LOGS/$script.log"
  else
    bash "$docs_cli_dir/$script.sh" > "$DOCS_CLI_LOGS/$script.log" 2>&1
  fi
done
(cd "$docs_cli_dir/../../.." && just docs-cli-write "$DOCS_CLI_LOGS")
echo "docs-cli: logs in $DOCS_CLI_LOGS"
