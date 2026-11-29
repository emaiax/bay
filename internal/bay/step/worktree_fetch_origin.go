package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// WorktreeFetchOrigin runs git fetch origin, so WorktreePickRef sees the branches of origin. It changes only the
// remote-tracking refs.
type WorktreeFetchOrigin struct{ pipeline.ReadOnly }

func (WorktreeFetchOrigin) Label() string { return "worktree fetch origin" }

func (WorktreeFetchOrigin) Run(ctx context.Context, st *bay.State) error {
	return st.Workspace.Repo.Fetch(ctx, false)
}
