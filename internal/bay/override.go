package bay

import (
	"context"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/dock"
)

// SharedVolume is a volume in mode share: the id of its cargo item, its key in the Compose files and its name in
// main, which the override of the dock marks external. With cargo db holding the volume pgdata of the project shop:
//
//	SharedVolume{ID: "db", Volume: dock.Volume{Key: "pgdata", Name: "shop_pgdata"}}
type SharedVolume struct {
	ID string
	dock.Volume
}

// Override builds the Compose override of the dock: the project name, the ports moved by the offset, scale 0 on the
// services in mode share or skip, the bay network and the volumes of main in mode share. It fails on a port it
// cannot move
func (loaded Cargo) Override(ctx context.Context) (dock.Override, error) {
	composed, err := loaded.Compose(ctx)
	if err != nil {
		return dock.Override{}, err
	}

	volumes, err := loaded.Hangar.SharedVolumes(ctx, loaded.Modes())
	if err != nil {
		return dock.Override{}, err
	}

	share := make([]dock.Volume, len(volumes))
	for i, volume := range volumes {
		share[i] = volume.Volume
	}

	plan := dock.Plan{
		Project:      loaded.Project(),
		Offset:       loaded.Offset(),
		MainServices: loaded.ShareServices(),
		Skip:         loaded.skipServices(),
		Share:        share,
		Network:      loaded.Network(),
	}
	override := dock.NewOverride(composed, plan)

	return override, override.CheckPorts()
}

// SharedVolumes returns each volume that modes puts in mode share, with its name in main. bay dock passes the modes
// it is about to write, before the dock has them. It reads the Compose of main only when a volume is in mode share
func (hangar *Hangar) SharedVolumes(ctx context.Context, modes map[string]string) ([]SharedVolume, error) {
	var items []cargo.Item
	for _, item := range hangar.Config.Cargo.Of("volumes") {
		if modes[item.ID] == "share" {
			items = append(items, item)
		}
	}
	if len(items) == 0 {
		return nil, nil
	}

	main, err := hangar.MainCompose(ctx)
	if err != nil {
		return nil, err
	}

	var share []SharedVolume
	for _, item := range items {
		for _, key := range item.Names {
			name, err := dock.VolumeName(main, key)
			if err != nil {
				return nil, err
			}

			share = append(share, SharedVolume{item.ID, dock.Volume{Key: key, Name: name}})
		}
	}

	return share, nil
}
