package worktree

import (
	"context"
	"fmt"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CheckRef checks that the ref does not commit the override that bay writes.
var CheckRef = run.WorkflowStep{
	Label:    "worktree check ref",
	ReadOnly: true,
	Run:      runCheckRef,
}

func runCheckRef(ctx context.Context, state *run.State) error {
	override := state.Hangar.Repo.ComposeFiles().Override()
	tracked, err := state.Hangar.Repo.Tracks(ctx, state.Worktree.Ref, override)
	if err != nil || !tracked {
		return err
	}
	return bay.Error{Message: fmt.Sprintf("%s commits %s, which bay writes. Untrack it with: git rm --cached %s",
		state.Worktree.Ref, override, override)}
}
