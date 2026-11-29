package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/worktree"
)

// WorktreeWriteState writes the modes of the stack into the state file. The branch, the dock, the offset and the base
// stay.
type WorktreeWriteState struct{}

func (WorktreeWriteState) Label() string { return "worktree write state" }

func (s WorktreeWriteState) Run(ctx context.Context, st *bay.State) error {
	state, err := worktree.StateOf(ctx, st.Stack.Path())
	if err != nil {
		return err
	}
	data, err := state.Read()
	if err != nil {
		return err
	}
	if data == nil {
		return bay.Error{Message: st.Stack.Path() + " has no state file"}
	}
	data.Modes = st.Stack.Checkout.Modes
	data.Sources = st.Stack.Checkout.Sources
	if err := state.Write(*data); err != nil {
		return err
	}
	st.Say(s, "modes "+modesLine(st.Stack.Checkout.Modes, st.Stack.Checkout.Sources))
	return nil
}

func (WorktreeWriteState) DryRun(_ context.Context, st *bay.State) error {
	st.Workspace.Log.Plan("would write the state file: modes " + modesLine(st.Stack.Checkout.Modes, st.Stack.Checkout.Sources))
	return nil
}
