# Shared by the smoke groups and the docs-cli recorder: the paths, bay as the docs print it, and the checks.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
ORBIT=$ROOT/scenario/orbit
BAY=$ROOT/bin/bay
unset COMPOSE_PROJECT_NAME
export NO_COLOR=1
cd "$ORBIT"

# Runs bay and prints it as docs/cli shows it: the command, its output, its exit code, ~/code/bay for the checkout it
# runs from, as a path or as bay writes it with ~, and ~ for $HOME. A failure of bay is part of the record.
run_bay() {
  local output exit_code
  echo "\$ bay $*"
  output=$("$BAY" "$@" 2>&1) && exit_code=0 || exit_code=$?
  [ -z "$output" ] || printf '%s\n' "$output" | sed -e "s#~${ROOT#"$HOME"}#~/code/bay#g" -e "s#$ROOT#~/code/bay#g" -e "s#$HOME#~#g"
  echo "[exit $exit_code]"
  echo
}

FAILED_CHECKS=0

# hide COMMAND...: runs COMMAND without its output. With ORBIT_VERBOSE=1, which --verbose sets, the output goes to
# stderr instead: the screen, and never the logs of docs-cli, which keep only what the docs print.
hide() { if [ "${ORBIT_VERBOSE:-}" = 1 ]; then "$@" >&2; else "$@" >/dev/null 2>&1; fi; }

group() { echo "== $1"; }

pass() { echo "  ok    $1"; }

fail() {
  local description=$1 expected=$2 actual=$3
  echo "  FAIL  $description"
  echo "        expected: $expected"
  echo "        got:      $actual"
  FAILED_CHECKS=$((FAILED_CHECKS + 1))
}

# check DESCRIPTION EXPECTED ACTUAL
check() {
  local description=$1 expected=$2 actual=$3
  if [ "$expected" = "$actual" ]; then pass "$description"; else fail "$description" "$expected" "$actual"; fi
}

# contains DESCRIPTION TEXT OUTPUT: OUTPUT has TEXT somewhere
contains() {
  local description=$1 text=$2 output=$3
  case "$output" in
    *"$text"*) pass "$description" ;;
    *) fail "$description" "a line with: $text" "$(printf '%s' "$output" | tail -n 3)" ;;
  esac
}

# lacks DESCRIPTION TEXT OUTPUT: OUTPUT has no TEXT anywhere
lacks() {
  local description=$1 text=$2 output=$3
  case "$output" in
    *"$text"*) fail "$description" "no line with: $text" "$(printf '%s' "$output" | grep -F -- "$text")" ;;
    *) pass "$description" ;;
  esac
}

# eventually DESCRIPTION EXPECTED COMMAND...: runs COMMAND once a second, for up to 30 seconds, until it prints EXPECTED
eventually() {
  local description=$1 expected=$2 actual=
  shift 2
  for _ in $(seq 30); do
    actual=$("$@" 2>&1 || true)
    [ "$actual" = "$expected" ] && break
    sleep 1
  done
  check "$description" "$expected" "$actual"
}

# Ends a smoke group: exit 1 when any of its checks failed.
finish() {
  if [ "$FAILED_CHECKS" -gt 0 ]; then
    echo "$FAILED_CHECKS check(s) failed"
    exit 1
  fi
}

# worlds PROJECT SERVICE: the rows of the table worlds in one database of a project.
worlds() {
  local project=$1 service=$2
  docker compose -p "$project" exec -T "$service" psql -U postgres -d orbit -tAc "SELECT count(*) FROM worlds"
}

# container_states PROJECT: the containers of a project counted by state, as "exited=1 running=29".
container_states() {
  local project=$1
  docker compose -p "$project" ps -a --format '{{.State}}' | sort | uniq -c | awk '{print $2 "=" $1}' | paste -sd' ' -
}

# The orbit repo of bay, with main up. It leaves alone what already runs.
need_main() {
  [ -d "$ORBIT/.git" ] || (cd "$ROOT" && hide just orbit-init)
  hide docker compose -p orbit up -d
}

# remove_worktree BRANCH: the worktree of BRANCH and everything bay made for it, in whatever state it is.
remove_worktree() { hide "$BAY" undock "$1" --remove-worktree --force || true; }

# Takes the dashboards item out of .bay.yaml, so a worktree made now gets it later through bay reset.
drop_dashboards_item() {
  awk '/^    # the parts catalogs/ { skip = 1 } /^  volumes:/ { skip = 0 } !skip' .bay.yaml > .bay.yaml.tmp
  mv .bay.yaml.tmp .bay.yaml
}

# worktree_exists PROJECT: yes when .worktrees/PROJECT exists, no otherwise.
worktree_exists() { if [ -d ".worktrees/$1" ]; then echo yes; else echo no; fi; }
