package dock

import (
	"context"
	"strconv"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/workflow/run"
)

// WriteState docks the worktree: its state file holds the slot, the offset, the modes, the base and what bay dock
// created, and bay ls and every later command find the dock by it. bay reset --keep-volumes keeps the dock, so it
// rewrites only the modes and the sources of the file it has
var WriteState = run.WorkflowStep{
	Label: "dock write state",
	Run:   runWriteState,
	Plan:  planWriteState,
}

func runWriteState(ctx context.Context, state *run.State) error {
	docking := bay.Docking{KeepVolumes: state.Items.KeepVolumes, Reset: state.Worktree.Reset, Adopt: state.Worktree.Adopt,
		NewBranch: state.Worktree.Add.NewBranch()}
	if err := state.Cargo.WriteState(ctx, docking); err != nil {
		return err
	}
	dock := state.Cargo.Dock
	state.Say(run.Name(dock.RecordedBranch()) + " docked at slot " + run.Count(strconv.Itoa(dock.Slot)))
	return nil
}

func planWriteState(_ context.Context, state *run.State) error {
	dock := state.Cargo.Dock
	if state.Items.KeepVolumes {
		state.Console.Plan("would write the modes into the state file")
		return nil
	}
	state.Console.Plan("would dock " + dock.RecordedBranch() + " at slot " + strconv.Itoa(dock.Slot) +
		", ports of main + " + strconv.Itoa(state.Cargo.Offset()))
	return nil
}
