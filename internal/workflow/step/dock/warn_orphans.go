package dock

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// WarnOrphans warns of each worktree with no state file whose Compose project, by the name bay would give its
// branch, has containers and belongs to no dock: bay docked it once and lost its state file. The name comes
// from the current branch, so a worktree renamed or detached since then is not found.
var WarnOrphans = run.WorkflowStep{
	Label:    "dock warn orphans",
	ReadOnly: true,
	Run:      runWarnOrphans,
}

func runWarnOrphans(_ context.Context, state *run.State) error {
	hangar := state.Hangar
	owned := map[string]bool{}
	for _, dock := range state.Listing.Docks {
		owned[dock.Project(hangar.Config.Project)] = true
	}
	for _, worktree := range state.Listing.Undocked {
		if worktree.Branch == "" {
			continue
		}
		project := hangar.ProjectOf(worktree.Branch)
		if !owned[project] && len(state.Listing.ContainersOf[project]) > 0 {
			state.Console.Warn(worktree.Branch + " runs " + project + " but has no state file. Run bay dock " + worktree.Branch +
				" to adopt it, or docker compose -p " + project + " down -v to remove it")
		}
	}
	return nil
}
