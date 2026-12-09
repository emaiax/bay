package dock

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// WarnBroken warns of each worktree that bay ls skipped, such as one whose state file is broken.
var WarnBroken = run.WorkflowStep{
	Label:    "dock warn broken",
	ReadOnly: true,
	Run:      runWarnBroken,
}

func runWarnBroken(_ context.Context, state *run.State) error {
	for _, broken := range state.Listing.Broken {
		state.Console.Warn("skipped " + broken)
	}
	return nil
}
