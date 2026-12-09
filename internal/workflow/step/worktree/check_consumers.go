package worktree

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CheckConsumers keeps bay undock and bay reset off a dock that other docks share an item from, since they
// would lose it. With --force it warns and goes on. Under bay reset --keep-volumes the containers stay, so only an
// item that leaves fresh is lost
var CheckConsumers = run.WorkflowStep{
	Label:    "worktree check consumers",
	ReadOnly: true,
	Run:      runCheckConsumers,
}

func runCheckConsumers(ctx context.Context, state *run.State) error {
	consumers, err := state.Hangar.LosingConsumers(ctx, state.Cargo.Dock, state.Worktree.Pruning, state.Items.KeepVolumes,
		state.Items.Modes)
	if err != nil || len(consumers) == 0 {
		return err
	}
	if state.Force {
		for _, share := range consumers {
			// A container the source makes again joins no other network, so the consumer links it once it runs.
			name := share.Name()
			state.Console.Warn(run.Loses(share) + ". Run bay link " + name + " once this dock runs it again, or bay reset " +
				name)
		}
		return nil
	}
	lines := make([]string, len(consumers))
	for i, share := range consumers {
		lines[i] = run.SharesFrom(share, "this dock")
	}
	them := "it"
	if len(consumers) > 1 {
		them = "them"
	}
	return bay.Error{Message: strings.Join(lines, "\n") + ". Undock or reset " + them + " first, or pass --force"}
}
