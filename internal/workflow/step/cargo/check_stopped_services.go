package cargo

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/workflow/run"
)

// CheckStoppedServices checks that bay can reach each service in mode share, in main or in the dock it comes
// from, and keeps those that do not run for StartServices. Without state.Items.Modes, as for bay start and bay link, it
// reads the modes and the sources of the worktree
var CheckStoppedServices = run.WorkflowStep{
	Label:    "cargo check stopped services",
	ReadOnly: true,
	Run:      runCheckStoppedServices,
}

func runCheckStoppedServices(ctx context.Context, state *run.State) error {
	// bay dock checks before the dock exists, with the modes it is about to write
	dock := state.Cargo.Dock
	if state.Items.Modes != nil {
		dock.Modes, dock.Sources = state.Items.Modes, state.Items.Sources
	}

	shares, err := state.Hangar.RunningShares(ctx, dock)
	if err != nil {
		return err
	}

	state.Items.Stopped = nil
	for _, share := range shares {
		source := share.Source
		var stopped []string
		for _, running := range share.Running {
			// A service this command started already, as bay dock starts it in worktree prepare, is not started again
			if len(running.Containers) == 0 && !slices.Contains(state.Items.StartedInMain, source.Started(running.Service)) &&
				!slices.Contains(stopped, running.Service) {
				stopped = append(stopped, running.Service)
			}
		}

		if len(stopped) > 0 {
			state.Items.Stopped = append(state.Items.Stopped, run.StoppedServices{Source: source, Services: stopped})
		}
	}

	return nil
}
