package run

import (
	"strings"

	"github.com/emaiax/bay/internal/bay"
)

// The sentences the steps write about the values of bay, which never writes to the console

// Left says what leaving a network means: 2 containers from shop-feat-x_bay, which no longer exists
func Left(missing bay.MissingNetwork) string {
	return Counted(len(missing.Containers), "container") + " from " + Name(missing.Name) + ", which no longer exists"
}

// Disconnects names each container to take off a network: shop-db-1 from shop-feat-x_bay, which no longer exists
func Disconnects(missing bay.MissingNetwork) []string {
	lines := make([]string, len(missing.Containers))
	for i, container := range missing.Containers {
		lines[i] = container + " from " + missing.Name + ", which no longer exists"
	}

	return lines
}

// Back says which dock got its services back: dock shop-feat-x_bay to main
func Back(reconnected bay.Reconnected) string {
	return "dock " + Name(reconnected.Network) + " to " + strings.Join(reconnected.Sources, " and ")
}

// SharesFrom says what the other dock of share takes from source: feat/web shares cache, db from this dock
func SharesFrom(share bay.Share, source string) string {
	return share.Name() + " shares " + strings.Join(share.Items, ", ") + " from " + source
}

// Loses says what the other dock of share loses when its source goes: feat/web loses cache, db
func Loses(share bay.Share) string { return share.Name() + " loses " + strings.Join(share.Items, ", ") }

// Reconnect is what a step hears from bay.Hangar.ReconnectDocks after an up of project: the line of each dock it
// reconnected, after prefix, a warning for each problem, and a debug line for each dock it skipped
func (state *State) Reconnect(project, prefix string) bay.Reconnect {
	return bay.Reconnect{
		Reconnected: func(dock bay.Reconnected) { state.Say(prefix + Back(dock)) },
		Problem: func(problem bay.ReconnectProblem) {
			switch {
			case problem.Dock == "":
				state.Console.Warn("cannot reconnect the docks to " + project + ": " + problem.Err.Error())
			case problem.Skipped:
				state.Console.Debug("reconnect skips " + problem.Dock + ": " + problem.Err.Error())
			case problem.Service == "":
				state.Console.Warn("cannot reconnect the shared services of " + problem.Dock + ": " + problem.Err.Error())
			default:
				state.Console.Warn("cannot reconnect " + problem.Service + " to " + problem.Network + ": " +
					problem.Err.Error())
			}
		},
	}
}
