package step

import (
	"context"
	"fmt"
	"strings"

	"github.com/emaiax/bay/internal/bay"
)

// WorktreeRemove, with --worktree, removes the git worktree, then its branch: -d, or -D with --force or a merged
// branch.
type WorktreeRemove struct{}

func (WorktreeRemove) Label() string { return "worktree remove" }

func (s WorktreeRemove) Run(ctx context.Context, st *bay.State) error {
	if !st.Worktree {
		return nil
	}
	path, branch, force := st.Stack.Path(), st.Stack.Checkout.Branch, st.Force || st.Merged
	if err := st.Workspace.Repo.RemoveWorktree(ctx, path, force); err != nil {
		return err
	}
	st.Say(s, path)
	res, err := st.Workspace.Repo.DeleteBranch(ctx, branch, force)
	switch {
	case err != nil:
		return err
	case res.OK:
		st.Say(s, strings.TrimSpace(res.Out))
	case force:
		return bay.Errorf("git branch -D %s: %s", branch, strings.TrimSpace(res.Err))
	default:
		// git branch -d refuses a pushed branch that tracks another remote branch. Its commits are safe, so bay
		// keeps it and says how to delete it.
		st.Workspace.Log.Warn(fmt.Sprintf("kept branch %s: %s. Delete it with git branch -D %s", branch,
			strings.TrimSpace(res.Err), branch))
	}
	return nil
}

func (WorktreeRemove) DryRun(_ context.Context, st *bay.State) error {
	if !st.Worktree {
		return nil
	}
	flag := "-d"
	if st.Force || st.Merged {
		flag = "-D"
	}
	st.Workspace.Log.Plan("would remove worktree "+st.Stack.Path(),
		"would delete branch "+st.Stack.Checkout.Branch+" with git branch "+flag)
	return nil
}
