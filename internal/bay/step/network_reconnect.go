package step

import (
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine"
)

// reconnectDocks puts the running containers of project back on the network of each dock that shares them, after an
// up: a container Compose recreates comes back on its own networks only. It never fails the command, since the stack it
// started is up: a failed connect warns, and a dock whose sources cannot be read is left to its own bay start. Under
// --dry-run nothing starts, so nothing needs it.
func reconnectDocks(ctx context.Context, st *bay.State, step interface{ Label() string }, project string) {
	ws := st.Workspace
	if st.DryRun {
		return
	}
	docks, err := ws.Checkouts().All(ctx)
	if err != nil {
		ws.Log.Warn("cannot reconnect the docks to " + project + ": " + err.Error())
		return
	}
	for _, c := range docks {
		if ctx.Err() != nil {
			return
		}
		dock := ws.StackFor(c, "")
		if c.Path == st.Stack.Checkout.Path || len(dock.ShareServices()) == 0 {
			continue
		}
		list, err := providers(ctx, ws, dock.Modes(), c.Sources)
		if err != nil {
			ws.Log.Debug("reconnect skips " + c.Branch + ": " + err.Error())
			continue
		}
		network := dock.Network()
		var sources []string
		for _, p := range list {
			if p.project != project {
				continue
			}
			found, err := containersOf(ctx, st, p)
			if err != nil {
				ws.Log.Warn("cannot reconnect the shared services of " + c.Branch + ": " + err.Error())
				continue
			}
			for _, r := range found {
				for _, container := range r.containers {
					// A service on the network already is the common case here, not worth a line.
					connected, err := ws.Engine.Connect(engine.Quietly(ctx), network, container, []string{r.service})
					if err != nil {
						ws.Log.Warn("cannot reconnect " + r.service + " to " + network + ": " + err.Error())
						continue
					}
					if connected && !slices.Contains(sources, p.name) {
						sources = append(sources, p.name)
					}
				}
			}
		}
		if len(sources) > 0 {
			// Each service shows as its own line of network connect.
			st.Say(step, "reconnect dock "+bay.Name(network)+" to "+strings.Join(sources, " and "))
		}
	}
}
