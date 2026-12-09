package worktree

import "github.com/emaiax/bay/internal/compose"

// MainDock is the dock of main, which moves no port.
const MainDock = compose.MainDock

// NoDock is the dock of a worktree bay has no state file for: made by git worktree add, or left by bay undock.
const NoDock = -1

// Mode is the mode a worktree gave one cargo item, by id.
type Mode struct{ ID, Mode string }

// Modes are the modes of a worktree, in the order its state file holds them.
type Modes []Mode

// Get gives the mode of id.
func (m Modes) Get(id string) (string, bool) {
	for _, mode := range m {
		if mode.ID == id {
			return mode.Mode, true
		}
	}
	return "", false
}

// Source is the dock a service item in mode share comes from: the branch of its state file in From, "" for main, and
// in Via the branches of the docks the chain went through to reach it, which bay dock followed once.
type Source struct {
	From string
	Via  []string
}

// Sources are the sources of the items in mode share that do not come straight from main, by id.
type Sources map[string]Source

// Checkout is main or a worktree of bay. Branch is the one checked out, or Created on a detached HEAD, and the name comes
// from Created, so a renamed branch keeps its project. Offset is nil in a state file from before offsets.
type Checkout struct {
	Path, Branch, Created string
	// DetachedAt is the short commit of a detached HEAD, "" on a branch.
	DetachedAt string
	Dock       int
	Offset     *int
	Modes      Modes
	Sources    Sources
	Base       string
	// Owns is what bay dock created, from the state file: nil when it does not say.
	Owns *Owns
	// Brought is the hash of each file the cargo copied, from the state file: nil when it does not say.
	Brought map[string]string
}

// Main says whether the checkout is main.
func (c Checkout) Main() bool { return c.Dock == MainDock }

// Docked says whether bay has a state file for the checkout, as main always has.
func (c Checkout) Docked() bool { return c.Dock != NoDock }

// Name is the name of a worktree, or "" for main.
func (c Checkout) Name() string {
	if c.Main() {
		return ""
	}
	if c.Created != "" {
		return Name(c.Created)
	}
	return Name(c.Branch)
}

// Is says whether arg names the worktree: its branch, the branch it was created for, or its name.
func (c Checkout) Is(arg string) bool { return arg == c.Branch || arg == c.Created || arg == c.Name() }
