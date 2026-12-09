package step

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/compose"
	"github.com/emaiax/bay/internal/worktree"
)

// modesLine is the modes as --inherit takes them, with the dock an item shares from: db=share@feat/api.
func modesLine(modes worktree.Modes, sources worktree.Sources) string {
	parts := make([]string, len(modes))
	for i, m := range modes {
		parts[i] = m.ID + "=" + m.Mode
		if from := sources[m.ID].From; from != "" {
			parts[i] += "@" + from
		}
	}
	return strings.Join(parts, " ")
}

// WorktreeCreate adds the git worktree, unless bay adopts one, then writes its state file and the exclude line of the
// override.
type WorktreeCreate struct{}

func (WorktreeCreate) Label() string { return "worktree create" }

func (s WorktreeCreate) Run(ctx context.Context, st *bay.State) error {
	ws, checkout := st.Workspace, st.Stack.Checkout
	if st.Adopt {
		st.Say(s, checkout.Branch+", checked out already", checkout.Path)
	} else {
		if err := ws.Repo.AddWorktree(ctx, st.GitAdd...); err != nil {
			return err
		}
		st.Say(s, st.Ref+" -> "+filepath.Base(checkout.Path), checkout.Path)
	}
	head, err := checkout.Head(ctx)
	if err != nil {
		return err
	}
	state, err := worktree.StateOf(ctx, checkout.Path)
	if err != nil {
		return err
	}
	// The state file keeps the name the worktree was made with. bay reset keeps the base, which bay prune compares
	// with the head to find a merged branch.
	if st.Reset != nil && st.Reset.Base != "" {
		head = st.Reset.Base
	}
	err = state.Write(worktree.StateData{Branch: checkout.Created, Dock: checkout.Dock, Offset: checkout.Offset,
		Modes: checkout.Modes, Sources: checkout.Sources, Base: head})
	if err != nil {
		return err
	}
	return ws.Repo.Exclude("/" + ws.ComposeFiles().Override())
}

func (WorktreeCreate) DryRun(_ context.Context, st *bay.State) error {
	checkout := st.Stack.Checkout
	line := "would add worktree " + checkout.Path + " from " + st.Ref
	if st.Adopt {
		line = "would adopt worktree " + checkout.Path
	}
	st.Workspace.Log.Plan("dry run: nothing created", line,
		compose.DockLabel(checkout.Dock)+", ports of main + "+strconv.Itoa(st.Stack.Offset()),
		"modes "+modesLine(checkout.Modes, checkout.Sources))
	return nil
}
