package bay

import (
	"cmp"
	"context"
	"slices"

	"github.com/emaiax/bay/internal/bay/cargo"
)

// Share links two docks through items in mode share. When feat/web uses the db that runs in feat/api:
//
//	feat/api sees Share{Dock: feat/web, Items: [db]}
//	feat/web sees Share{Dock: feat/api, Items: [db]}
type Share struct {
	Dock  Dock
	Items []string
}

// Name names the other dock by its branch, the one bay dock created on a detached HEAD, or else its path
func (share Share) Name() string {
	return cmp.Or(share.Dock.Branch, share.Dock.Created, share.Dock.Path)
}

// sharedGroup is what a dock takes from one place: main when from is "", or the dock of branch from
type sharedGroup struct {
	from  string
	items []cargo.Item
}

// SharedBy gives the docks that use something running in dock.
// A dock whose db came from main by way of dock uses the db of main, so it does not count
func (docked Dock) SharedBy(docks []Dock) []Share {
	if docked.IsMain() {
		return nil
	}

	branch := docked.RecordedBranch()
	var consumers []Share

	for _, other := range docks {
		if other.Path == docked.Path {
			continue
		}

		var items []string
		for itemID, source := range other.Sources {
			if source.From == branch {
				items = append(items, itemID)
			}
		}

		if len(items) > 0 {
			slices.Sort(items)
			consumers = append(consumers, Share{Dock: other, Items: items})
		}
	}

	return consumers
}

// ConsumersOf returns the docks that lose a file, volume or service when dock stops or goes away
func (hangar *Hangar) ConsumersOf(ctx context.Context, dock Dock) ([]Share, error) {
	if dock.IsMain() {
		return nil, nil
	}

	docks, err := hangar.Repo.Docks(ctx)
	if err != nil {
		return nil, err
	}

	return dock.SharedBy(docks), nil
}

// sourcesIn returns the docks, among docks, where what dock shares actually runs: main first, then each dock it takes
// items from
func (hangar *Hangar) sourcesIn(ctx context.Context, dock Dock, docks []Dock) ([]Share, error) {
	var list []Share

	for _, group := range hangar.sharedBySource(dock) {
		source, ok, err := hangar.sourceDock(ctx, group, docks)
		if err != nil {
			return nil, err
		}

		if ok {
			list = append(list, Share{Dock: source, Items: group.ids()})
		}
	}

	return list, nil
}

func (group sharedGroup) ids() []string {
	ids := make([]string, len(group.items))
	for i, item := range group.items {
		ids[i] = item.ID
	}

	return ids
}

// sharedBySource splits the items dock has in mode share by where they come from:
// main first, then the docks in the order the config lists their items
func (hangar *Hangar) sharedBySource(dock Dock) []sharedGroup {
	groups := []sharedGroup{{from: ""}}

	for _, item := range hangar.Config.Cargo {
		if mode, _ := dock.Modes.Get(item.ID); mode != "share" {
			continue
		}

		from := dock.Sources[item.ID].From
		index := slices.IndexFunc(groups, func(group sharedGroup) bool { return group.from == from })
		if index < 0 {
			groups = append(groups, sharedGroup{from: from})
			index = len(groups) - 1
		}

		groups[index].items = append(groups[index].items, item)
	}

	return slices.DeleteFunc(groups, func(group sharedGroup) bool { return len(group.items) == 0 })
}

// sourceDock finds the dock a group comes from, in docks.
// A dock that is gone gives false when the group has no service, since nothing has to run there
func (hangar *Hangar) sourceDock(ctx context.Context, group sharedGroup, docks []Dock) (Dock, bool, error) {
	if group.from == "" {
		main, err := hangar.Repo.MainDock(ctx)
		return main, err == nil, err
	}

	index := slices.IndexFunc(group.items, func(item cargo.Item) bool { return item.Kind == cargo.ServiceCargo })
	if index >= 0 {
		if err := stillServes(docks, group.items[index].ID, group.from); err != nil {
			return Dock{}, false, err
		}
	}

	dock, ok := dockIn(docks, group.from)

	return dock, ok, nil
}

// stillServes fails when the dock of from no longer runs its own itemID: it was undocked, or itemID left mode fresh there
func stillServes(docks []Dock, itemID, from string) error {
	if reason := stillRuns(docks, itemID, from); reason != "" {
		return Errorf("%s shares from %s, which %s. Run bay reset with another source for %s",
			itemID, from, reason, itemID)
	}

	return nil
}
