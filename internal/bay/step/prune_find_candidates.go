package step

import (
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// PruneFindCandidates sets state.Candidates to the worktrees bay prune removes: clean, merged into the base, as
// worktree.Checkout.MergedInto tells, and no source of a dock that stays.
type PruneFindCandidates struct{ pipeline.ReadOnly }

func (PruneFindCandidates) Label() string { return "prune find candidates" }

func (PruneFindCandidates) Run(ctx context.Context, st *bay.State) error {
	repo := st.Workspace.Repo
	if err := repo.Fetch(ctx, true); err != nil {
		return err
	}
	// Read before the worktrees, so a default branch that cannot be read fails even with none.
	base, err := repo.DefaultRef(ctx, st.Workspace.Config.Base)
	if err != nil {
		return err
	}
	all, err := st.Workspace.Checkouts().All(ctx)
	if err != nil {
		return err
	}
	st.Candidates = nil
	for _, c := range all {
		changes, err := c.Changes(ctx)
		if err != nil {
			return err
		}
		if changes != "" {
			continue
		}
		merged, err := c.MergedInto(ctx, base)
		if err != nil {
			return err
		}
		if merged {
			st.Candidates = append(st.Candidates, c)
		}
	}
	return keepSources(ctx, st)
}

// keepSources takes out of state.Candidates each dock that a dock bay prune keeps shares from, until none is left: a
// candidate taken out keeps its own sources. Then it puts each consumer before its source, so a consumer that fails to
// go still has its source.
func keepSources(ctx context.Context, st *bay.State) error {
	all, err := st.Workspace.Checkouts().All(ctx)
	if err != nil {
		return err
	}
	for i := 0; i < len(st.Candidates); {
		c := st.Candidates[i]
		consumers := consumersIn(all, c, pathsOf(st.Candidates))
		if len(consumers) == 0 {
			i++
			continue
		}
		lines := make([]string, len(consumers))
		for j, consumer := range consumers {
			lines[j] = consumer.line("it")
		}
		st.Workspace.Log.Warn("bay prune keeps " + c.Branch + ": " + strings.Join(lines, ", "))
		st.Candidates = slices.Delete(st.Candidates, i, i+1)
		i = 0
	}
	var ordered []worktree.Checkout
	for left := slices.Clone(st.Candidates); len(left) > 0; {
		// The docks left are candidates or share from none of them, so only the candidates left can be consumers.
		i := slices.IndexFunc(left, func(c worktree.Checkout) bool { return len(consumersIn(all, c, pathsOf(ordered))) == 0 })
		// Two candidates that share from each other go in either order.
		i = max(i, 0)
		ordered = append(ordered, left[i])
		left = slices.Delete(left, i, i+1)
	}
	st.Candidates = ordered
	return nil
}

func pathsOf(checkouts []worktree.Checkout) []string {
	paths := make([]string, len(checkouts))
	for i, c := range checkouts {
		paths[i] = c.Path
	}
	return paths
}
