package worktree

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// FetchOrigin runs git fetch origin, so PickRef sees the branches of origin. It changes only the
// remote-tracking refs.
var FetchOrigin = run.WorkflowStep{
	Label:    "worktree fetch origin",
	ReadOnly: true,
	Run:      runFetchOrigin,
}

func runFetchOrigin(ctx context.Context, state *run.State) error {
	return state.Hangar.Repo.Fetch(ctx, false)
}
