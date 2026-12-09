package bay

import (
	"context"
	"slices"
)

// ServiceSource is a dock that runs services in mode share for another, as Compose reaches it
type ServiceSource struct {
	// Name is main, or the branch of the dock, and Main says which, since a dock can be on a branch named main
	Name         string
	Main         bool
	Project, Dir string
	// Unset are the dotenv names of the source, which its Compose calls must not inherit
	Unset    []string
	Services []string
}

// RunningService is the containers of one service of a source, none when it does not run
type RunningService struct {
	Service    string
	Containers []string
}

// ServiceSources gives each dock that runs a service in mode share for dock, main first, with the Compose names of the
// services
func (hangar *Hangar) ServiceSources(ctx context.Context, dock Dock) ([]ServiceSource, error) {
	docks, err := hangar.Repo.Docks(ctx)
	if err != nil {
		return nil, err
	}

	return hangar.serviceSourcesIn(ctx, dock, docks)
}

// serviceSourcesIn is ServiceSources with the docks read already
func (hangar *Hangar) serviceSourcesIn(ctx context.Context, dock Dock, docks []Dock) ([]ServiceSource, error) {
	shares, err := hangar.sourcesIn(ctx, dock, docks)
	if err != nil {
		return nil, err
	}
	var list []ServiceSource
	for _, share := range shares {
		var services []string
		for _, item := range hangar.Config.Cargo.Of("services") {
			if slices.Contains(share.Items, item.ID) {
				services = append(services, item.Names...)
			}
		}
		if len(services) == 0 {
			continue
		}
		cargo, name := hangar.Load(share.Dock), "main"
		if !share.Dock.IsMain() {
			name = share.Dock.RecordedBranch()
		}
		list = append(list, ServiceSource{Name: name, Main: share.Dock.IsMain(), Project: cargo.Project(),
			Dir: share.Dock.Path, Unset: cargo.DotenvNames(), Services: services})
	}

	return list, nil
}

// Started names service of source: by name for main, branch:service for a dock
func (source ServiceSource) Started(service string) string {
	if source.Main {
		return service
	}
	return source.Name + ":" + service
}

// RunningOf gives the containers of each service of source, started or not
func (hangar *Hangar) RunningOf(ctx context.Context, source ServiceSource) ([]RunningService, error) {
	running, err := hangar.Engine.RunningServices(ctx, source.Project)
	if err != nil {
		return nil, err
	}
	found := make([]RunningService, 0, len(source.Services))
	for _, service := range source.Services {
		found = append(found, RunningService{service, running[service]})
	}
	return found, nil
}

// SourceRunning is a source of the services in mode share, with the containers each of its services runs
type SourceRunning struct {
	Source  ServiceSource
	Running []RunningService
}

// RunningShares gives each source of the services dock uses in mode share, main first, with what each runs
func (hangar *Hangar) RunningShares(ctx context.Context, dock Dock) ([]SourceRunning, error) {
	sources, err := hangar.ServiceSources(ctx, dock)
	if err != nil {
		return nil, err
	}

	shares := make([]SourceRunning, len(sources))
	for i, source := range sources {
		running, err := hangar.RunningOf(ctx, source)
		if err != nil {
			return nil, err
		}
		shares[i] = SourceRunning{Source: source, Running: running}
	}

	return shares, nil
}
