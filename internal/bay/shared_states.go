package bay

import (
	"context"
	"slices"
)

// ErrResetMain stops bay reset on main, which has no state file to reset from
var ErrResetMain = Error{Message: "main has no state file: bay reset works on a worktree"}

// SharedProject is a project that runs services the dock uses in mode share, with the Compose names of those services
type SharedProject struct {
	Project string
	Names   []string
}

// LostShare is an item in mode share whose source no longer serves it, and why
type LostShare struct {
	ItemID, From, Reason string
}

// SharedProjects gives the projects that run the services of the dock in mode share: main first, then the dock of
// each source in the order of the config. It reads each source once, and gives the items it no longer serves apart
func (loaded Cargo) SharedProjects(ctx context.Context) ([]SharedProject, []LostShare, error) {
	hangar, sources, modes := loaded.Hangar, loaded.Dock.Sources, loaded.Modes()
	projects := []SharedProject{{Project: hangar.Config.Project}}
	positions := map[string]int{"": 0}
	docks := map[string]*Dock{}
	var lost []LostShare
	for _, item := range hangar.Config.Cargo.Of("services") {
		if modes[item.ID] != "share" {
			continue
		}

		from := sources[item.ID].From
		if from != "" {
			dock, read := docks[from]
			if !read {
				found, ok, err := hangar.Repo.DockOf(ctx, from)
				if err != nil {
					return nil, lost, err
				}
				if ok {
					dock = &found
				}
				docks[from] = dock
			}

			reason := ""
			switch mode, _ := dock.modeOf(item.ID); {
			case dock == nil:
				reason = "is no longer docked"
			case mode != "fresh":
				reason = "no longer runs it fresh"
			}
			if reason != "" {
				lost = append(lost, LostShare{ItemID: item.ID, From: from, Reason: reason})
				continue
			}

			if _, seen := positions[from]; !seen {
				positions[from] = len(projects)
				projects = append(projects, SharedProject{Project: hangar.Load(*dock).Project()})
			}
		}

		position := positions[from]
		projects[position].Names = append(projects[position].Names, item.Names...)
	}

	return slices.DeleteFunc(projects, func(project SharedProject) bool { return len(project.Names) == 0 }), lost, nil
}

// modeOf gives the mode of itemID in a dock that may be gone
func (dock *Dock) modeOf(itemID string) (string, bool) {
	if dock == nil {
		return "", false
	}

	return dock.Modes.Get(itemID)
}

// SharedFromMain gives the services of main that some dock uses in mode share, each once
func (hangar *Hangar) SharedFromMain(ctx context.Context) ([]string, error) {
	docks, err := hangar.Repo.Docks(ctx)
	if err != nil {
		return nil, err
	}

	var shared []string
	for _, dock := range docks {
		for _, name := range hangar.Config.Cargo.ServicesIn(dock.Modes.Map(), "share") {
			if !slices.Contains(shared, name) {
				shared = append(shared, name)
			}
		}
	}

	return shared, nil
}
