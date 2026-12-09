package cli

import (
	"context"
	"fmt"

	"github.com/emaiax/bay/internal/bay"
)

// runInit writes the first config of the repo, a draft from docker compose config in main: .bay.yaml, or with
// --global ~/.config/bay/<repo>.yaml. It refuses when a config exists, and --dry-run prints the draft instead.
func runInit(runner *runner, ctx context.Context, opts *options, _ []string) error {
	runner.log.Level = logLevel(opts.bools["verbose"], opts.bools["debug"], opts.bools["quiet"], "info")
	repo, err := bay.FindRepo(ctx, runner.deps.Cwd, runner.deps.Environ())
	if err != nil {
		return bay.Error{Message: err.Error()}
	}
	path, err := repo.InitPath(runner.deps.Home, opts.bools["global"])
	if err != nil {
		return err
	}
	eng, err := runner.engine("docker")
	if err != nil {
		return err
	}
	draft, err := repo.DraftConfig(ctx, eng)
	if err != nil {
		return err
	}
	if opts.bools["dry-run"] {
		_, err := fmt.Fprint(runner.deps.Out, draft.Text)
		return err
	}
	if err := bay.WriteDraft(path, draft); err != nil {
		return err
	}
	_, err = fmt.Fprintf(runner.deps.Out, "wrote %s: %d services and %d volumes in mode fresh. Set the mode of each one, "+
		"then run bay dock <branch>\n", path, draft.Services, draft.Volumes)
	return err
}
