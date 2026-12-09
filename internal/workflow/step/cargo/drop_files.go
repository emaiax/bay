package cargo

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// DropFiles removes, for bay reset, the files of the worktree whose item changes mode, so BringFiles brings
// them again in the new mode: a link of share becomes a copy, and the other way round. It reads the stack before the
// reset, whose modes placed them. Dotenv files are left to RewriteFiles.
var DropFiles = run.WorkflowStep{
	Label: "cargo drop files",
	Run:   runDropFiles,
	Plan:  planDropFiles,
}

func runDropFiles(ctx context.Context, state *run.State) error {
	defer state.Hangar.ForgetCompose()
	changes, err := state.Cargo.FilesChangingMode(ctx, state.Items.Modes)
	if err != nil {
		return err
	}
	for _, change := range changes {
		if err := state.Cargo.DropFile(change); err != nil {
			return err
		}
		state.Say(change.Name + ": " + modeChange(change))
	}
	return nil
}

func planDropFiles(ctx context.Context, state *run.State) error {
	changes, err := state.Cargo.FilesChangingMode(ctx, state.Items.Modes)
	if err != nil {
		return err
	}
	for _, change := range changes {
		state.Console.Plan("would remove " + change.Name + ": " + modeChange(change))
	}
	return nil
}

// modeChange says how the item of a file moves: "env goes from share to copy"
func modeChange(change bay.ModeChange) string {
	return change.ID + " goes from " + change.Was + " to " + change.Now
}
