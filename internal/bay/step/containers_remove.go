package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
)

// ContainersRemove takes the containers of the checkout down, for bay undock. With --force, a Compose that cannot read
// the worktree falls back to removing the project by label.
type ContainersRemove struct{}

func (ContainersRemove) Label() string { return "containers remove" }

func (s ContainersRemove) Run(ctx context.Context, st *bay.State) error {
	project := st.Stack.Project()
	// The count is only for the line: a docker that cannot count still removes, and --force still falls back.
	n, countErr := st.Workspace.Engine.ContainerCount(ctx, project, false)
	err := st.Workspace.Engine.ComposeDown(ctx, project, st.Stack.Path(), st.Stack.DotenvNames())
	if err == nil {
		// The result fills the line of the step once Compose ends, above what Compose printed.
		st.Say(s, projectResult(n, countErr, project))
		return nil
	}
	if !st.Force || ctx.Err() != nil {
		// The line names the project that failed: the call under it does not.
		st.Say(s, bay.Name(project))
		return err
	}
	if err := st.Workspace.Engine.RemoveProject(ctx, project); err != nil {
		return err
	}
	st.Say(s, projectResult(n, countErr, project)+", removed by label")
	return nil
}

func (ContainersRemove) DryRun(_ context.Context, st *bay.State) error {
	line := "would run docker compose -p " + st.Stack.Project() + " down --remove-orphans"
	if st.Force {
		line += ", or remove its containers by label if that fails"
	}
	st.Workspace.Log.Plan(line)
	return nil
}
