package step

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/worktree"
)

// running is the containers of one service of a provider.
type running struct {
	service    string
	containers []string
}

// provider is a stack that runs services in mode share for a checkout: main, or a dock that the sources name.
type provider struct {
	// name is main, or the branch of the dock, and inMain says which, since a dock can be on a branch named main.
	name         string
	inMain       bool
	project, dir string
	unset        []string
	services     []string
}

// providers gives the stack each service in mode share comes from, main first, then the docks in the order of the
// config. A dock that a source names and that is no longer docked fails.
func providers(ctx context.Context, ws *bay.Workspace, modes map[string]string, sources worktree.Sources) ([]provider,
	error) {
	list := []provider{{name: "main", inMain: true, project: ws.Config.Project, dir: ws.Repo.Main}}
	for _, item := range ws.Config.Cargo.Of("services") {
		if modes[item.ID] != "share" {
			continue
		}
		from := sources[item.ID].From
		i := slices.IndexFunc(list, func(p provider) bool { return p.inMain == (from == "") && p.name == cmp.Or(from, "main") })
		if i < 0 {
			reason, err := ws.StillRuns(ctx, item.ID, from)
			if err != nil {
				return nil, err
			}
			if reason != "" {
				return nil, bay.Errorf("%s shares from %s, which %s. Run bay reset with another source for %s", item.ID,
					from, reason, item.ID)
			}
			c, _, err := ws.DockOf(ctx, from)
			if err != nil {
				return nil, err
			}
			stack := ws.StackFor(c, "")
			list = append(list, provider{name: from, project: stack.Project(), dir: c.Path, unset: stack.DotenvNames()})
			i = len(list) - 1
		}
		list[i].services = append(list[i].services, item.Names...)
	}
	return slices.DeleteFunc(list, func(p provider) bool { return len(p.services) == 0 }), nil
}

// started is how state.StartedInMain records a service a step started: by name for main, branch:service for a dock.
func (p provider) started(service string) string {
	if p.inMain {
		return service
	}
	return p.name + ":" + service
}

// runningIn gives the containers of each service of the provider. Those not running start once state.Confirm says
// yes, and it checks every service first, so a refusal leaves nothing half done.
func runningIn(ctx context.Context, st *bay.State, step interface{ Label() string }, p provider,
	retryWith string) ([]running, error) {
	found, err := containersOf(ctx, st, p)
	if err != nil {
		return nil, err
	}
	var stopped []string
	for _, r := range found {
		if len(r.containers) == 0 && !slices.Contains(st.StartedInMain, p.started(r.service)) &&
			!slices.Contains(stopped, r.service) {
			stopped = append(stopped, r.service)
		}
	}
	if len(stopped) == 0 {
		return found, nil
	}
	names := strings.Join(stopped, ", ")
	ok := false
	if st.Confirm != nil {
		if ok, err = st.Confirm(names + " not running in " + p.name + ". Start them?"); err != nil {
			return nil, err
		}
	}
	if !ok {
		return nil, bay.Error{Message: names + " not running in " + p.name + ". Start it in " + p.name + ", then run " +
			retryWith}
	}
	for _, service := range stopped {
		st.StartedInMain = append(st.StartedInMain, p.started(service))
	}
	ws := st.Workspace
	if st.DryRun {
		ws.Log.Plan("would start " + names + " in " + p.name)
		return found, nil
	}
	if err := ws.Engine.ComposeUp(ctx, p.project, p.dir, p.unset, stopped...); err != nil {
		return nil, err
	}
	st.List(step, "services", stopped, func(what string) string { return "started " + what + " in " + p.name })
	return containersOf(ctx, st, p)
}

func containersOf(ctx context.Context, st *bay.State, p provider) ([]running, error) {
	found := make([]running, 0, len(p.services))
	for _, service := range p.services {
		ids, err := st.Workspace.Engine.Running(ctx, p.project, service)
		if err != nil {
			return nil, err
		}
		found = append(found, running{service, ids})
	}
	return found, nil
}
