package step

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/pipeline"
)

// CargoCheckSharedVolumes checks that main has each volume in mode share, before any step starts something in main.
// A volume that a service in mode share mounts in main counts as there, unless external: its up in main makes it.
type CargoCheckSharedVolumes struct{ pipeline.ReadOnly }

func (CargoCheckSharedVolumes) Label() string { return "cargo check shared volumes" }

func (CargoCheckSharedVolumes) Run(ctx context.Context, st *bay.State) error {
	// bay start reads the modes of the checkout.
	modes := st.ModeMap()
	if st.Modes == nil {
		modes = st.Stack.Modes()
	}
	ws := st.Workspace
	if !slices.ContainsFunc(ws.Config.Cargo.Of("volumes"), func(i cargo.Item) bool { return modes[i.ID] == "share" }) {
		return nil
	}
	main, err := ws.MainCompose(ctx)
	if err != nil {
		return err
	}
	share, err := shareVolumes(main, ws.Config.Cargo, modes)
	if err != nil || len(share) == 0 {
		return err
	}
	existing, err := ws.Engine.Volumes(ctx)
	if err != nil {
		return err
	}
	services, users := ws.Config.Cargo.ServicesIn(modes, "share"), main.VolumeUsers()
	shared := func(service string) bool { return slices.Contains(services, service) }
	for _, v := range share {
		if slices.Contains(existing, v.Name) || !main.External(v.Key) && slices.ContainsFunc(users[v.Key], shared) {
			continue
		}
		return bay.Error{Message: "volume " + v.Name + " of main does not exist, so " + v.id +
			" cannot share it. Start main once (docker compose up in main), or give " + v.id + " the mode fresh"}
	}
	return nil
}
