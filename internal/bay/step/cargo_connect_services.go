package step

import (
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
)

// CargoConnectServices connects each container in mode share, of main or of the dock it comes from, to the bay network,
// aliased by service name. A container its stack recreates loses it, so bay start and bay link run this again.
type CargoConnectServices struct{}

func (CargoConnectServices) Label() string { return "cargo connect services" }

// idle says why a stack connects nothing: main, or an isolated stack.
func idle(st *bay.State) string {
	switch {
	case st.Stack.Checkout.Main():
		return "main"
	case len(st.Stack.ShareServices()) == 0:
		return "isolated"
	}
	return ""
}

func (s CargoConnectServices) Run(ctx context.Context, st *bay.State) error {
	if reason := idle(st); reason != "" {
		st.Skip(s, reason)
		return nil
	}
	list, err := providers(ctx, st.Workspace, st.Stack.Modes(), st.Stack.Checkout.Sources)
	if err != nil {
		return err
	}
	found := make([][]running, len(list))
	for i, p := range list {
		r, err := runningIn(ctx, st, s, p)
		if err != nil {
			return err
		}
		found[i] = r
	}
	network := st.Stack.Network()
	for i, p := range list {
		var services []string
		for _, r := range found[i] {
			for _, container := range r.containers {
				if _, err := st.Workspace.Engine.Connect(ctx, network, container, []string{r.service}); err != nil {
					return err
				}
				if !slices.Contains(services, r.service) {
					services = append(services, r.service)
				}
			}
		}
		// A line per source, after its connects: each service has its own line of network connect, under this one.
		if len(services) > 0 {
			st.Say(s, "dock "+bay.Name(network)+" to "+bay.Counted(len(services), "service")+" of "+p.name)
		}
	}
	return nil
}

// DryRun checks as Run does, so --dry-run fails where the real run would.
func (s CargoConnectServices) DryRun(ctx context.Context, st *bay.State) error {
	if reason := idle(st); reason != "" {
		st.Skip(s, reason)
		return nil
	}
	list, err := providers(ctx, st.Workspace, st.Stack.Modes(), st.Stack.Checkout.Sources)
	if err != nil {
		return err
	}
	for _, p := range list {
		if _, err := runningIn(ctx, st, s, p); err != nil {
			return err
		}
		st.Workspace.Log.Plan("would connect " + strings.Join(p.services, ", ") + " of " + p.name + " to " +
			st.Stack.Network())
	}
	return nil
}
