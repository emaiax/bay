package run

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/git"
	"github.com/emaiax/bay/internal/pipeline"
)

// State is shared by every step of one workflow run. Each group belongs to a resource: the CLI fills in the flags,
// and the steps of that resource fill in the rest, as each group says
type State struct {
	pipeline.Shared
	Hangar *bay.Hangar
	Cargo  bay.Cargo
	// Console is where the steps log
	Console Console `bay:"-"`
	Hooks   Hooks   `bay:",inline"`
	// Force skips the safety checks of bay undock and bay reset
	Force bool

	Worktree   Worktree   `bay:",inline"`
	Items      Items      `bay:",inline"`
	Ports      Ports      `bay:",inline"`
	Containers Containers `bay:",inline"`
	Prune      Prune      `bay:",inline"`
	Listing    Listing    `bay:",inline"`
}

// Worktree is the git worktree behind the dock: where it lives, what it checks out, and what bay undock does with it.
// The worktree steps fill it in, except Preview, which workflow.DockCleanupHint sets
type Worktree struct {
	// Branch comes from the CLI, or from the dock being reset
	Branch string
	// Adopt means the branch already has a worktree at Path, and bay dock takes it over
	Adopt bool
	Path  string
	// Reset is the dock bay reset rebuilds, keeping its slot, offset, project and base. Nil for bay dock.
	// Released is set once bay reset removed its state file
	Reset    *bay.Dock
	Released bool
	// Ref is what to check out, Add the worktree git worktree add makes from it
	Ref string
	Add git.NewWorktree
	// Preview holds the files of the ref under --dry-run, since the worktree does not exist yet
	Preview string
	// Remove and Keep are --remove-worktree and --keep-worktree. bay prune also sets Remove, Merged (no unpushed work
	// check) and Pruning (the worktrees it is removing, so their shares stop protecting a source) on each undock
	Remove  bool `bay:"remove_worktree"`
	Keep    bool
	Merged  bool
	Pruning []string
	// Owned means bay dock created the worktree and it holds no work, so bay undock removes it.
	// KeepBranch explains why the branch stays; empty means delete it
	Owned      bool
	KeepBranch string
}

// Items are the cargo items of the dock, filled in by the cargo steps: how each is inherited, where shared ones come
// from, and what bay starts or drops along the way
type Items struct {
	Modes bay.Modes
	// Sources names the dock each shared item comes from, when it is not main
	Sources bay.Sources
	// Stopped are shared services that are down where they run, found by cargo.CheckStoppedServices
	Stopped []StoppedServices `bay:"-"`
	// StartedInMain keeps bay dock from starting a service twice. A service of another dock is written branch:service
	StartedInMain []string
	// DropVolumes are the volumes bay reset asked about
	DropVolumes *[]string
	// KeepVolumes is bay reset --keep-volumes. The containers stay up, so a dock sharing from this one only loses
	// items that leave fresh
	KeepVolumes bool
	// SkipHooks is bay reset --skip-hooks: no before or after command runs
	SkipHooks bool
}

// Ports are the slot of the dock and how far its published ports shift, picked by dock.PickSlot
type Ports struct {
	Slot   int
	Offset int
}

// Containers covers the Compose stack of the dock: how bay starts it and what bay ps prints, from the container steps
type Containers struct {
	// NoWait returns as soon as Compose started the containers, from --no-wait or containers.wait: false
	NoWait bool
	// Share is bay ps --share, which also lists the main containers this worktree shares
	Share bool
	Rows  []Container `bay:"containers"`
}

// Prune is what bay prune wants to remove, and what it failed to. The dock steps fill it in
type Prune struct {
	Yes        bool
	Candidates []bay.Dock
	Failed     []bay.Dock
}

// Listing is everything bay ls prints, read by the dock steps
type Listing struct {
	// Volumes is --volumes of bay ls, which reads the sizes. The other flags of bay ls belong to cli alone
	Volumes bool
	// Docks are main and every docked worktree. Undocked have no state file and show only with --all
	Docks    []bay.Dock
	Undocked []git.Worktree
	// Broken has one error per worktree skipped for an unreadable state file
	Broken       []string
	ContainersOf map[string][]engine.Container
	// Sizes are volume sizes in bytes, filled only with --volumes
	Sizes map[string]int64
}

// Hooks are what the CLI, or a test, plugs in
type Hooks struct {
	// Answers decides the mode of each item. Yes or no questions go through pipeline.Shared.Confirm instead
	Answers Answers `bay:"-"`
	// Free reports whether a port can be bound. dock.Free unless a test replaces it
	Free func(port int) bool
	// Traced keeps the state of a nested workflow for .bay.env, such as each bay undock that bay prune runs
	Traced func(*State)
}

// Answers decides the mode of each item, from --inherit, a question or the config. volumeUsers maps each volume of
// main to the services that mount it
type Answers interface {
	Modes(volumeUsers map[string][]string) (bay.Modes, error)
	// Named maps each item to the dock --inherit <id>=share@<dock> named, before bay follows the chain. A plain
	// --inherit <id>=share maps to "", which means main
	Named() map[string]string
}

// Container is a row of bay ps
type Container struct {
	Service, Project, State, Status string
	OOM                             bool
}

// MarshalJSON writes the row as a JSON array, to keep .bay.env short
func (container Container) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{container.Service, container.Project, container.State, container.Status, container.OOM})
}

// StoppedServices are shared services that are down in the dock that should run them
type StoppedServices struct {
	Source   bay.ServiceSource
	Services []string
}

// Say logs each line under the current step: [network create] orbit-feat-x_bay
func (state *State) Say(lines ...string) {
	for _, line := range lines {
		state.Console.Step(state.Label, line)
	}
}

// List logs what a step acted on. One item goes on the step line, several become "<count> <noun>" with the items
// below, minus the <project>_ prefix when they all share it
func (state *State) List(noun string, items []string, say func(what string) string) {
	if len(items) == 1 {
		state.Console.Step(state.Label, say(items[0]))
		return
	}
	prefix := ""
	if state.Cargo.Hangar != nil && !state.Cargo.Dock.IsMain() {
		projectPrefix := state.Cargo.Project() + "_"
		if !slices.ContainsFunc(items, func(item string) bool { return !strings.HasPrefix(item, projectPrefix) }) {
			prefix = projectPrefix
		}
	}
	state.Console.List(state.Label, say(Count(fmt.Sprint(len(items)))+" "+noun), prefix, items)
}

// Idle logs a step that had nothing to do and is not worth a line, like a hook the config lacks. Only --verbose
// shows it in the tree. Under --dry-run it behaves like Skip
func (state *State) Idle(reason string) {
	if state.DryRun {
		state.Skip(reason)
		return
	}
	state.Console.Step(state.Label, "idle: "+reason)
}

// Skip logs that a step had nothing to do, with or without --dry-run: [network create] skip: isolated
func (state *State) Skip(reason string) {
	if state.DryRun {
		state.Console.Plan("[" + state.Label + "] skip: " + reason)
		return
	}
	state.Console.Step(state.Label, "skip: "+reason)
}

// NewState starts the state of one workflow run. bay prune makes one per candidate
func NewState(hangar *bay.Hangar, console Console) *State {
	return &State{Hangar: hangar, Console: console}
}
