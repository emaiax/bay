package step

import (
	"cmp"
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/worktree"
)

// WorktreeRemove removes the worktree once it holds no work, then its branch: -d, or -D for a merged branch, one bay
// dock created, or --force. A branch bay dock did not create stays.
type WorktreeRemove struct{}

func (WorktreeRemove) Label() string { return "worktree remove" }

func (s WorktreeRemove) Run(ctx context.Context, st *bay.State) (err error) {
	if !st.Worktree && !st.Owned {
		return nil
	}
	checkout := st.Stack.Checkout
	path, branch := st.Stack.Path(), checkedOut(checkout)
	// Read before anything runs, so a Ctrl-C later still leaves the warning.
	if createdLeft(ctx, st) {
		// A refusal removed nothing, so it says nothing of the branch.
		defer func() {
			if err == nil {
				leftBehind(st)
			}
		}()
	}
	if !st.Force || st.Owned {
		// The hooks and the containers may have written since WorktreeCheckSafe looked.
		kind, list, err := work(ctx, st)
		switch {
		case st.Owned && (err != nil || kind != ""):
			if err != nil {
				kind = "work bay could not check (" + err.Error() + ")"
			}
			st.Workspace.Log.Warn(fmt.Sprintf("%s keeps its worktree, which has %s. Once that work is safe, run %s",
				cmp.Or(branch, checkout.Created), kind, removal(st)))
			return nil
		case err != nil:
			return err
		case kind != "":
			return bay.Errorf("%s has %s:\n%s", cmp.Or(branch, "the worktree on a detached HEAD"), kind, list)
		}
	}
	// The check above stands in for the one of git, which would refuse the untracked files the cargo brought.
	if err := st.Workspace.Repo.RemoveWorktree(ctx, path, true); err != nil {
		return err
	}
	name := "worktree " + bay.Name(filepath.Base(path))
	switch {
	case branch == "":
		// A detached HEAD has no branch to delete.
		st.Say(s, name, st.Workspace.Tilde(path))
		return nil
	case st.KeepBranch != "":
		st.Say(s, name, st.Workspace.Tilde(path), "[kept] branch "+branch+": "+st.KeepBranch)
		return nil
	}
	st.Say(s, name, st.Workspace.Tilde(path))
	force := forceBranch(st)
	res, err := st.Workspace.Repo.DeleteBranch(ctx, branch, force)
	switch {
	case err != nil:
		return err
	case res.OK:
		st.Say(s, strings.TrimSpace(res.Out))
	case force:
		return bay.Errorf("git branch -D %s: %s", branch, strings.TrimSpace(res.Err))
	default:
		// git branch -d refuses a pushed branch that tracks another remote branch: its commits are safe, so it stays.
		st.Workspace.Log.Warn(fmt.Sprintf("kept branch %s: %s. Delete it with git branch -D %s", branch,
			strings.TrimSpace(res.Err), branch))
	}
	return nil
}

// forceBranch says whether the branch goes with -D: merged, under --force, or created by bay dock with no commit since
// that no remote has, which the check of work just proved. git branch -d would compare it with the HEAD of main.
func forceBranch(st *bay.State) bool {
	owns := st.Stack.Checkout.Owns
	return st.Force || st.Merged || owns != nil && owns.Branch && st.KeepBranch == ""
}

// leftBehind warns of the branch bay dock created when the worktree left it, for another branch or a detached HEAD:
// bay keeps it, as it may hold work, and says how to delete it.
func leftBehind(st *bay.State) {
	checkout := st.Stack.Checkout
	st.Workspace.Log.Warn(fmt.Sprintf("kept branch %s, which bay dock created: the worktree was on %s. Delete it with "+
		"git branch -d %s", checkout.Created, cmp.Or(checkedOut(checkout), "a detached HEAD"), checkout.Created))
}

// checkedOut is the branch the worktree is on, "" on a detached HEAD, where Branch holds the one bay dock recorded.
func checkedOut(c worktree.Checkout) string {
	if c.DetachedAt != "" && c.Owns != nil {
		return ""
	}
	return c.Branch
}

// createdLeft says whether the branch bay dock created is still there, though the worktree is on another or detached.
func createdLeft(ctx context.Context, st *bay.State) bool {
	checkout := st.Stack.Checkout
	if checkout.Owns == nil || !checkout.Owns.Branch || checkout.Created == "" || checkedOut(checkout) == checkout.Created {
		return false
	}
	ok, err := st.Workspace.Repo.IsRef(ctx, "refs/heads/"+checkout.Created)
	return err == nil && ok
}

// removal is the command that removes a worktree kept for its work: bay undock when the branch goes with it, else git,
// which keeps the branch. A kept worktree has no state file, so bay no longer knows whose branch it was.
func removal(st *bay.State) string {
	checkout := st.Stack.Checkout
	if branch := checkedOut(checkout); branch != "" && st.KeepBranch == "" {
		return "bay undock " + branch + " --remove-worktree"
	}
	return "git worktree remove --force " + st.Workspace.Tilde(st.Stack.Path())
}

func (WorktreeRemove) DryRun(ctx context.Context, st *bay.State) error {
	if !st.Worktree && !st.Owned {
		return nil
	}
	checkout := st.Stack.Checkout
	if !st.Force || st.Owned {
		kind, _, err := work(ctx, st)
		switch {
		case err != nil:
			return err
		case kind != "" && st.Owned:
			st.Workspace.Log.Plan("would keep worktree " + st.Stack.Path() + ", which has " + kind)
			return nil
		}
	}
	flag := "-d"
	if forceBranch(st) {
		flag = "-D"
	}
	lines := []string{"would remove worktree " + st.Stack.Path()}
	switch branch := checkedOut(checkout); {
	case branch == "":
	case st.KeepBranch != "":
		lines = append(lines, "would keep branch "+branch+": "+st.KeepBranch)
	default:
		lines = append(lines, "would delete branch "+branch+" with git branch "+flag)
	}
	if createdLeft(ctx, st) {
		lines = append(lines, "would keep branch "+checkout.Created+", which bay dock created")
	}
	st.Workspace.Log.Plan(lines...)
	return nil
}
