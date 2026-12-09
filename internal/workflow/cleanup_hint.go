package workflow

import (
	"context"
	"errors"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/workflow/run"
)

// previewed runs bay dock or bay reset under DockCleanupHint. Under --dry-run the files of the ref go to a temporary
// directory, the preview that Compose and the cargo read.
func previewed(ctx context.Context, state *run.State, inner func() error) error {
	return DockCleanupHint(ctx, state, func() error {
		if !state.DryRun {
			return inner()
		}
		return bay.InPreview(func(dir string) error {
			state.Worktree.Preview = dir
			return inner()
		})
	})
}

// DockCleanupHint runs bay dock, bay run or bay reset, and gives an error the command that cleans up what it left,
// as bay.Failed.Hint decides
func DockCleanupHint(ctx context.Context, state *run.State, inner func() error) error {
	err := inner()
	if err == nil || errors.Is(err, context.Canceled) {
		return err
	}
	failed := bay.Failed{Cargo: state.Cargo, Branch: state.Worktree.Branch, Adopt: state.Worktree.Adopt,
		Reset: state.Worktree.Reset, Released: state.Worktree.Released}
	return failed.Hint(ctx, err)
}
