package dock

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// WriteOverride writes the Compose override of the dock. CheckOverride checks it next
var WriteOverride = run.WorkflowStep{
	Label: "dock write override",
	Run:   runWriteOverride,
	Plan:  planWriteOverride,
}

func runWriteOverride(ctx context.Context, state *run.State) error {
	override, err := state.Cargo.Override(ctx)
	if err != nil {
		return err
	}

	name, err := state.Cargo.WriteOverride(override)
	if err != nil {
		return err
	}

	state.Say(name)
	return nil
}

func planWriteOverride(ctx context.Context, state *run.State) error {
	override, err := state.Cargo.Override(ctx)
	if err != nil {
		return err
	}

	state.Console.Plan("would write "+state.Hangar.Repo.ComposeFiles().Override()+":", override.YAML())
	return nil
}
