package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/compose"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// StackPickDock sets the dock and the port offset of the new worktree, with every port of the offset free on the host
// and in main and the other worktrees. bay reset keeps the ones the worktree had, so its URLs stay, unless a port of
// the config of today is taken.
type StackPickDock struct{ pipeline.ReadOnly }

func (StackPickDock) Label() string { return "stack pick dock" }

func (s StackPickDock) Run(ctx context.Context, st *bay.State) error {
	ws := st.Workspace
	all, err := ws.Checkouts().All(ctx)
	if err != nil {
		return err
	}
	var docks, used []int
	for _, c := range all {
		// Under --dry-run, bay reset still finds the worktree it makes again.
		if st.Reset != nil && c.Path == st.Reset.Path {
			continue
		}
		docks = append(docks, c.Dock)
		used = append(used, ws.StackFor(c, "").Offset())
	}
	main, err := ws.MainCompose(ctx)
	if err != nil {
		return err
	}
	var published []string
	for _, p := range main.Ports() {
		if p.Published != "" {
			published = append(published, p.Published)
		}
	}
	free := st.Free
	if free == nil {
		free = compose.Free
	}
	if st.Reset != nil {
		kept := st.Workspace.StackFor(*st.Reset, "").Offset()
		// Under --dry-run, the containers of the worktree still hold its ports.
		hostFree := free
		if st.DryRun {
			hostFree = func(int) bool { return true }
		}
		if compose.OffsetFree(published, kept, used, hostFree) {
			st.Dock, st.Offset = st.Reset.Dock, kept
			return nil
		}
		st.Say(s, "the ports of "+compose.DockLabel(st.Reset.Dock)+" are taken: the worktree gets other ports")
	}
	if ws.Config.PortOffset == "step" {
		st.Dock, st.Offset, err = compose.DockByStep(published, docks, used, ws.Config.PortStep, free)
	} else {
		key := ws.Config.Project + "/" + worktree.Name(st.Branch)
		st.Dock, st.Offset, err = compose.DockByHash(published, key, docks, used, free)
	}
	if err != nil {
		return bay.Exit1(err)
	}
	return nil
}
