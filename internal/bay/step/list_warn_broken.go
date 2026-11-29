package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// ListWarnBroken warns of each worktree that bay ls skipped, such as one whose state file is broken.
type ListWarnBroken struct{ pipeline.ReadOnly }

func (ListWarnBroken) Label() string { return "list warn broken" }

func (ListWarnBroken) Run(_ context.Context, st *bay.State) error {
	for _, broken := range st.Workspace.Checkouts().Broken {
		st.Workspace.Log.Warn("skipped " + broken)
	}
	return nil
}
