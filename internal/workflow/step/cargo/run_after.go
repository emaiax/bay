package cargo

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// RunAfter runs the after commands of each cargo for its mode, then for dock. It runs last, so a migration finds
// the copied volume and the network.
var RunAfter = run.WorkflowStep{
	Label: "cargo run after",
	Run:   runRunAfter,
	Plan:  planRunAfter,
}

func runRunAfter(ctx context.Context, state *run.State) error {
	return runHooks(ctx, state, true, "dock", false)
}

func planRunAfter(_ context.Context, state *run.State) error {
	return planHooks(state, true, "dock")
}
