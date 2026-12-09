package bay

import (
	"context"

	"github.com/emaiax/bay/internal/bay/dock"
)

// Slot is the slot and the port offset bay gives a worktree. Moved says bay reset could not keep the ports the
// worktree had
type Slot struct {
	Slot, Offset int
	Moved        bool
}

// PickSlot gives the slot and offset of the worktree of branch, every port free on the host, as free tells, and in
// the other docks. bay reset keeps those of reset while its ports are free; under dryRun its containers hold them
func (hangar *Hangar) PickSlot(ctx context.Context, branch string, reset *Dock, free func(int) bool,
	dryRun bool,
) (Slot, error) {
	docks, err := hangar.Repo.Docks(ctx)
	if err != nil {
		return Slot{}, err
	}

	var slots, used []int
	for _, docked := range docks {
		// Under --dry-run, bay reset still finds the worktree it makes again
		if reset != nil && docked.Path == reset.Path {
			continue
		}
		slots = append(slots, docked.Slot)
		used = append(used, hangar.Load(docked).Offset())
	}

	main, err := hangar.MainCompose(ctx)
	if err != nil {
		return Slot{}, err
	}

	var published []string
	for _, port := range main.Ports() {
		if port.Published != "" {
			published = append(published, port.Published)
		}
	}

	moved := false
	if reset != nil {
		kept := hangar.Load(*reset).Offset()
		hostFree := free
		if dryRun {
			hostFree = func(int) bool { return true }
		}
		if dock.OffsetFree(published, kept, used, hostFree) {
			return Slot{Slot: reset.Slot, Offset: kept}, nil
		}
		moved = true
	}

	picked := Slot{Moved: moved}
	if hangar.Config.PortOffset == "step" {
		picked.Slot, picked.Offset, err = dock.SlotByStep(published, slots, used, hangar.Config.PortStep, free)
	} else {
		picked.Slot, picked.Offset, err = dock.SlotByHash(published, hangar.SlotKey(branch), slots, used, free)
	}
	if err != nil {
		return picked, Exit1(err)
	}

	return picked, nil
}
