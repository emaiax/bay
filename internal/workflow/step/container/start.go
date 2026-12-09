package container

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/engine"
)

// Start runs docker compose up -d --wait, which can take minutes, then says how many containers run and which
// exited. With NoWait it runs up -d alone and says it did not wait: a count taken then would mean nothing.
var Start = run.WorkflowStep{
	Label: "container start",
	Run:   runStart,
	Plan:  planStart,
}

func runStart(ctx context.Context, state *run.State) error {
	hangar, project := state.Hangar, state.Cargo.Project()
	// The line of the step waits for its result: the live line shows the call of Compose meanwhile, and the result
	// fills the line once Compose ends, above what Compose printed.
	if state.Containers.NoWait {
		if err := hangar.Engine.ComposeUpNoWait(ctx, project, state.Cargo.Dock.Path, state.Cargo.DotenvNames()); err != nil {
			return err
		}
		state.Say(noWaitSummary)
		return nil
	}
	if err := hangar.Engine.ComposeUp(ctx, project, state.Cargo.Dock.Path, state.Cargo.DotenvNames()); err != nil {
		return err
	}
	states, err := hangar.Engine.ContainerStates(ctx, project)
	if err != nil {
		return err
	}
	state.Say(summary(states))
	return nil
}

func planStart(_ context.Context, state *run.State) error {
	line := "would run docker compose -p " + state.Cargo.Project() + " up -d"
	if !state.Containers.NoWait {
		line += " --wait"
	}
	state.Console.Plan(line)
	return nil
}

// noWaitSummary is the result of an up without --wait, which returns before any healthcheck passes.
const noWaitSummary = "up without waiting for healthchecks: bay ps shows the state of each container"

var number = regexp.MustCompile(`\d+`)

// summary gives one line such as: 13 of 14 containers up. Exited: sidekiq (17), web (129, out of memory). The call of
// Compose under it has the time. The kernel kills a container the Docker VM has no memory for.
func summary(states []engine.ContainerState) string {
	running := 0
	var exited []string
	for _, containerState := range states {
		switch containerState.State {
		case "running":
			running++
		case "exited":
			var why []string
			if code := number.FindString(containerState.Status); code != "" {
				why = append(why, code)
			}
			if containerState.OOM {
				why = append(why, "out of memory")
			}
			exited = append(exited, containerState.Service+" ("+strings.Join(why, ", ")+")")
		}
	}
	line := fmt.Sprintf("%d of %d containers up", running, len(states))
	if len(exited) > 0 {
		line += ". Exited: " + strings.Join(exited, ", ")
	}
	return line
}
