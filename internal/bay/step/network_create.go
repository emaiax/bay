package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
)

// NetworkCreate creates <BAY_PROJECT>_bay for a stack with services in mode share. An isolated stack gets none.
type NetworkCreate struct{}

func (NetworkCreate) Label() string { return "network create" }

func (s NetworkCreate) Run(ctx context.Context, st *bay.State) error {
	if len(st.Stack.ShareServices()) == 0 {
		st.Skip(s, "isolated")
		return nil
	}
	network := st.Stack.Network()
	created, err := st.Workspace.Engine.CreateNetwork(ctx, network)
	if err != nil {
		return err
	}
	if !created {
		network += " already exists"
	}
	st.Say(s, network)
	return nil
}

func (s NetworkCreate) DryRun(_ context.Context, st *bay.State) error {
	if len(st.Stack.ShareServices()) == 0 {
		st.Skip(s, "isolated")
		return nil
	}
	st.Workspace.Log.Plan("would create network " + st.Stack.Network())
	return nil
}
