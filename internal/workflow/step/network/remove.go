package network

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/workflow/run"
)

// Remove disconnects the containers left on the network, then removes it.
var Remove = run.WorkflowStep{
	Label: "network remove",
	Run:   runRemove,
	Plan:  planRemove,
}

// runRemove comes once the containers of the worktree are down, so those left belong to main.
func runRemove(ctx context.Context, state *run.State) error {
	network := state.Cargo.Network()
	removed, err := state.Hangar.RemoveNetwork(ctx, network)
	if removed {
		state.Say(network)
	}
	return err
}

// planRemove leaves out the containers of the worktree, still up, by Compose label: a name prefix would match
// orbit-feat-2 for orbit-feat.
func planRemove(ctx context.Context, state *run.State) error {
	network := state.Cargo.Network()
	attached, err := state.Hangar.Engine.NetworkContainers(ctx, network)
	if err != nil {
		return err
	}
	own, err := state.Hangar.Engine.ProjectContainers(ctx, state.Cargo.Project())
	if err != nil {
		return err
	}
	for _, container := range attached {
		if !slices.Contains(own, container) {
			state.Console.Plan("would disconnect " + container + " from " + network)
		}
	}
	state.Console.Plan("would remove network " + network + " if it exists")
	return nil
}
