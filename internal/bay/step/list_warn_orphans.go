package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// ListWarnOrphans warns of each worktree with no state file whose Compose project, by the name bay would give its
// branch, has containers and belongs to no docked checkout: bay docked it once and lost its state file. The name comes
// from the current branch, so a worktree renamed or detached since then is not found.
type ListWarnOrphans struct{ pipeline.ReadOnly }

func (ListWarnOrphans) Label() string { return "list warn orphans" }

func (ListWarnOrphans) Run(_ context.Context, st *bay.State) error {
	ws := st.Workspace
	owned := map[string]bool{}
	for _, c := range st.Checkouts {
		if c.Docked() {
			owned[worktree.Project(ws.Config.Project, c.Name())] = true
		}
	}
	for _, c := range st.Undocked {
		if c.Branch == "" {
			continue
		}
		project := worktree.Project(ws.Config.Project, worktree.Name(c.Branch))
		if !owned[project] && len(st.ContainersOf[project]) > 0 {
			ws.Log.Warn(c.Branch + " runs " + project + " but has no state file. Run bay dock " + c.Branch +
				" to adopt it, or docker compose -p " + project + " down -v to remove it")
		}
	}
	return nil
}
