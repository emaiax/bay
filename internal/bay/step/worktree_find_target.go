package step

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// WorktreeFindTarget sets the directory of the worktree, adopting one that has the branch wherever it is. It runs first,
// so a bad name or target fails before the fetch and the questions.
type WorktreeFindTarget struct{ pipeline.ReadOnly }

func (WorktreeFindTarget) Label() string { return "worktree find target" }

func (WorktreeFindTarget) Run(ctx context.Context, st *bay.State) error {
	ws := st.Workspace
	files := ws.ComposeFiles()
	if files.File() == "" {
		return config.Error{Message: "no Compose file in " + ws.Repo.Main}
	}
	if st.Reset != nil {
		st.Adopt, st.Path = true, st.Reset.Path
		return nil
	}
	valid, err := ws.Repo.ValidBranch(ctx, st.Branch)
	if err != nil {
		return err
	}
	if !valid {
		return bay.Error{Message: st.Branch + " is not a valid branch name"}
	}
	holder, err := ws.Checkouts().Holder(ctx, st.Branch)
	if err != nil {
		return err
	}
	if holder != "" && holder != ws.Repo.Main {
		return adopt(ctx, st, holder, files.Override())
	}
	path := filepath.Join(ws.Repo.Main, ".worktrees", worktree.Project(ws.Config.Project, worktree.Name(st.Branch)))
	if _, err := os.Stat(path); err == nil {
		return bay.Error{Message: fmt.Sprintf("%s exists. Run bay undock %s --remove-worktree, or pick another branch", path, st.Branch)}
	}
	st.Path = path
	return nil
}

// adopt takes the worktree that has the branch, unless it is one of bay already or has its own override, which would
// win over the one bay writes, or make bay write through a symlink into a tracked file.
func adopt(ctx context.Context, st *bay.State, holder, overrideName string) error {
	state, err := worktree.StateOf(ctx, holder)
	if err != nil {
		return err
	}
	data, err := state.Read()
	if err != nil {
		return err
	}
	if data != nil {
		return bay.Error{Message: fmt.Sprintf("%s is already docked at %s. Run bay start %s", st.Branch,
			st.Workspace.Tilde(holder), st.Branch)}
	}
	override := filepath.Join(holder, overrideName)
	if _, err := os.Lstat(override); !errors.Is(err, fs.ErrNotExist) {
		return bay.Error{Message: fmt.Sprintf("%s exists, and bay writes its own. Remove it, then run bay dock %s again",
			override, st.Branch)}
	}
	st.Adopt, st.Path = true, holder
	return nil
}
