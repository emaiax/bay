package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// NetworkCheckLinkable refuses main: bay link docks a worktree to main, so main has nothing to link.
type NetworkCheckLinkable struct{ pipeline.ReadOnly }

func (NetworkCheckLinkable) Label() string { return "network check linkable" }

func (NetworkCheckLinkable) Run(_ context.Context, st *bay.State) error {
	if st.Stack.Checkout.Main() {
		return bay.Error{Message: "main has no service in mode share"}
	}
	return nil
}
