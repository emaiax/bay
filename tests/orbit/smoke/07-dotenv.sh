# A variable of the shell that the .env of the worktree also sets: the containers of the worktree get the .env, as
# with a direnv of main that exports it. The branch adds the variable to sol, and a root .env item writes it.
. "$(dirname "$0")/../lib.sh"
group "dotenv: the .env of the worktree beats the shell of bay"
need_main
branch=feat/smoke-dotenv
project=orbit-feat-smoke-dotenv
saved_config=$(mktemp) saved_env=$(mktemp)
cp .bay.yaml "$saved_config"
# A root .env of main, gitignored, comes back as it was.
had_env=no
if [ -e .env ]; then cp .env "$saved_env" && had_env=yes; fi
trap 'cp "$saved_config" .bay.yaml; if [ $had_env = yes ]; then cp "$saved_env" .env; else rm -f .env; fi
  rm -f "$saved_config" "$saved_env"; remove_worktree $branch; try git branch -D $branch || true' EXIT

# The branch reads ORBIT_HOST in the environment of sol, which main does not.
scratch=$(mktemp -d)
hide git worktree add -q "$scratch" -b $branch develop
awk '{ print } /^  sol:$/ { print "    environment:"; print "      ORBIT_HOST: ${ORBIT_HOST:-none}" }' \
  "$scratch/docker-compose.yml" > "$scratch/docker-compose.yml.tmp"
mv "$scratch/docker-compose.yml.tmp" "$scratch/docker-compose.yml"
hide git -C "$scratch" -c user.name=smoke -c user.email=smoke@orbit commit -qam "sol reads ORBIT_HOST"
hide git worktree remove "$scratch"

echo "ORBIT_HOST=orbit.localhost" > .env
awk '{ print }
  /^  files:$/ {
    print "    root-env:"
    print "      name: .env"
    print "      mode: copy"
    print "      dotenv: true"
    print "      vars:"
    print "        ORBIT_HOST: $BAY_HOST"
  }' .bay.yaml > .bay.yaml.tmp
mv .bay.yaml.tmp .bay.yaml

output=$(ORBIT_HOST=orbit.localhost "$BAY" run $branch --yes 2>&1) && exit_code=0 || exit_code=$?
exits "bay run exits 0" 0 "$output"
check "sol of the worktree gets ORBIT_HOST of its .env" "ORBIT_HOST=feat-smoke-dotenv.orbit.localhost" \
  "$(docker inspect "$project-sol-1" --format '{{range .Config.Env}}{{println .}}{{end}}' | grep '^ORBIT_HOST=')"
finish
