package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// PruneListCandidates prints the branch of each candidate, or that there is nothing to prune.
type PruneListCandidates struct{ pipeline.ReadOnly }

func (PruneListCandidates) Label() string { return "prune list candidates" }

func (PruneListCandidates) Run(_ context.Context, st *bay.State) error {
	// A write that fails, as to a closed pipe, stops bay prune before PruneRemoveCandidates removes anything.
	if len(st.Candidates) == 0 {
		return bay.Puts(st.Workspace.Out, "nothing to prune")
	}
	for _, c := range st.Candidates {
		if err := bay.Puts(st.Workspace.Out, c.Branch); err != nil {
			return err
		}
	}
	return nil
}
