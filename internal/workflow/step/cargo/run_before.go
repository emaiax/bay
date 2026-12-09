package cargo

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// RunBefore runs the before commands of each cargo for dock, then for its mode. It runs once the worktree exists
// and before bay brings any cargo, so a failure stops bay dock before it touches main.
var RunBefore = run.WorkflowStep{
	Label: "cargo run before",
	Run:   runRunBefore,
	Plan:  planRunBefore,
}

func runRunBefore(ctx context.Context, state *run.State) error {
	return runHooks(ctx, state, false, "dock", false)
}

func planRunBefore(_ context.Context, state *run.State) error {
	return planHooks(state, false, "dock")
}
