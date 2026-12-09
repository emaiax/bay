package bay

import (
	"context"
	"slices"

	"github.com/emaiax/bay/internal/engine"
)

// Reconnected is a dock whose network got back the services of a project: Sources names main or the branch of each
// dock they run in
type Reconnected struct {
	Network string
	Sources []string
}

// ReconnectProblem is what kept ReconnectDocks from a dock. Dock is "" when the docks could not be listed, Service is
// set when one connect failed, and Skipped says the sources of Dock could not be read, which its own bay start fixes
type ReconnectProblem struct {
	Dock, Service, Network string
	Skipped                bool
	Err                    error
}

// Reconnect hears what ReconnectDocks does as it does it: each dock it reconnected and each problem. The log line of a
// dock then follows the connect calls of that dock
type Reconnect struct {
	Reconnected func(Reconnected)
	Problem     func(ReconnectProblem)
}

// ReconnectDocks puts the running containers of project back on the network of each dock that shares them, after an
// up: a container Compose recreates comes back on its own networks only. It skips the dock at path except and never
// fails, since the stack that started is up: a failed connect is a warning, and a dock whose sources cannot be read
// is left to its own bay start. It returns how many docks it reconnected
func (hangar *Hangar) ReconnectDocks(ctx context.Context, project, except string, hear Reconnect) int {
	count := 0
	docks, err := hangar.Repo.Docks(ctx)
	if err != nil {
		hear.Problem(ReconnectProblem{Err: err})
		return count
	}

	for _, dock := range docks {
		if ctx.Err() != nil {
			return count
		}

		cargo := hangar.Load(dock)
		if dock.Path == except || len(cargo.ShareServices()) == 0 {
			continue
		}

		sources, err := hangar.serviceSourcesIn(ctx, dock, docks)
		if err != nil {
			hear.Problem(ReconnectProblem{Dock: dock.Branch, Skipped: true, Err: err})
			continue
		}

		reconnected := Reconnected{Network: cargo.Network()}
		for _, source := range sources {
			if source.Project != project {
				continue
			}

			running, err := hangar.RunningOf(ctx, source)
			if err != nil {
				hear.Problem(ReconnectProblem{Dock: dock.Branch, Err: err})
				continue
			}

			for _, service := range running {
				for _, container := range service.Containers {
					// A service on the network already is the common case here, not worth a line
					connected, err := hangar.Engine.Connect(engine.Quietly(ctx), reconnected.Network, container,
						[]string{service.Service})
					if err != nil {
						hear.Problem(ReconnectProblem{Dock: dock.Branch, Service: service.Service,
							Network: reconnected.Network, Err: err})
						continue
					}

					if connected && !slices.Contains(reconnected.Sources, source.Name) {
						reconnected.Sources = append(reconnected.Sources, source.Name)
					}
				}
			}
		}

		if len(reconnected.Sources) > 0 {
			count++
			hear.Reconnected(reconnected)
		}
	}

	return count
}
