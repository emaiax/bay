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
	// The line comes first, so on a terminal the project heads the screen of Compose.
	st.Say(s, project)
	err := st.Workspace.Engine.ComposeDown(ctx, project, st.Stack.Path(), st.Stack.DotenvNames())
	if err == nil || !st.Force || ctx.Err() != nil {
		return err
	}
	if err := st.Workspace.Engine.RemoveProject(ctx, project); err != nil {
		return err
	}
	st.Say(s, "removed by label")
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
