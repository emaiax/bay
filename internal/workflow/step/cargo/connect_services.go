package cargo

import (
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"
)

// ConnectServices connects each container in mode share, of main or of the dock it comes from, to the bay network,
// aliased by service name. A container its stack recreates loses it, so bay start and bay link run this again
var ConnectServices = run.WorkflowStep{
	Label: "cargo connect services",
	Run:   runConnectServices,
	Plan:  planConnectServices,
}

// idleReason says why a stack connects nothing: main, or an isolated stack
func idleReason(state *run.State) string {
	switch {
	case state.Cargo.Dock.IsMain():
		return "main"
	case len(state.Cargo.ShareServices()) == 0:
		return "isolated"
	}
	return ""
}

func runConnectServices(ctx context.Context, state *run.State) error {
	if reason := idleReason(state); reason != "" {
		state.Skip(reason)
		return nil
	}

	shares, err := state.Hangar.RunningShares(ctx, state.Cargo.Dock)
	if err != nil {
		return err
	}

	network := state.Cargo.Network()
	for _, share := range shares {
		var services []string
		for _, running := range share.Running {
			for _, container := range running.Containers {
				if _, err := state.Hangar.Engine.Connect(ctx, network, container, []string{running.Service}); err != nil {
					return err
				}
				if !slices.Contains(services, running.Service) {
					services = append(services, running.Service)
				}
			}
		}

		// A line per source, after its connects: each service has its own line of network connect, under this one
		if len(services) > 0 {
			state.Say("dock " + run.Name(network) + " to " + run.Counted(len(services), "service") + " of " + share.Source.Name)
		}
	}

	return nil
}

func planConnectServices(ctx context.Context, state *run.State) error {
	if reason := idleReason(state); reason != "" {
		state.Skip(reason)
		return nil
	}

	list, err := state.Hangar.ServiceSources(ctx, state.Cargo.Dock)
	if err != nil {
		return err
	}

	for _, source := range list {
		state.Console.Plan("would connect " + strings.Join(source.Services, ", ") + " of " + source.Name + " to " + state.Cargo.Network())
	}

	return nil
}
