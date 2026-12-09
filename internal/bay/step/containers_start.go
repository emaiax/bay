package step

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine"
)

// ContainersStart runs docker compose up -d --wait, which can take minutes, then says how many containers run and which
// exited. With NoWait it runs up -d alone and says it did not wait: a count taken then would mean nothing.
type ContainersStart struct{}

func (ContainersStart) Label() string { return "containers start" }

func (s ContainersStart) Run(ctx context.Context, st *bay.State) error {
	ws, project := st.Workspace, st.Stack.Project()
	if err := disconnectMissing(ctx, st, s, project); err != nil {
		return err
	}
	// The line of the step waits for its result: the live line shows the call of Compose meanwhile, and the result
	// fills the line once Compose ends, above what Compose printed.
	if st.NoWait {
		if err := ws.Engine.ComposeUpNoWait(ctx, project, st.Stack.Path(), st.Stack.DotenvNames()); err != nil {
			return err
		}
		// The reconnect of each dock follows the result with its own lines.
		st.Say(s, noWaitSummary)
		reconnectDocks(ctx, st, s, project)
		// Ctrl-C during the reconnect still exits 130.
		return ctx.Err()
	}
	if err := ws.Engine.ComposeUp(ctx, project, st.Stack.Path(), st.Stack.DotenvNames()); err != nil {
		return err
	}
	states, err := ws.Engine.ContainerStates(ctx, project)
	if err != nil {
		return err
	}
	st.Say(s, summary(states))
	reconnectDocks(ctx, st, s, project)
	// Ctrl-C during the reconnect still exits 130.
	return ctx.Err()
}

func (s ContainersStart) DryRun(ctx context.Context, st *bay.State) error {
	if err := disconnectMissing(ctx, st, s, st.Stack.Project()); err != nil {
		return err
	}
	line := "would run docker compose -p " + st.Stack.Project() + " up -d"
	if !st.NoWait {
		line += " --wait"
	}
	st.Workspace.Log.Plan(line)
	return nil
}

// noWaitSummary is the result of an up without --wait, which returns before any healthcheck passes.
const noWaitSummary = "up without waiting for healthchecks: bay ps shows the state of each container"

var number = regexp.MustCompile(`\d+`)

// summary gives one line such as: 13 of 14 containers up. Exited: sidekiq (17), web (129, out of memory). The call of
// Compose under it has the time. The kernel kills a container the Docker VM has no memory for.
func summary(states []engine.ContainerState) string {
	up := 0
	var exited []string
	for _, s := range states {
		switch s.State {
		case "running":
			up++
		case "exited":
			var why []string
			if code := number.FindString(s.Status); code != "" {
				why = append(why, code)
			}
			if s.OOM {
				why = append(why, "out of memory")
			}
			exited = append(exited, s.Service+" ("+strings.Join(why, ", ")+")")
		}
	}
	line := fmt.Sprintf("%d of %d containers up", up, len(states))
	if len(exited) > 0 {
		line += ". Exited: " + strings.Join(exited, ", ")
	}
	return line
}
