package worktree

import (
	"context"
	"fmt"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CheckBranch checks that the branch is free in every worktree but the one bay adopts. It needs no ref, so it
// runs before the fetch and the questions.
var CheckBranch = run.WorkflowStep{
	Label:    "worktree check branch",
	ReadOnly: true,
	Run:      runCheckBranch,
}

func runCheckBranch(ctx context.Context, state *run.State) error {
	if state.Worktree.Adopt {
		return nil
	}
	holder, err := state.Hangar.Repo.Holder(ctx, state.Worktree.Branch)
	if err != nil || holder == "" {
		return err
	}
	return bay.Error{Message: fmt.Sprintf("%s is checked out in %s. Work there, or use another branch", state.Worktree.Branch, holder)}
}
