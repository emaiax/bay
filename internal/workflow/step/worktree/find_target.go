package worktree

import (
	"context"
	"errors"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// FindTarget sets the directory of the worktree, adopting one that has the branch wherever it is. It runs first,
// so a bad name or target fails before the fetch and the questions.
var FindTarget = run.WorkflowStep{
	Label:    "worktree find target",
	ReadOnly: true,
	Run:      runFindTarget,
}

func runFindTarget(ctx context.Context, state *run.State) error {
	target, err := state.Hangar.Target(ctx, state.Worktree.Branch, state.Worktree.Reset)
	if docked, ok := errors.AsType[bay.AlreadyDockedError](err); ok {
		docked.Path = state.Console.Tilde(docked.Path)
		return bay.Error{Message: docked.Error()}
	}
	if err != nil {
		return err
	}
	state.Worktree.Path, state.Worktree.Adopt = target.Path, target.Adopt
	return nil
}
