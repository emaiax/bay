package engine

import (
	"context"

	"github.com/emaiax/bay/internal/compose"
)

// docker compose always gets -p and COMPOSE_PROJECT_NAME, so an inherited value never selects the project.

// ComposeConfig reads no env_file of a service, so one that does not exist yet, as in the export of --dry-run, is no
// error.
func (d Docker) ComposeConfig(ctx context.Context, project, dir, file string, unset []string) (compose.Compose, error) {
	var args []string
	if file != "" {
		args = []string{"-f", file}
	}
	out, err := d.compose(ctx, project, dir, unset, append(args, "config", "--no-env-resolution", "--format", "json")...)
	if err != nil {
		return compose.Compose{}, err
	}
	return compose.Parse([]byte(out))
}

// PlainComposeConfig runs with no -p and no COMPOSE_PROJECT_NAME, so the project comes from the files.
func (d Docker) PlainComposeConfig(ctx context.Context, dir string) (compose.Compose, error) {
	out, err := d.run(ctx, dir, []env{{name: "COMPOSE_PROJECT_NAME", unset: true}}, "compose", "config", "--format", "json")
	if err != nil {
		return compose.Compose{}, err
	}
	return compose.Parse([]byte(out))
}

func (d Docker) compose(ctx context.Context, project, dir string, unset []string, args ...string) (string, error) {
	return d.run(ctx, dir, composeEnv(project, unset), append([]string{"compose", "-p", project}, args...)...)
}

// composeEnv sets the project of a Compose call and unsets the variables of unset, but for the ones it sets. It turns
// off the hints of the Docker CLI, which call an up that bay recovers from, as one that stops on a job, an error to
// fix, and would take the last lines of an error.
func composeEnv(project string, unset []string) []env {
	vars := []env{{name: "COMPOSE_PROJECT_NAME", value: project}, {name: "DOCKER_CLI_HINTS", value: "false"}}
	for _, name := range unset {
		if !changes(vars, name) {
			vars = append(vars, env{name: name, unset: true})
		}
	}
	return vars
}
