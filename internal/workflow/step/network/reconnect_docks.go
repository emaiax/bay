package network

import (
	"context"

	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/workflow/run"
)

// ReconnectDocks puts the running containers of the stack back on the network of each dock that shares them, after
// an up. It never fails the command, since the stack is up. Under --dry-run nothing started, so nothing needs it
var ReconnectDocks = run.WorkflowStep{
	Label: "network reconnect docks",
	Run:   runReconnectDocks,
	Plan:  planReconnectDocks,
}

func runReconnectDocks(ctx context.Context, state *run.State) error {
	// Each service shows as its own line of network connect, under the line of its dock
	project := state.Cargo.Project()
	reconnected := state.Hangar.ReconnectDocks(ctx, project, state.Cargo.Dock.Path, state.Reconnect(project, ""))

	// Ctrl-C during the reconnect still exits 130
	if err := ctx.Err(); err != nil {
		return err
	}

	if reconnected == 0 {
		return pipeline.ErrUnchanged
	}

	return nil
}

func planReconnectDocks(context.Context, *run.State) error { return pipeline.ErrUnchanged }
