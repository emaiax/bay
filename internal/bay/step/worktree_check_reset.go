package step

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// WorktreeCheckReset keeps bay reset off main and keeps the checkout it makes again, so bay dock adopts it by its path
// with its dock, its offset, its project and its base, whatever branch it has checked out now.
type WorktreeCheckReset struct{ pipeline.ReadOnly }

func (WorktreeCheckReset) Label() string { return "worktree check reset" }

func (WorktreeCheckReset) Run(_ context.Context, st *bay.State) error {
	checkout := st.Stack.Checkout
	if checkout.Main() {
		return bay.Error{Message: "main has no state file: bay reset works on a worktree"}
	}
	st.Reset, st.Branch = &checkout, checkout.Branch
	return nil
}

// CargoConfirmDrop asks before bay reset removes the containers and the volumes of the worktree, once every check of
// bay dock passed, and keeps the volumes it named for CargoDropVolumes.
type CargoConfirmDrop struct{ pipeline.ReadOnly }

func (CargoConfirmDrop) Label() string { return "cargo confirm drop" }

func (CargoConfirmDrop) Run(ctx context.Context, st *bay.State) error {
	// The files CargoDropFiles reads fail here, on a bad target of a pair, before anything is removed.
	if err := eachChangedFile(ctx, st, func(string, string, string) error { return nil }); err != nil {
		return err
	}
	if st.DryRun {
		st.Workspace.Log.Plan("dry run: nothing removed")
		return nil
	}
	volumes, err := projectVolumes(ctx, st)
	if err != nil {
		return err
	}
	branch := st.Stack.Checkout.Branch
	question := "bay reset removes the containers of " + branch
	if len(volumes) > 0 {
		question += " and its volumes " + strings.Join(volumes, ", ")
	}
	ok := false
	if st.Confirm != nil {
		if ok, err = st.Confirm(question + ", then makes them again. Go on?"); err != nil {
			return err
		}
	}
	if !ok {
		return bay.Error{Message: "nothing removed. Run bay reset " + branch + " --yes to reset without a question"}
	}
	st.DropVolumes = &volumes
	return nil
}
