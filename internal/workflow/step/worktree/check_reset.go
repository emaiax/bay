package worktree

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CheckReset keeps bay reset off main and keeps the worktree it makes again, so bay dock adopts it by its path
// with its dock, its offset, its project and its base, whatever branch it has checked out now.
var CheckReset = run.WorkflowStep{
	Label:    "worktree check reset",
	ReadOnly: true,
	Run:      runCheckReset,
}

func runCheckReset(_ context.Context, state *run.State) error {
	dock := state.Cargo.Dock
	if dock.IsMain() {
		return bay.ErrResetMain
	}
	state.Worktree.Reset, state.Worktree.Branch = &dock, dock.Branch
	return nil
}
