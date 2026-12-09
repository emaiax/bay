package dock

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// Build sets the dock the rest of bay dock runs on. Under --dry-run there is no worktree, so the cargo reads the
// preview of the ref in Worktree.Preview.
var Build = run.WorkflowStep{
	Label:    "dock build",
	ReadOnly: true,
	Run:      runBuild,
}

func runBuild(ctx context.Context, state *run.State) error {
	offset, created := state.Ports.Offset, state.Worktree.Branch
	// bay reset keeps the name the worktree was made with, so a renamed branch keeps its project.
	if state.Worktree.Reset != nil {
		created = state.Worktree.Reset.Created
	}
	dock := bay.Dock{Path: state.Worktree.Path, Branch: state.Worktree.Branch, Created: created, Slot: state.Ports.Slot, Offset: &offset,
		Modes: state.Items.Modes, Sources: state.Items.Sources}
	cargo := state.Hangar.Load(dock)
	// Under --dry-run the worktree does not exist yet: the cargo reads the files of the ref.
	if state.Worktree.Preview != "" {
		dir, err := state.Hangar.Repo.Export(ctx, state.Worktree.Ref, state.Worktree.Preview)
		if err != nil {
			return err
		}
		cargo = cargo.Preview(dir)
	}
	state.Cargo = cargo
	return nil
}
