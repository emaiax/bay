package cargo

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// ConfirmDrop asks before bay reset removes the containers and the volumes of the worktree, once every check of
// bay dock passed, and keeps the volumes it named for DropVolumes
var ConfirmDrop = run.WorkflowStep{
	Label: "cargo confirm drop",
	Ask:   askConfirmDrop,
	Plan:  planConfirmDrop,
}

func askConfirmDrop(ctx context.Context, state *run.State) (pipeline.Question, error) {
	if err := checkDropFiles(ctx, state); err != nil {
		return pipeline.Question{}, err
	}

	volumes, err := state.Cargo.DockVolumes(ctx)
	if err != nil {
		return pipeline.Question{}, err
	}
	state.Items.DropVolumes = &volumes

	branch := state.Cargo.Dock.Branch
	question := "bay reset removes the containers of " + branch
	if len(volumes) > 0 {
		question += " and its volumes " + strings.Join(volumes, ", ")
	}

	return pipeline.Question{
		Text: question + ", then makes them again. Go on?",
		No:   bay.Error{Message: "nothing removed. Run bay reset " + branch + " --yes to reset without a question"},
	}, nil
}

func planConfirmDrop(ctx context.Context, state *run.State) error {
	if err := checkDropFiles(ctx, state); err != nil {
		return err
	}

	state.Console.Plan("dry run: nothing removed")
	return nil
}

// checkDropFiles fails on a bad target of a pair, the files DropFiles reads, before anything is removed
func checkDropFiles(ctx context.Context, state *run.State) error {
	_, err := state.Cargo.FilesChangingMode(ctx, state.Items.Modes)
	return err
}
