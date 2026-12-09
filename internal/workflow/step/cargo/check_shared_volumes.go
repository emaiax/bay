package cargo

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CheckSharedVolumes checks that main has each volume in mode share, before any step starts something in main.
// A volume that a service in mode share mounts in main counts as there, unless external: its up in main makes it.
var CheckSharedVolumes = run.WorkflowStep{
	Label:    "cargo check shared volumes",
	ReadOnly: true,
	Run:      runCheckSharedVolumes,
}

func runCheckSharedVolumes(ctx context.Context, state *run.State) error {
	// bay start reads the modes of the worktree.
	modes := state.Items.Modes.Map()
	if state.Items.Modes == nil {
		modes = state.Cargo.Modes()
	}
	hangar := state.Hangar
	share, err := hangar.SharedVolumes(ctx, modes)
	if err != nil || len(share) == 0 {
		return err
	}
	main, err := hangar.MainCompose(ctx)
	if err != nil {
		return err
	}
	existing, err := hangar.Engine.Volumes(ctx)
	if err != nil {
		return err
	}
	services, users := hangar.Config.Cargo.ServicesIn(modes, "share"), main.VolumeUsers()
	shared := func(service string) bool { return slices.Contains(services, service) }
	for _, volume := range share {
		if slices.Contains(existing, volume.Name) || !main.External(volume.Key) && slices.ContainsFunc(users[volume.Key], shared) {
			continue
		}
		return bay.Error{Message: "volume " + volume.Name + " of main does not exist, so " + volume.ID +
			" cannot share it. Start main once (docker compose up in main), or give " + volume.ID + " the mode fresh"}
	}
	return nil
}
