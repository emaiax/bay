package bay

import (
	"cmp"

	"github.com/emaiax/bay/internal/bay/dock"
	"github.com/emaiax/bay/internal/git"
)

// MainSlot is the slot of main, which moves no port.
const MainSlot = dock.MainSlot

// releasedSlot is the slot of a worktree whose state file bay undock already removed, so it is never main. Only
// worktree check safe and worktree remove see such a dock, through DockRemoveReleased
const releasedSlot = -1

// Dock is a worktree that bay docked: the worktree, and the record its state file keeps. Main is dock 0, with no
// state file. Branch is the one checked out, or Created on a detached HEAD, and the name comes from Created, so a
// renamed branch keeps its project. Offset is nil in a state file from before offsets. Cargo is what runs in a dock.
type Dock struct {
	git.Worktree
	Created string
	Slot    int
	Offset  *int
	Modes   Modes
	Sources Sources
	Base    string
	Owns    *Owns             // what bay dock created, from the state file: nil when it does not say
	Brought map[string]string // the hash of each file the cargo copied, from the state file: nil when it does not say
}

// IsMain reports whether the dock is main.
func (docked Dock) IsMain() bool { return docked.Slot == MainSlot }

// Name is the name of a dock, or "" for main.
func (docked Dock) Name() string {
	if docked.IsMain() {
		return ""
	}

	if docked.Created != "" {
		return nameOf(docked.Created)
	}

	return nameOf(docked.Branch)
}

// Project is the Compose project of the dock, in the project of the config
func (docked Dock) Project(project string) string { return projectOf(project, docked.Name()) }

// Host is the host of the dock, in the project of the config
func (docked Dock) Host(project string) string { return hostOf(project, docked.Name()) }

// SlotLabel names the slot of the dock in a sentence: "main dock", or "dock 2"
func (docked Dock) SlotLabel() string { return dock.SlotLabel(docked.Slot) }

// Is reports whether arg names the dock: its branch, the branch it was created for, or its name.
func (docked Dock) Is(arg string) bool {
	return arg == docked.Branch || arg == docked.Created || arg == docked.Name()
}

// RecordedBranch is the branch the state file records for the dock: the one bay dock created, or else the one checked
// out. It names the dock in the sources of other docks
func (docked Dock) RecordedBranch() string { return cmp.Or(docked.Created, docked.Branch) }

// CheckedOut is the branch the worktree is on, "" on a detached HEAD, where Branch holds the one bay dock recorded
func (docked Dock) CheckedOut() string {
	if docked.DetachedAt() != "" && docked.Owns != nil {
		return ""
	}

	return docked.Branch
}
