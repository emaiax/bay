package worktree

import (
	"context"
	"path/filepath"

	"github.com/emaiax/bay/internal/workflow/run"
)

// Create adds the git worktree, unless bay adopts one, and the exclude line of the override. dock.WriteState docks
// it next
var Create = run.WorkflowStep{
	Label: "worktree create",
	Run:   runCreate,
	Plan:  planCreate,
}

func runCreate(ctx context.Context, state *run.State) error {
	hangar, dock := state.Hangar, state.Cargo.Dock
	name, path := run.Name(filepath.Base(dock.Path)), state.Console.Tilde(dock.Path)
	if state.Worktree.Adopt {
		state.Say("worktree "+name, "checked out already in "+path)
	} else {
		if err := hangar.Repo.AddWorktree(ctx, state.Worktree.Add); err != nil {
			return err
		}
		state.Say("worktree "+name+" from "+run.Name(state.Worktree.Ref), "checked out in "+path)
	}
	return hangar.Repo.Exclude("/" + hangar.Repo.ComposeFiles().Override())
}

func planCreate(_ context.Context, state *run.State) error {
	dock := state.Cargo.Dock
	line := "would add worktree " + dock.Path + " from " + state.Worktree.Ref
	if state.Worktree.Adopt {
		line = "would adopt worktree " + dock.Path
	}
	state.Console.Plan("dry run: nothing created", line)
	return nil
}
