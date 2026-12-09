package step

import (
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
)

// ContainersStop runs docker compose stop for the checkout: the containers stay, with their networks and volumes, and
// bay start runs them again. It warns the docks that share from the checkout, and goes on: bay start undoes it.
type ContainersStop struct{}

func (ContainersStop) Label() string { return "containers stop" }

func (s ContainersStop) Run(ctx context.Context, st *bay.State) error {
	ws, project := st.Workspace, st.Stack.Project()
	if err := warnConsumers(ctx, st); err != nil {
		return err
	}
	// The line comes first, so on a terminal the project heads the screen of Compose.
	st.Say(s, project)
	if err := ws.Engine.ComposeStop(ctx, project, st.Stack.Path(), st.Stack.DotenvNames()); err != nil {
		return err
	}
	if !st.Stack.Checkout.Main() {
		return nil
	}
	// The services of main that some worktree uses in mode share.
	all, err := ws.Checkouts().All(ctx)
	if err != nil {
		return err
	}
	var shared []string
	for _, c := range all {
		for _, name := range ws.Config.Cargo.ServicesIn(ws.StackFor(c, "").Modes(), "share") {
			if !slices.Contains(shared, name) {
				shared = append(shared, name)
			}
		}
	}
	if len(shared) > 0 {
		ws.Log.Warn("the worktrees lose " + strings.Join(shared, ", ") + " of main until bay start in main dock")
	}
	return nil
}

func (ContainersStop) DryRun(ctx context.Context, st *bay.State) error {
	if err := warnConsumers(ctx, st); err != nil {
		return err
	}
	st.Workspace.Log.Plan("would run docker compose -p " + st.Stack.Project() + " stop")
	return nil
}

// warnConsumers warns each dock that shares an item from the checkout, before it stops: bay start brings the containers
// back on the networks they had.
func warnConsumers(ctx context.Context, st *bay.State) error {
	consumers, err := consumersOf(ctx, st.Workspace, st.Stack.Checkout, nil)
	for _, c := range consumers {
		st.Workspace.Log.Warn(c.loses() + " until bay start " + st.Stack.Checkout.Branch)
	}
	return err
}
