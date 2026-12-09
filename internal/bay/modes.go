package bay

import (
	"slices"
	"strings"
)

// Mode is the mode a worktree gave one cargo item, by id.
type Mode struct{ ID, Mode string }

// Modes are the modes of a worktree, in the order its state file holds them.
type Modes []Mode

// Get gives the mode of itemID.
func (modes Modes) Get(itemID string) (string, bool) {
	if position := modes.index(itemID); position >= 0 {
		return modes[position].Mode, true
	}
	return "", false
}

// index gives the position of itemID in modes, or -1
func (modes Modes) index(itemID string) int {
	return slices.IndexFunc(modes, func(mode Mode) bool { return mode.ID == itemID })
}

// Map gives the modes by id.
func (given Modes) Map() map[string]string {
	modes := make(map[string]string, len(given))
	for _, mode := range given {
		modes[mode.ID] = mode.Mode
	}
	return modes
}

// Source is the dock a service item in mode share comes from: the branch of its state file in From, "" for main, and
// in Via the branches of the docks the chain went through to reach it, which bay dock followed once.
type Source struct {
	From string
	Via  []string
}

// Sources are the sources of the items in mode share that do not come straight from main, by id.
type Sources map[string]Source

// Line is the modes as --inherit takes them, with the dock an item shares from: db=share@feat/api
func (modes Modes) Line(sources Sources) string {
	parts := make([]string, len(modes))
	for i, mode := range modes {
		parts[i] = mode.ID + "=" + mode.Mode
		if from := sources[mode.ID].From; from != "" {
			parts[i] += "@" + from
		}
	}

	return strings.Join(parts, " ")
}
