package step

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// PruneRemoveCandidates, with --yes, removes each candidate through Remove, as merged. A failure goes to stderr and
// the rest still run. state.Failed makes the CLI exit 1.
type PruneRemoveCandidates struct {
	pipeline.ReadOnly
	// Remove is workflow.BaysUndock, which this package cannot import.
	Remove pipeline.Step[bay.State]
}

func (PruneRemoveCandidates) Label() string { return "prune remove candidates" }

func (s PruneRemoveCandidates) Run(ctx context.Context, st *bay.State) error {
	if !st.Yes {
		return nil
	}
	st.Failed = nil
	pruning := pathsOf(st.Candidates)
	for _, c := range st.Candidates {
		one := &bay.State{Workspace: st.Workspace, Stack: st.Workspace.StackFor(c, ""), Worktree: true, Merged: true,
			Pruning: slices.Clone(pruning)}
		one.Debug, one.Watch, one.Traced = st.Debug, st.Watch, st.Traced
		// .bay.env gets the state of the last removal.
		if st.Traced != nil {
			st.Traced(one)
		}
		err := s.Remove.Run(ctx, one)
		if err == nil {
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		bay.Puts(st.Workspace.Err, "bay: "+c.Branch+": "+err.Error()) //nolint:errcheck // stderr has nowhere to report to
		st.Failed = append(st.Failed, c)
		// A candidate that failed stays, and keeps its sources.
		pruning = slices.DeleteFunc(pruning, func(p string) bool { return p == c.Path })
	}
	return nil
}
