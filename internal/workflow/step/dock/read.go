package dock

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// Read reads main, the docked worktrees, the others and every container for bay ls. Only --volumes reads the
// volume sizes: docker system df -v reads every volume and image, which takes seconds to minutes
var Read = run.WorkflowStep{
	Label:    "dock read",
	ReadOnly: true,
	Run:      runRead,
}

func runRead(ctx context.Context, state *run.State) error {
	repo := state.Hangar.Repo
	listing, err := repo.List(ctx)
	if err != nil {
		return err
	}
	state.Listing.Docks = append([]bay.Dock{listing.Main}, listing.Docked...)
	state.Listing.Undocked, state.Listing.Broken = listing.Undocked, listing.Broken
	if state.Listing.ContainersOf, err = state.Hangar.Engine.Containers(ctx); err != nil {
		return err
	}
	state.Listing.Sizes = map[string]int64{}
	if state.Listing.Volumes {
		state.Listing.Sizes, err = state.Hangar.Engine.VolumeSizes(ctx)
	}
	return err
}
