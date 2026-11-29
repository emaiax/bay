package step

import (
	"context"
	"fmt"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// WorktreeCheckBranch checks that the branch is free in every checkout but the one bay adopts. It needs no ref, so it
// runs before the fetch and the questions.
type WorktreeCheckBranch struct{ pipeline.ReadOnly }

func (WorktreeCheckBranch) Label() string { return "worktree check branch" }

func (WorktreeCheckBranch) Run(ctx context.Context, st *bay.State) error {
	if st.Adopt {
		return nil
	}
	holder, err := st.Workspace.Checkouts().Holder(ctx, st.Branch)
	if err != nil || holder == "" {
		return err
	}
	return bay.Error{Message: fmt.Sprintf("%s is checked out in %s. Work there, or use another branch", st.Branch, holder)}
}
