package dock

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// RemovePrunable, with --yes, removes each candidate through remove, as merged. A failure goes to stderr and
// the rest still run. state.Prune.Failed makes the CLI exit 1
//
// remove is workflow.DockRemove, which this package cannot import. Runs names it for the map of docs/pipelines.html
func RemovePrunable(remove run.Workflow) run.WorkflowStep {
	return run.WorkflowStep{
		Label:    "dock remove prunable",
		ReadOnly: true,
		Runs:     []run.Step{remove},
		Run: func(ctx context.Context, state *run.State) error {
			return removeCandidates(ctx, state, remove)
		},
	}
}

func removeCandidates(ctx context.Context, state *run.State, remove run.Workflow) error {
	if !state.Prune.Yes {
		return nil
	}
	state.Prune.Failed = nil
	pruning := bay.PathsOf(state.Prune.Candidates)
	for _, dock := range state.Prune.Candidates {
		removal := run.NewState(state.Hangar, state.Console)
		removal.Cargo, removal.Worktree.Remove, removal.Worktree.Merged, removal.Worktree.Pruning = state.Hangar.Load(dock), true, true, slices.Clone(pruning)
		removal.Debug, removal.Watch, removal.Hooks.Traced = state.Debug, state.Watch, state.Hooks.Traced
		// .bay.env gets the state of the last removal.
		if state.Hooks.Traced != nil {
			state.Hooks.Traced(removal)
		}
		err := remove.Run(ctx, removal)
		if err == nil {
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		state.Console.Error(dock.Branch + ": " + err.Error())
		state.Prune.Failed = append(state.Prune.Failed, dock)
		// A candidate that failed stays, and keeps its sources.
		pruning = slices.DeleteFunc(pruning, func(path string) bool { return path == dock.Path })
	}
	return nil
}
