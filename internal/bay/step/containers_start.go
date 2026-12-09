package step

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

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
	if st.NoWait {
		st.Say(s, "docker compose up -d, without --wait")
		started := time.Now()
		if err := ws.Engine.ComposeUpNoWait(ctx, project, st.Stack.Path(), st.Stack.DotenvNames()); err != nil {
			return err
		}
		// The summary follows the output of Compose, and the reconnect of each dock follows it with its own lines.
		st.Say(s, noWaitSummary(time.Since(started)))
		reconnectDocks(ctx, st, s, project)
		// Ctrl-C during the reconnect still exits 130.
		return ctx.Err()
	}
	st.Say(s, "docker compose up -d --wait, this can take minutes")
	started := time.Now()
	if err := ws.Engine.ComposeUp(ctx, project, st.Stack.Path(), st.Stack.DotenvNames()); err != nil {
		return err
	}
	took := time.Since(started)
	states, err := ws.Engine.ContainerStates(ctx, project)
	if err != nil {
		return err
	}
	st.Say(s, summary(states, took))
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

// noWaitSummary is the line after an up without --wait, which returns before any healthcheck passes.
func noWaitSummary(took time.Duration) string {
	return "compose up returned in " + duration(took) + " without waiting for healthchecks: bay ps shows the state of each container"
}

var number = regexp.MustCompile(`\d+`)

// summary gives one line such as: 13 of 14 containers up in 7m42s. Exited: sidekiq (17), web (129, out of memory).
// The kernel kills a container the Docker VM has no memory for.
func summary(states []engine.ContainerState, took time.Duration) string {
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
	line := fmt.Sprintf("%d of %d containers up in %s", up, len(states), duration(took))
	if len(exited) > 0 {
		line += ". Exited: " + strings.Join(exited, ", ")
	}
	return line
}

func duration(d time.Duration) string {
	seconds := int(math.Round(d.Seconds()))
	if minutes := seconds / 60; minutes > 0 {
		return fmt.Sprintf("%dm%ds", minutes, seconds%60)
	}
	return fmt.Sprintf("%ds", seconds)
}
