package worktree

import (
	"cmp"
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CheckSafe keeps bay undock off main and refuses, under --remove-worktree, a worktree with work. It marks for
// removal a worktree bay dock created, and keeps any branch bay dock did not create.
var CheckSafe = run.WorkflowStep{
	Label:    "worktree check safe",
	ReadOnly: true,
	Run:      runCheckSafe,
}

func runCheckSafe(ctx context.Context, state *run.State) error {
	dock := state.Cargo.Dock
	if dock.IsMain() {
		return bay.Error{Message: "bay undock never removes main"}
	}
	state.Worktree.KeepBranch = dock.KeepBranch()
	// Without a flag, Remove checks for work once the hooks and the containers wrote theirs, --force or not.
	state.Worktree.Owned = !state.Worktree.Remove && !state.Worktree.Keep && dock.OwnsWorktree()
	if state.Worktree.Remove && !state.Force || state.Worktree.Owned {
		// A config the check cannot read stops bay here, before anything changes.
		kind, list, err := state.Cargo.Unsaved(ctx, state.Worktree.Merged)
		if err != nil {
			return err
		}
		if kind != "" && !state.Worktree.Owned {
			return bay.Errorf("%s has %s:\n%s", cmp.Or(dock.CheckedOut(), "the worktree on a detached HEAD"), kind, list)
		}
	}
	if state.DryRun {
		state.Console.Plan("dry run: nothing removed")
	}
	return nil
}
