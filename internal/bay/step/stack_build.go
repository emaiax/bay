package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// StackBuild sets the stack the rest of bay dock runs on. Under --dry-run there is no worktree, so Compose reads the
// export of the ref in state.Export.
type StackBuild struct{ pipeline.ReadOnly }

func (StackBuild) Label() string { return "stack build" }

func (StackBuild) Run(ctx context.Context, st *bay.State) error {
	tree := ""
	if st.Export != "" {
		var err error
		if tree, err = st.Workspace.Repo.Export(ctx, st.Ref, st.Export); err != nil {
			return err
		}
	}
	offset, created := st.Offset, st.Branch
	// bay reset keeps the name the worktree was made with, so a renamed branch keeps its project.
	if st.Reset != nil {
		created = st.Reset.Created
	}
	checkout := worktree.Checkout{Path: st.Path, Branch: st.Branch, Created: created, Dock: st.Dock, Offset: &offset,
		Modes: st.Modes, Sources: st.Sources}
	st.Stack = st.Workspace.StackFor(checkout, tree)
	return nil
}
