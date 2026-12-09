package worktree

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// PickRef sets the ref and what git worktree add makes of it: the local branch, then the one of origin, then
// a new branch from the base. bay reset takes the commit the worktree has, with a detached HEAD too.
var PickRef = run.WorkflowStep{
	Label:    "worktree pick ref",
	ReadOnly: true,
	Run:      runPickRef,
}

func runPickRef(ctx context.Context, state *run.State) error {
	var err error
	state.Worktree.Ref, state.Worktree.Add, err = state.Hangar.PickRef(ctx, state.Worktree.Branch, state.Worktree.Path,
		state.Worktree.Reset)
	return err
}
