package container

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"
)

// Remove takes the containers of the worktree down, for bay undock. With --force, a Compose that cannot read
// the worktree falls back to removing the project by label.
var Remove = run.WorkflowStep{
	Label: "container remove",
	Run:   runRemove,
	Plan:  planRemove,
}

func runRemove(ctx context.Context, state *run.State) error {
	project := state.Cargo.Project()
	// The count is only for the line: a docker that cannot count still removes, and --force still falls back.
	count, countErr := state.Hangar.Engine.ContainerCount(ctx, project, false)
	err := state.Hangar.Engine.ComposeDown(ctx, project, state.Cargo.Dock.Path, state.Cargo.DotenvNames())
	if err == nil {
		// The result fills the line of the step once Compose ends, above what Compose printed.
		state.Say(projectResult(count, countErr, project))
		return nil
	}
	if !state.Force || ctx.Err() != nil {
		// The line names the project that failed: the call under it does not.
		state.Say(run.Name(project))
		return err
	}
	if err := state.Hangar.Engine.RemoveProject(ctx, project); err != nil {
		return err
	}
	state.Say(projectResult(count, countErr, project) + ", removed by label")
	return nil
}

func planRemove(_ context.Context, state *run.State) error {
	line := "would run docker compose -p " + state.Cargo.Project() + " down --remove-orphans"
	if state.Force {
		line += ", or remove its containers by label if that fails"
	}
	state.Console.Plan(line)
	return nil
}
