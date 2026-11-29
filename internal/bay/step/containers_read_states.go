package step

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// ContainersReadStates reads the rows of bay ps: each container of the checkout, running or not, so a job that exited
// or a service that crashed shows too. With share, also the containers the checkout uses in mode share: those of main,
// then those of each dock an item comes from, in its project.
type ContainersReadStates struct{ pipeline.ReadOnly }

func (ContainersReadStates) Label() string { return "containers read states" }

func (ContainersReadStates) Run(ctx context.Context, st *bay.State) error {
	project := st.Stack.Project()
	rows, err := states(ctx, st, project, nil)
	if err != nil {
		return err
	}
	// Main shares nothing with itself.
	if st.Share && !st.Stack.Checkout.Main() {
		more, err := sharedStates(ctx, st)
		if err != nil {
			return err
		}
		rows = append(rows, more...)
	}
	st.Containers = rows
	if len(rows) == 0 {
		st.Workspace.Log.Info(project + " has no container")
	}
	return nil
}

func states(ctx context.Context, st *bay.State, project string, only []string) ([]bay.Container, error) {
	list, err := st.Workspace.Engine.ContainerStates(ctx, project)
	if err != nil {
		return nil, err
	}
	var rows []bay.Container
	for _, c := range list {
		if only == nil || slices.Contains(only, c.Service) {
			rows = append(rows, bay.Container{Service: c.Service, Project: project, State: c.State, Status: c.Status, OOM: c.OOM})
		}
	}
	return rows, nil
}

// sharedStates gives the rows of the services in mode share, in the project that runs each: main first, then the dock
// of each source in the order of the config, with one docker ps per project. A source that no longer serves the item
// gets a warning instead, since bay ps always exits 0.
func sharedStates(ctx context.Context, st *bay.State) ([]bay.Container, error) {
	ws, sources := st.Workspace, st.Stack.Checkout.Sources
	modes := st.Stack.Modes()
	type group struct {
		project string
		names   []string
	}
	groups := []group{{project: ws.Config.Project}}
	index := map[string]int{"": 0}
	for _, item := range ws.Config.Cargo.Of("services") {
		if modes[item.ID] != "share" {
			continue
		}
		from := sources[item.ID].From
		if from != "" {
			reason, err := ws.StillRuns(ctx, item.ID, from)
			if err != nil {
				return nil, err
			}
			if reason != "" {
				ws.Log.Warn(item.ID + " shares from " + from + ", which " + reason + ". Run bay reset with another source for " +
					item.ID)
				continue
			}
		}
		i, seen := index[from]
		if !seen {
			c, _, err := ws.DockOf(ctx, from)
			if err != nil {
				return nil, err
			}
			i, index[from] = len(groups), len(groups)
			groups = append(groups, group{project: ws.StackFor(c, "").Project()})
		}
		groups[i].names = append(groups[i].names, item.Names...)
	}
	var rows []bay.Container
	for _, g := range groups {
		if len(g.names) == 0 {
			continue
		}
		more, err := states(ctx, st, g.project, g.names)
		if err != nil {
			return nil, err
		}
		rows = append(rows, more...)
	}
	return rows, nil
}
