package cargo

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// DropVolumes removes every volume of the project, by name prefix and by Compose label. A volume in mode share
// has the name of main, so it never matches.
var DropVolumes = run.WorkflowStep{
	Label: "cargo drop volumes",
	Run:   runDropVolumes,
	Plan:  planDropVolumes,
}

func runDropVolumes(ctx context.Context, state *run.State) error {
	volumes, err := volumesToDrop(ctx, state)
	if err != nil || len(volumes) == 0 {
		if err == nil {
			state.Skip("no volume")
		}
		return err
	}
	for _, volume := range volumes {
		if err := state.Hangar.Engine.RemoveVolume(ctx, volume); err != nil {
			return err
		}
	}
	// Each volume shows as its own line of volume rm.
	state.Say(run.Counted(len(volumes), "volume") + " of the dock")
	return nil
}

func planDropVolumes(ctx context.Context, state *run.State) error {
	volumes, err := volumesToDrop(ctx, state)
	if err != nil || len(volumes) == 0 {
		if err == nil {
			state.Skip("no volume")
		}
		return err
	}
	for _, volume := range volumes {
		state.Console.Plan("would remove volume " + volume)
	}
	return nil
}

// volumesToDrop gives the volumes that bay reset named in its question, or else those of the project.
func volumesToDrop(ctx context.Context, state *run.State) ([]string, error) {
	if state.Items.DropVolumes != nil {
		return *state.Items.DropVolumes, nil
	}
	return state.Cargo.DockVolumes(ctx)
}
