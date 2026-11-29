package step

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/bay"
)

// NetworkRemove disconnects the containers left on the network, then removes it.
type NetworkRemove struct{}

func (NetworkRemove) Label() string { return "network remove" }

// Run comes once the containers of the worktree are down, so those left belong to main.
func (s NetworkRemove) Run(ctx context.Context, st *bay.State) error {
	network := st.Stack.Network()
	left, err := st.Workspace.Engine.NetworkContainers(ctx, network)
	if err != nil {
		return err
	}
	for _, c := range left {
		if err := st.Workspace.Engine.Disconnect(ctx, network, c); err != nil {
			return err
		}
	}
	removed, err := st.Workspace.Engine.RemoveNetwork(ctx, network)
	if removed {
		st.Say(s, network)
	}
	return err
}

// DryRun leaves out the containers of the worktree, still up, by Compose label: a name prefix would match
// orbit-feat-2 for orbit-feat.
func (NetworkRemove) DryRun(ctx context.Context, st *bay.State) error {
	network := st.Stack.Network()
	on, err := st.Workspace.Engine.NetworkContainers(ctx, network)
	if err != nil {
		return err
	}
	own, err := st.Workspace.Engine.ProjectContainers(ctx, st.Stack.Project())
	if err != nil {
		return err
	}
	for _, c := range on {
		if !slices.Contains(own, c) {
			st.Workspace.Log.Plan("would disconnect " + c + " from " + network)
		}
	}
	st.Workspace.Log.Plan("would remove network " + network + " if it exists")
	return nil
}
