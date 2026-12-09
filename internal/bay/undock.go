package bay

import (
	"context"
	"errors"
	"slices"

	"github.com/emaiax/bay/internal/git"
)

// The rules bay undock follows for the worktree and the branch of a dock

// KeepBranch says why bay undock keeps the branch of the dock, or "" to delete it. A dock with no record of what bay
// dock made says nothing. A branch that was there before bay dock stays, and so does one bay dock did not create
func (docked Dock) KeepBranch() string {
	switch owns := docked.Owns; {
	case owns == nil:
		return ""
	case !owns.Branch:
		return "it was there before bay dock"
	case docked.Branch != docked.Created:
		return "bay dock created " + docked.Created + ", not it"
	}

	return ""
}

// OwnsWorktree says bay dock created the worktree of the dock
func (docked Dock) OwnsWorktree() bool {
	return docked.Owns != nil && docked.Owns.Worktree
}

// ForcesBranch says whether the branch goes with git branch -D: merged, under --force, or created by bay dock and not
// kept, since the check of work proved no remote lacks a commit of it. git branch -d would compare it with main
func (docked Dock) ForcesBranch(force, merged bool, keepBranch string) bool {
	owns := docked.Owns

	return force || merged || owns != nil && owns.Branch && keepBranch == ""
}

// CreatedLeft says whether the branch bay dock created is still there, though the worktree is on another branch or
// on a detached HEAD
func (repo Repo) CreatedLeft(ctx context.Context, docked Dock) bool {
	if docked.Owns == nil || !docked.Owns.Branch || docked.Created == "" || docked.CheckedOut() == docked.Created {
		return false
	}

	ok, err := repo.IsRef(ctx, "refs/heads/"+docked.Created)

	return err == nil && ok
}

// BranchRefusedError is git refusing to delete a branch, with what it said on stderr
type BranchRefusedError struct{ Stderr string }

func (refused BranchRefusedError) Error() string { return refused.Stderr }

// DropBranch deletes branch with git branch -d, or -D when force is set, and gives what git said. When git refuses,
// err is a BranchRefusedError
func (repo Repo) DropBranch(ctx context.Context, branch string, force bool) (string, error) {
	said, err := repo.DeleteBranch(ctx, branch, force)
	if refusal, ok := errors.AsType[git.Error](err); ok {
		return "", BranchRefusedError{Stderr: refusal.Stderr()}
	}

	return said, err
}

// LosingConsumers gives the docks that lose an item they share from docked when it goes, but those in pruning. Under
// keepVolumes the containers stay, so only an item that leaves fresh in modes is lost
func (hangar *Hangar) LosingConsumers(ctx context.Context, docked Dock, pruning []string, keepVolumes bool,
	modes Modes,
) ([]Share, error) {
	consumers, err := hangar.ConsumersOf(ctx, docked)
	if err != nil {
		return nil, err
	}

	consumers = slices.DeleteFunc(consumers, func(share Share) bool { return slices.Contains(pruning, share.Dock.Path) })
	if !keepVolumes {
		return consumers, nil
	}

	for i := range consumers {
		consumers[i].Items = slices.DeleteFunc(consumers[i].Items, func(itemID string) bool {
			mode, _ := modes.Get(itemID)
			return mode == "fresh"
		})
	}

	return slices.DeleteFunc(consumers, func(share Share) bool { return len(share.Items) == 0 }), nil
}
