package dock

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"
)

// FindPrunable sets state.Prune.Candidates to the worktrees bay prune removes, as bay.Hangar.Prunable finds them, and
// warns of each one it keeps since a dock that stays shares from it
var FindPrunable = run.WorkflowStep{
	Label:    "dock find prunable",
	ReadOnly: true,
	Run:      runFindPrunable,
}

func runFindPrunable(ctx context.Context, state *run.State) error {
	candidates, kept, err := state.Hangar.Prunable(ctx)
	if err != nil {
		return err
	}
	for _, source := range kept {
		lines := make([]string, len(source.Consumers))
		for i, consumer := range source.Consumers {
			lines[i] = run.SharesFrom(consumer, "it")
		}
		state.Console.Warn("bay prune keeps " + source.Dock.Branch + ": " + strings.Join(lines, ", "))
	}
	state.Prune.Candidates = candidates
	return nil
}
