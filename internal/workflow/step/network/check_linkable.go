package network

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CheckLinkable refuses main: bay link docks a worktree to main, so main has nothing to link.
var CheckLinkable = run.WorkflowStep{
	Label:    "network check linkable",
	ReadOnly: true,
	Run:      runCheckLinkable,
}

func runCheckLinkable(_ context.Context, state *run.State) error {
	if state.Cargo.Dock.IsMain() {
		return bay.Error{Message: "main has no service in mode share"}
	}
	return nil
}
