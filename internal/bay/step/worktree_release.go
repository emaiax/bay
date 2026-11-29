package step

import (
	"context"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/worktree"
)

// WorktreeRelease hands the checkout back to git: it removes the state file and the override, so bay no longer lists
// it. The checkout, its branch and its files stay.
type WorktreeRelease struct{}

func (WorktreeRelease) Label() string { return "worktree release" }

func (s WorktreeRelease) Run(ctx context.Context, st *bay.State) error {
	path, override := st.Stack.Path(), st.Workspace.ComposeFiles().Override()
	if err := os.Remove(filepath.Join(path, override)); err != nil && !os.IsNotExist(err) {
		return err
	}
	state, err := worktree.StateOf(ctx, path)
	if err != nil {
		return err
	}
	if err := state.Delete(); err != nil {
		return err
	}
	st.Released = true
	st.Say(s, path+": removed the state file and "+override)
	return nil
}

func (WorktreeRelease) DryRun(_ context.Context, st *bay.State) error {
	st.Workspace.Log.Plan("would remove the state file and " + st.Workspace.ComposeFiles().Override() + " of " +
		st.Stack.Path())
	return nil
}
