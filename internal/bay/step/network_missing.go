package step

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/worktree"
)

// disconnectMissing takes the containers of a project off each bay network that no longer exists, before an up:
// Docker refuses to start a container that names a removed network. Other networks are not bay's to touch.
func disconnectMissing(ctx context.Context, st *bay.State, step interface{ Label() string }, project string) error {
	ws := st.Workspace
	missing, err := ws.Engine.MissingNetworks(ctx, project)
	if err != nil {
		return err
	}
	for _, network := range slices.Sorted(maps.Keys(missing)) {
		if !strings.HasSuffix(network, worktree.Network("")) {
			continue
		}
		containers := missing[network]
		if st.DryRun {
			for _, c := range containers {
				ws.Log.Plan("would disconnect " + c + " from " + network + ", which no longer exists")
			}
			continue
		}
		for _, c := range containers {
			if err := ws.Engine.Disconnect(ctx, network, c); err != nil {
				return err
			}
		}
		// Each container shows as its own line of network disconnect.
		st.Say(step, "disconnect "+bay.Counted(len(containers), "container")+" from "+bay.Name(network)+", which no longer exists")
	}
	return nil
}
