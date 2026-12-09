package network

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// Create creates <BAY_PROJECT>_bay for a stack with services in mode share. An isolated stack gets none.
var Create = run.WorkflowStep{
	Label: "network create",
	Run:   runCreate,
	Plan:  planCreate,
}

func runCreate(ctx context.Context, state *run.State) error {
	if len(state.Cargo.ShareServices()) == 0 {
		state.Skip("isolated")
		return nil
	}
	network := state.Cargo.Network()
	created, err := state.Hangar.Engine.CreateNetwork(ctx, network)
	if err != nil {
		return err
	}
	if !created {
		network += " already exists"
	}
	state.Say(network)
	return nil
}

func planCreate(_ context.Context, state *run.State) error {
	if len(state.Cargo.ShareServices()) == 0 {
		state.Skip("isolated")
		return nil
	}
	state.Console.Plan("would create network " + state.Cargo.Network())
	return nil
}
