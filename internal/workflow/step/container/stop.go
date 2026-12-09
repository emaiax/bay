package container

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"
)

// Stop runs docker compose stop for the worktree: the containers stay, with their networks and volumes, and
// bay start runs them again. It warns the docks that share from the worktree, and goes on: bay start undoes it.
var Stop = run.WorkflowStep{
	Label: "container stop",
	Run:   runStop,
	Plan:  planStop,
}

func runStop(ctx context.Context, state *run.State) error {
	hangar, project := state.Hangar, state.Cargo.Project()
	if err := warnConsumers(ctx, state); err != nil {
		return err
	}
	// The count is only for the line: a docker that cannot count still stops.
	count, countErr := hangar.Engine.ContainerCount(ctx, project, true)
	if err := hangar.Engine.ComposeStop(ctx, project, state.Cargo.Dock.Path, state.Cargo.DotenvNames()); err != nil {
		// The line names the project that failed: the call under it does not.
		state.Say(run.Name(project))
		return err
	}
	// The result fills the line of the step once Compose ends, above what Compose printed.
	state.Say(projectResult(count, countErr, project))
	if !state.Cargo.Dock.IsMain() {
		return nil
	}
	// The services of main that some worktree uses in mode share.
	shared, err := hangar.SharedFromMain(ctx)
	if err != nil {
		return err
	}
	if len(shared) > 0 {
		state.Console.Warn("the worktrees lose " + strings.Join(shared, ", ") + " of main until bay start in main dock")
	}
	return nil
}

func planStop(ctx context.Context, state *run.State) error {
	if err := warnConsumers(ctx, state); err != nil {
		return err
	}
	state.Console.Plan("would run docker compose -p " + state.Cargo.Project() + " stop")
	return nil
}

// warnConsumers warns each dock that shares an item from the worktree, before it stops: bay start brings the containers
// back on the networks they had.
func warnConsumers(ctx context.Context, state *run.State) error {
	consumers, err := state.Hangar.ConsumersOf(ctx, state.Cargo.Dock)
	for _, share := range consumers {
		state.Console.Warn(run.Loses(share) + " until bay start " + state.Cargo.Dock.Branch)
	}
	return err
}

// projectResult is the result of a step of Compose on a project: 30 containers of orbit, or the project alone when docker
// could not count them.
func projectResult(count int, err error, project string) string {
	if err != nil {
		return run.Name(project)
	}
	return run.Counted(count, "container") + " of " + run.Name(project)
}
