package step

import (
	"context"
	"fmt"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// WorktreeCheckRef checks that the ref does not commit the override that bay writes.
type WorktreeCheckRef struct{ pipeline.ReadOnly }

func (WorktreeCheckRef) Label() string { return "worktree check ref" }

func (WorktreeCheckRef) Run(ctx context.Context, st *bay.State) error {
	override := st.Workspace.ComposeFiles().Override()
	tracked, err := st.Workspace.Repo.Tracks(ctx, st.Ref, override)
	if err != nil || !tracked {
		return err
	}
	return bay.Error{Message: fmt.Sprintf("%s commits %s, which bay writes. Untrack it with: git rm --cached %s",
		st.Ref, override, override)}
}
