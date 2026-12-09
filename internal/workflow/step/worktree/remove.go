package worktree

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// Remove removes the worktree once it holds no work, then its branch: -d, or -D for a merged branch, one bay
// dock created, or --force. A branch bay dock did not create stays.
var Remove = run.WorkflowStep{
	Label: "worktree remove",
	Run:   runRemove,
	Plan:  planRemove,
}

func runRemove(ctx context.Context, state *run.State) (err error) {
	if !state.Worktree.Remove && !state.Worktree.Owned {
		return nil
	}
	dock := state.Cargo.Dock
	path, branch := state.Cargo.Dock.Path, dock.CheckedOut()
	// Read before anything runs, so a Ctrl-C later still leaves the warning.
	if state.Hangar.Repo.CreatedLeft(ctx, dock) {
		// A refusal removed nothing, so it says nothing of the branch.
		defer func() {
			if err == nil {
				leftBehind(state)
			}
		}()
	}
	if !state.Force || state.Worktree.Owned {
		// The hooks and the containers may have written since CheckSafe looked.
		kind, list, err := state.Cargo.Unsaved(ctx, state.Worktree.Merged)
		switch {
		case state.Worktree.Owned && (err != nil || kind != ""):
			if err != nil {
				kind = "work bay could not check (" + err.Error() + ")"
			}
			state.Console.Warn(fmt.Sprintf("%s keeps its worktree, which has %s. Once that work is safe, run %s",
				cmp.Or(branch, dock.Created), kind, removal(state)))
			return nil
		case err != nil:
			return err
		case kind != "":
			return bay.Errorf("%s has %s:\n%s", cmp.Or(branch, "the worktree on a detached HEAD"), kind, list)
		}
	}
	// The check above stands in for the one of git, which would refuse the untracked files the cargo brought.
	if err := state.Hangar.Repo.RemoveWorktree(ctx, path, true); err != nil {
		return err
	}
	name := "worktree " + run.Name(filepath.Base(path))
	switch {
	case branch == "":
		// A detached HEAD has no branch to delete.
		state.Say(name, state.Console.Tilde(path))
		return nil
	case state.Worktree.KeepBranch != "":
		state.Say(name, state.Console.Tilde(path), "[kept] branch "+branch+": "+state.Worktree.KeepBranch)
		return nil
	}
	state.Say(name, state.Console.Tilde(path))
	force := forceBranch(state)
	said, err := state.Hangar.Repo.DropBranch(ctx, branch, force)
	refused, isRefused := errors.AsType[bay.BranchRefusedError](err)
	switch {
	case err == nil:
		state.Say(said)
	case !isRefused:
		return err
	case force:
		return bay.Errorf("git branch -D %s: %s", branch, refused.Stderr)
	default:
		// git branch -d refuses a pushed branch that tracks another remote branch: its commits are safe, so it stays.
		state.Console.Warn(fmt.Sprintf("kept branch %s: %s. Delete it with git branch -D %s", branch, refused.Stderr,
			branch))
	}
	return nil
}

// forceBranch says whether the branch goes with -D, as bay.Dock.ForcesBranch decides
func forceBranch(state *run.State) bool {
	return state.Cargo.Dock.ForcesBranch(state.Force, state.Worktree.Merged, state.Worktree.KeepBranch)
}

// leftBehind warns of the branch bay dock created when the worktree left it, for another branch or a detached HEAD:
// bay keeps it, as it may hold work, and says how to delete it.
func leftBehind(state *run.State) {
	dock := state.Cargo.Dock
	state.Console.Warn(fmt.Sprintf("kept branch %s, which bay dock created: the worktree was on %s. Delete it with "+
		"git branch -d %s", dock.Created, cmp.Or(dock.CheckedOut(), "a detached HEAD"), dock.Created))
}

// removal is the command that removes a worktree kept for its work: bay undock when the branch goes with it, else git,
// which keeps the branch. A kept worktree has no state file, so bay no longer knows whose branch it was.
func removal(state *run.State) string {
	dock := state.Cargo.Dock
	if branch := dock.CheckedOut(); branch != "" && state.Worktree.KeepBranch == "" {
		return "bay undock " + branch + " --remove-worktree"
	}
	return "git worktree remove --force " + state.Console.Tilde(state.Cargo.Dock.Path)
}

func planRemove(ctx context.Context, state *run.State) error {
	if !state.Worktree.Remove && !state.Worktree.Owned {
		return nil
	}
	dock := state.Cargo.Dock
	if !state.Force || state.Worktree.Owned {
		kind, _, err := state.Cargo.Unsaved(ctx, state.Worktree.Merged)
		switch {
		case err != nil:
			return err
		case kind != "" && state.Worktree.Owned:
			state.Console.Plan("would keep worktree " + state.Cargo.Dock.Path + ", which has " + kind)
			return nil
		}
	}
	flag := "-d"
	if forceBranch(state) {
		flag = "-D"
	}
	lines := []string{"would remove worktree " + state.Cargo.Dock.Path}
	switch branch := dock.CheckedOut(); {
	case branch == "":
	case state.Worktree.KeepBranch != "":
		lines = append(lines, "would keep branch "+branch+": "+state.Worktree.KeepBranch)
	default:
		lines = append(lines, "would delete branch "+branch+" with git branch "+flag)
	}
	if state.Hangar.Repo.CreatedLeft(ctx, dock) {
		lines = append(lines, "would keep branch "+dock.Created+", which bay dock created")
	}
	state.Console.Plan(lines...)
	return nil
}
