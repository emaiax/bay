package dock

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay/dock"
)

// PickSlot sets the slot and the port offset of the new worktree, with every port of the offset free on the host
// and in main and the other worktrees. bay reset keeps the ones the worktree had, so its URLs stay, unless a port of
// the config of today is taken.
var PickSlot = run.WorkflowStep{
	Label:    "dock pick slot",
	ReadOnly: true,
	Run:      runPickSlot,
}

func runPickSlot(ctx context.Context, state *run.State) error {
	free := state.Hooks.Free
	if free == nil {
		free = dock.Free
	}
	picked, err := state.Hangar.PickSlot(ctx, state.Worktree.Branch, state.Worktree.Reset, free, state.DryRun)
	if picked.Moved {
		state.Say("the ports of " + state.Worktree.Reset.SlotLabel() + " are taken: the worktree gets other ports")
	}
	state.Ports.Slot, state.Ports.Offset = picked.Slot, picked.Offset
	return err
}
