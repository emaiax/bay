package dock

import (
	"context"
	"path/filepath"

	"github.com/emaiax/bay/internal/workflow/run"
)

// Release hands the worktree back to git: it removes the state file and the override, so bay no longer lists
// it. The worktree, its branch and its files stay.
var Release = run.WorkflowStep{
	Label: "dock release",
	Run:   runRelease,
	Plan:  planRelease,
}

func runRelease(ctx context.Context, state *run.State) error {
	released, err := state.Cargo.Release(ctx)
	if err != nil {
		return err
	}
	state.Worktree.Released = true
	// The items are what it removed: the state file, and the override when the worktree had one.
	what, removed := "state file and override of ", []string{released.Override}
	if released.Override == "" {
		what, removed = "state file of ", nil
	}
	name := run.Name(filepath.Base(state.Cargo.Dock.Path))
	state.Say(append([]string{what + name, state.Console.Tilde(released.StateFile)}, removed...)...)
	return nil
}

func planRelease(_ context.Context, state *run.State) error {
	state.Console.Plan("would remove the state file and " + state.Hangar.Repo.ComposeFiles().Override() + " of " +
		state.Cargo.Dock.Path)
	return nil
}
