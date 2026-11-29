package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// WorktreePickRef sets the ref and the arguments of git worktree add: the local branch, then the one of origin, then
// a new branch from the base. bay reset takes the commit the checkout has, with a detached HEAD too.
type WorktreePickRef struct{ pipeline.ReadOnly }

func (WorktreePickRef) Label() string { return "worktree pick ref" }

func (WorktreePickRef) Run(ctx context.Context, st *bay.State) error {
	if st.Reset != nil {
		head, err := st.Reset.Head(ctx)
		st.Ref = head
		return err
	}
	repo, branch, path := st.Workspace.Repo, st.Branch, st.Path
	if ok, err := repo.IsRef(ctx, "refs/heads/"+branch); err != nil || ok {
		st.Ref, st.GitAdd = branch, []string{path, branch}
		return err
	}
	origin := "origin/" + branch
	if ok, err := repo.IsRef(ctx, "refs/remotes/"+origin); err != nil || ok {
		st.Ref, st.GitAdd = origin, []string{"--track", "-b", branch, path, origin}
		return err
	}
	base, err := repo.DefaultRef(ctx, st.Workspace.Config.Base)
	if err != nil {
		return bay.Exit1(err)
	}
	st.Ref, st.GitAdd = base, []string{"--no-track", "-b", branch, path, base}
	return nil
}
