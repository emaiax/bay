package bay

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// The share graph bay ls --share prints: where the items of a dock come from, and how many docks take from it

// SourceSlots is an item a dock shares from another dock: the dock of its source and the docks its chain went through
type SourceSlots struct {
	ItemID, From string
	Via          []string
}

// SourceSlots gives, by item id, each item docked shares from another dock, each dock named by DockOf
func (docked Dock) SourceSlots(docks []Dock) []SourceSlots {
	list := make([]SourceSlots, 0, len(docked.Sources))
	for _, itemID := range slices.Sorted(maps.Keys(docked.Sources)) {
		source := docked.Sources[itemID]
		slots := SourceSlots{ItemID: itemID, From: DockOf(source.From, docks)}
		for _, branch := range source.Via {
			slots.Via = append(slots.Via, DockOf(branch, docks))
		}
		list = append(list, slots)
	}

	return list
}

// DockOf names the dock of a branch a source records by its slot, or main for none. A branch no longer docked keeps
// its name
func DockOf(branch string, docks []Dock) string {
	if branch == "" {
		return "main"
	}

	index := slices.IndexFunc(docks, func(dock Dock) bool { return !dock.IsMain() && dock.Is(branch) })
	if index < 0 {
		return branch
	}

	return strconv.Itoa(docks[index].Slot)
}

// ConsumerCount counts the other docks that share at least one item from docked
func (docked Dock) ConsumerCount(docks []Dock) int {
	if docked.IsMain() {
		return 0
	}

	count := 0
	for _, other := range docks {
		if other.Path == docked.Path {
			continue
		}
		for _, source := range other.Sources {
			if source.From != "" && docked.Is(source.From) {
				count++
				break
			}
		}
	}

	return count
}

// VolumeSize sums the sizes of the volumes of project: Compose names each one project_key
func VolumeSize(sizes map[string]int64, project string) int64 {
	var total int64
	for volume, size := range sizes {
		if strings.HasPrefix(volume, project+"_") {
			total += size
		}
	}

	return total
}
