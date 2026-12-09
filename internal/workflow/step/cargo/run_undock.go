package cargo

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// RunBeforeUndock runs the before.undock commands of each cargo before the containers go, so a failure stops bay
// undock before it removes anything. With --force a failure is a warning.
var RunBeforeUndock = run.WorkflowStep{
	Label: "cargo run before undock",
	Run:   runRunBeforeUndock,
	Plan:  planRunBeforeUndock,
}

func runRunBeforeUndock(ctx context.Context, state *run.State) error {
	return runHooks(ctx, state, false, "undock", state.Force)
}

func planRunBeforeUndock(_ context.Context, state *run.State) error {
	return planHooks(state, false, "undock")
}

// RunAfterUndock runs the after.undock commands of each cargo once the project is gone and before the worktree
// is. A failure is a warning: the stack is gone, and a retry would run before.undock on nothing.
var RunAfterUndock = run.WorkflowStep{
	Label: "cargo run after undock",
	Run:   runRunAfterUndock,
	Plan:  planRunAfterUndock,
}

func runRunAfterUndock(ctx context.Context, state *run.State) error {
	return runHooks(ctx, state, true, "undock", true)
}

func planRunAfterUndock(_ context.Context, state *run.State) error {
	return planHooks(state, true, "undock")
}
