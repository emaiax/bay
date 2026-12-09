package bay

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/emaiax/bay/internal/bay/cargo"
)

// ModeOption is one answer of the mode question. Value is what Answers gets: a mode, share@ for main, or share@<dock>
// for From, a source of share whose chain ends in End, nil when From runs the item itself
type ModeOption struct {
	Value     string
	From, End *Dock
}

// ModeOptions gives the answers to the mode of item and the one to start on: share offers main, then each dock that can
// be a source. bay reset (self) starts on the recorded mode and source, and offers no chain through self
func ModeOptions(item cargo.Item, docks []Dock, self *Dock) ([]ModeOption, string) {
	docks = slices.SortedFunc(slices.Values(docks), func(first, second Dock) int { return first.Slot - second.Slot })
	dockOf := func(branch string) (Dock, bool) {
		// Is("") matches any worktree with no Created, and "" is main.
		if branch == "" {
			return Dock{}, false
		}
		index := slices.IndexFunc(docks, func(dock Dock) bool { return !dock.IsMain() && dock.Is(branch) })
		if index < 0 {
			return Dock{}, false
		}
		return docks[index], true
	}
	// The branch a chain records, as step.branchOf gives it.
	isSelf := func(branch string) bool { return self != nil && branch == cmp.Or(self.Created, self.Branch) }
	var options []ModeOption
	for _, mode := range item.Ask {
		if mode != "share" {
			options = append(options, ModeOption{Value: mode})
			continue
		}
		options = append(options, ModeOption{Value: "share@"})
		if item.Kind != cargo.ServiceCargo {
			continue
		}
		for _, dock := range docks {
			if end, ok := sourceEnd(item.ID, dock, self, dockOf, isSelf); ok {
				from := dock
				options = append(options, ModeOption{Value: fmt.Sprintf("share@%d", dock.Slot), From: &from, End: end})
			}
		}
	}
	offered := func(mode string) bool {
		return slices.ContainsFunc(options, func(option ModeOption) bool { return option.Value == mode })
	}
	var starts []string
	if self != nil {
		if recorded, ok := self.Modes.Get(item.ID); ok && recorded == "share" {
			// The dock the source was named by: the last one its chain went through, or the end of the chain.
			source := self.Sources[item.ID]
			named := source.From
			if len(source.Via) > 0 {
				named = source.Via[len(source.Via)-1]
			}
			if dock, ok := dockOf(named); ok {
				starts = append(starts, fmt.Sprintf("share@%d", dock.Slot))
			}
			starts = append(starts, "share@")
		} else if ok {
			starts = append(starts, recorded)
		}
	}
	if item.Mode == "share" {
		starts = append(starts, "share@")
	}
	for _, mode := range append(starts, item.Mode) {
		if offered(mode) {
			return options, mode
		}
	}
	return options, item.Mode
}

// sourceEnd says whether dock can be a source of itemID, with the end of its chain: not main or self, and running it
// fresh, or sharing it from a dock that does through no self. End is nil when dock runs the item itself
func sourceEnd(itemID string, dock Dock, self *Dock, dockOf func(string) (Dock, bool),
	isSelf func(string) bool) (*Dock, bool) {
	if dock.IsMain() || (self != nil && dock.Path == self.Path) {
		return nil, false
	}
	switch mode, _ := dock.Modes.Get(itemID); mode {
	case "fresh":
		return nil, true
	case "share":
	default:
		return nil, false
	}
	source := dock.Sources[itemID]
	end, ok := dockOf(source.From)
	if source.From == "" || !ok || isSelf(source.From) || slices.ContainsFunc(source.Via, isSelf) {
		return nil, false
	}
	if mode, _ := end.Modes.Get(itemID); mode != "fresh" {
		return nil, false
	}
	return &end, true
}
