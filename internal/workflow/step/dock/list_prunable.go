package dock

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// ListPrunable prints the branch of each candidate, or that there is nothing to prune.
var ListPrunable = run.WorkflowStep{
	Label:    "dock list prunable",
	ReadOnly: true,
	Run:      runListPrunable,
}

func runListPrunable(_ context.Context, state *run.State) error {
	// A write that fails, as to a closed pipe, stops bay prune before RemovePrunable removes anything
	if len(state.Prune.Candidates) == 0 {
		return state.Console.Print("nothing to prune")
	}
	for _, dock := range state.Prune.Candidates {
		if err := state.Console.Print(dock.Branch); err != nil {
			return err
		}
	}
	return nil
}
