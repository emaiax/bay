package container

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/workflow/run"
)

// ReadStates reads the rows of bay ps: each container of the worktree, running or not, so a job that exited
// or a service that crashed shows too. With share, also the containers the worktree uses in mode share: those of main,
// then those of each dock an item comes from, in its project.
var ReadStates = run.WorkflowStep{
	Label:    "container read states",
	ReadOnly: true,
	Run:      runReadStates,
}

func runReadStates(ctx context.Context, state *run.State) error {
	project := state.Cargo.Project()
	rows, err := states(ctx, state, project, nil)
	if err != nil {
		return err
	}
	// Main shares nothing with itself.
	if state.Containers.Share && !state.Cargo.Dock.IsMain() {
		more, err := sharedStates(ctx, state)
		if err != nil {
			return err
		}
		rows = append(rows, more...)
	}
	state.Containers.Rows = rows
	if len(rows) == 0 {
		state.Console.Info(project + " has no container")
	}
	return nil
}

func states(ctx context.Context, state *run.State, project string, only []string) ([]run.Container, error) {
	list, err := state.Hangar.Engine.ContainerStates(ctx, project)
	if err != nil {
		return nil, err
	}
	var rows []run.Container
	for _, containerState := range list {
		if only == nil || slices.Contains(only, containerState.Service) {
			rows = append(rows, run.Container{Service: containerState.Service, Project: project, State: containerState.State, Status: containerState.Status, OOM: containerState.OOM})
		}
	}
	return rows, nil
}

// sharedStates gives the rows of the services in mode share, in the project that runs each, with one docker ps per
// project. A source that no longer serves the item gets a warning instead, since bay ps always exits 0.
func sharedStates(ctx context.Context, state *run.State) ([]run.Container, error) {
	projects, lost, err := state.Cargo.SharedProjects(ctx)
	for _, share := range lost {
		state.Console.Warn(share.ItemID + " shares from " + share.From + ", which " + share.Reason +
			". Run bay reset with another source for " + share.ItemID)
	}
	if err != nil {
		return nil, err
	}
	var rows []run.Container
	for _, project := range projects {
		more, err := states(ctx, state, project.Project, project.Names)
		if err != nil {
			return nil, err
		}
		rows = append(rows, more...)
	}
	return rows, nil
}
