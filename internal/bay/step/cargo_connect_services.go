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
	var found []running
	for _, p := range list {
		r, err := runningIn(ctx, st, s, p, "bay link")
		if err != nil {
			return err
		}
		found = append(found, r...)
	}
	network := st.Stack.Network()
	var news, already []string
	for _, r := range found {
		for _, container := range r.containers {
			connected, err := st.Workspace.Engine.Connect(ctx, network, container, []string{r.service})
			if err != nil {
				return err
			}
			list := &already
			if connected {
				list = &news
			}
			if !slices.Contains(*list, r.service) {
				*list = append(*list, r.service)
			}
		}
	}
	if len(news) > 0 {
		st.List(s, "services", news, func(what string) string { return "connected " + what + " to " + network })
	}
	if len(already) > 0 {
		st.List(s, "services", already, func(what string) string { return what + " already on " + network })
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
		if _, err := runningIn(ctx, st, s, p, "bay link"); err != nil {
			return err
		}
		st.Workspace.Log.Plan("would connect " + strings.Join(p.services, ", ") + " of " + p.name + " to " +
			st.Stack.Network())
	}
	return nil
}
