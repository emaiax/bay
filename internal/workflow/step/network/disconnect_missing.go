package network

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/workflow/run"
)

// DisconnectMissing takes the containers of the stack off each bay network that no longer exists, before an up:
// Docker refuses to start a container that names a removed network
var DisconnectMissing = run.WorkflowStep{
	Label: "network disconnect missing",
	Run:   runDisconnectMissing,
	Plan:  planDisconnectMissing,
}

func runDisconnectMissing(ctx context.Context, state *run.State) error {
	// Each container shows as its own line of network disconnect, under the line of its network
	left, err := state.Hangar.DisconnectMissing(ctx, state.Cargo.Project(), func(network bay.MissingNetwork) {
		state.Say(run.Left(network))
	})
	if err != nil {
		return err
	}

	if left == 0 {
		return pipeline.ErrUnchanged
	}

	return nil
}

func planDisconnectMissing(ctx context.Context, state *run.State) error {
	missing, err := state.Hangar.MissingNetworks(ctx, state.Cargo.Project())
	if err != nil {
		return err
	}

	for _, network := range missing {
		for _, line := range run.Disconnects(network) {
			state.Console.Plan("would disconnect " + line)
		}
	}

	return nil
}
