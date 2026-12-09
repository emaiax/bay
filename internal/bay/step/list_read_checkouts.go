// Package step holds one type per step of a bay workflow.
package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// ListReadCheckouts reads main, the worktrees, the docked ones, and with --all the others too, and every container for bay ls. Only --volumes reads the volume sizes:
// docker system df -v reads every volume and image, which takes seconds to minutes.
type ListReadCheckouts struct{ pipeline.ReadOnly }

func (ListReadCheckouts) Label() string { return "list read checkouts" }

func (ListReadCheckouts) Run(ctx context.Context, st *bay.State) error {
	checkouts := st.Workspace.Checkouts()
	main, err := checkouts.Main(ctx)
	if err != nil {
		return err
	}
	all, err := checkouts.All(ctx)
	if err != nil {
		return err
	}
	st.Checkouts, st.Undocked = append([]worktree.Checkout{main}, all...), checkouts.Undocked
	if st.AllFlag {
		st.Checkouts = append(st.Checkouts, st.Undocked...)
	}
	if st.ContainersOf, err = st.Workspace.Engine.Containers(ctx); err != nil {
		return err
	}
	st.Sizes = map[string]int64{}
	if st.Volumes {
		st.Sizes, err = st.Workspace.Engine.VolumeSizes(ctx)
	}
	return err
}
