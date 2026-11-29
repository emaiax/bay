package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// WorktreeCheckSafe keeps bay undock off main. With --worktree and without --force it keeps a worktree with uncommitted
// changes or unpushed commits, unless prune found it merged.
type WorktreeCheckSafe struct{ pipeline.ReadOnly }

func (WorktreeCheckSafe) Label() string { return "worktree check safe" }

func (WorktreeCheckSafe) Run(ctx context.Context, st *bay.State) error {
	checkout := st.Stack.Checkout
	if checkout.Main() {
		return bay.Error{Message: "bay undock never removes main"}
	}
	if st.Worktree && !st.Force {
		changes, err := checkout.Changes(ctx)
		if err != nil {
			return err
		}
		if changes != "" {
			return bay.Errorf("%s has uncommitted changes:\n%s", checkout.Branch, changes)
		}
		if !st.Merged {
			unpushed, err := checkout.Unpushed(ctx)
			if err != nil {
				return err
			}
			if unpushed != "" {
				return bay.Errorf("%s has commits on no remote:\n%s", checkout.Branch, unpushed)
			}
		}
	}
	if st.DryRun {
		st.Workspace.Log.Plan("dry run: nothing removed")
	}
	return nil
}
