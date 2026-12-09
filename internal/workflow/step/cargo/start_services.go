package cargo

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// StartServices starts the services CheckStoppedServices found stopped, in the dock that runs them, before
// anything is made. First it takes the containers of that project off each bay network that no longer exists, since
// Docker refuses to start a container that names a removed network. Right after each up it puts them back on the
// network of each other dock that shares them, so a later up that fails leaves no dock without the earlier ones
var StartServices = run.WorkflowStep{
	Label: "cargo start services",
	Run:   runStartServices,
	Plan:  planStartServices,
}

func runStartServices(ctx context.Context, state *run.State) error {
	if len(state.Items.Stopped) == 0 {
		return pipeline.ErrUnchanged
	}

	for _, stopped := range state.Items.Stopped {
		markStarted(state, stopped)
		_, err := state.Hangar.DisconnectMissing(ctx, stopped.Source.Project, func(network bay.MissingNetwork) {
			state.Say("disconnect " + run.Left(network))
		})
		if err != nil {
			return err
		}

		source := stopped.Source
		if err := state.Hangar.Engine.ComposeUp(ctx, source.Project, source.Dir, source.Unset, stopped.Services...); err != nil {
			return err
		}

		state.List("services", stopped.Services, func(what string) string { return "started " + what + " in " + source.Name })
		// After the line of the start, which takes its compose up call, and each reconnect line follows its own calls
		reconnect(ctx, state, source.Project)
	}

	// Ctrl-C during the reconnect still exits 130
	return ctx.Err()
}

func planStartServices(ctx context.Context, state *run.State) error {
	for _, stopped := range state.Items.Stopped {
		markStarted(state, stopped)
		missing, err := state.Hangar.MissingNetworks(ctx, stopped.Source.Project)
		if err != nil {
			return err
		}

		for _, network := range missing {
			for _, line := range run.Disconnects(network) {
				state.Console.Plan("would disconnect " + line)
			}
		}

		state.Console.Plan("would start " + strings.Join(stopped.Services, ", ") + " in " + stopped.Source.Name)
	}

	return nil
}

// reconnect puts the services of project back on the docks that share them, right after their up, so an up that
// fails later leaves no dock without the earlier ones
func reconnect(ctx context.Context, state *run.State, project string) {
	state.Hangar.ReconnectDocks(ctx, project, state.Cargo.Dock.Path, state.Reconnect(project, "reconnect "))
}

// markStarted records the services in StartedInMain, under --dry-run too, so the next check of the command skips them
func markStarted(state *run.State, stopped run.StoppedServices) {
	for _, service := range stopped.Services {
		state.Items.StartedInMain = append(state.Items.StartedInMain, stopped.Source.Started(service))
	}
}
