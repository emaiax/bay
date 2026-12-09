package dock

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CheckOverride checks that a plain docker compose in the worktree reads the override: a config with no
// project shows what a docker compose typed there gets
var CheckOverride = run.WorkflowStep{
	Label: "dock check override",
	Run:   runCheckOverride,
	// --dry-run wrote no override, so there is nothing to check
	Plan: func(context.Context, *run.State) error { return nil },
}

func runCheckOverride(ctx context.Context, state *run.State) error {
	override, err := state.Cargo.Override(ctx)
	if err != nil {
		return err
	}

	after, err := state.Hangar.Engine.PlainComposeConfig(ctx, state.Cargo.Dock.Path)
	if err != nil {
		return err
	}

	if problems := override.Problems(after); len(problems) > 0 {
		return bay.Error{Message: "Compose does not read " + state.Hangar.Repo.ComposeFiles().Override() + ":\n" +
			strings.Join(problems, "\n")}
	}

	return nil
}
