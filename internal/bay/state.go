package bay

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// State is the state every workflow and step of a command shares: the workspace and stack, the options of the
// command, and what the steps decide.
type State struct {
	pipeline.Shared
	Workspace *Workspace
	Stack     Stack

	// Share adds to bay ps the containers of main the checkout uses in mode share.
	Share bool
	// Containers are the rows of bay ps.
	Containers []Container

	// The flags of bay ls.
	Volumes        bool
	ModesFlag      bool `bay:"modes"`
	PathFlag       bool `bay:"path"`
	ContainersFlag bool `bay:"containers"`
	AllFlag        bool `bay:"all"`
	// Checkouts are main and the docked worktrees, and with --all the undocked ones, for bay ls.
	Checkouts []worktree.Checkout
	// Undocked are the worktrees with no state file, for bay ls, listed in Checkouts too with --all.
	Undocked []worktree.Checkout
	// ContainersOf gives the containers of each project, for bay ls.
	ContainersOf map[string][]engine.Container
	// Sizes gives the size of each volume in bytes, with --volumes only.
	Sizes map[string]int64

	// Branch is the branch of bay dock and bay run.
	Branch string
	// Answers gives the mode of each cargo item, and Confirm answers a yes or no question, false without a terminal.
	Answers Answers
	Confirm func(question string) (bool, error)
	// Adopt says bay dock takes a worktree that has the branch already, at Path. Reset is the checkout that bay reset
	// makes again, nil for bay dock: bay dock adopts it by its path and keeps its dock, offset, project and base.
	// DropVolumes are the volumes bay reset named in its question, and Released says it removed the state file.
	Adopt       bool
	Reset       *worktree.Checkout
	DropVolumes *[]string
	Released    bool
	Path        string
	// Ref is what the worktree checks out, and GitAdd the arguments of git worktree add for it.
	Ref    string
	GitAdd []string
	// Modes, Dock and Offset are what the new worktree gets.
	Modes worktree.Modes
	// Sources are the docks the items in mode share come from, when not main.
	Sources worktree.Sources
	Dock    int
	Offset  int
	// Export is the directory the ref goes to under --dry-run, so Compose reads a worktree that does not exist.
	Export string
	// StartedInMain are the services of main a step started, or would start under --dry-run, so bay dock starts them once. A
	// service of a dock goes in as branch:service.
	StartedInMain []string
	// Free says whether the host can bind a port, compose.Free unless a test sets it.
	Free func(port int) bool

	// bay undock: Worktree removes the worktree, Keep keeps it, Owned removes one bay dock created if it holds no work.
	// KeepBranch says why the branch stays, "" to delete it. Merged is bay prune, which lifts the check of unpushed work.
	Worktree   bool
	Keep       bool
	Owned      bool
	KeepBranch string
	Force      bool
	Merged     bool
	// SkipHooks is bay reset --skip-hooks: no before or after command runs.
	SkipHooks bool
	// NoWait is bay run or bay start without --wait, from --no-wait or containers.wait: false: Compose returns once it
	// started the containers.
	NoWait bool
	// Yes is the flag of bay prune, Candidates the worktrees it found, and Failed the ones it could not remove.
	Yes        bool
	Candidates []worktree.Checkout
	Failed     []worktree.Checkout
	// Pruning are the paths of the worktrees bay prune removes, whose shares of a source no longer keep it.
	Pruning []string
	// Traced records the state of a workflow that runs inside another, as bay prune runs bay undock, for .bay.env.
	Traced func(*State)
}

// Answers gives the mode of each cargo item, from --inherit, the question or the config. volumeUsers are the services
// of main by volume.
type Answers interface {
	Modes(volumeUsers map[string][]string) (worktree.Modes, error)
	// Named gives the dock that --inherit <id>=share@<dock> names, before bay follows its chain, and "" for a plain
	// --inherit <id>=share, which shares from main, by id.
	Named() map[string]string
}

// Skip logs that a step had nothing to do, in both modes: [network create] skip: isolated.
func (s *State) Skip(step interface{ Label() string }, reason string) {
	if s.DryRun {
		s.Workspace.Log.Plan("[" + step.Label() + "] skip: " + reason)
		return
	}
	s.Workspace.Log.Step(step.Label(), "skip: "+reason)
}

// ModeMap gives the modes the new worktree gets, by id.
func (s *State) ModeMap() map[string]string {
	m := map[string]string{}
	for _, mode := range s.Modes {
		m[mode.ID] = mode.Mode
	}
	return m
}

// Container is one row of bay ps.
type Container struct {
	Service, Project, State, Status string
	OOM                             bool
}

// MarshalJSON writes the row as an array, as .bay.env holds it.
func (c Container) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{c.Service, c.Project, c.State, c.Status, c.OOM})
}

// List logs the items a step acted on, the line built by say: one item stays on it, several give "<count> <noun>" and
// go under it. In the tree they lose <project>_ of the checkout, when every item has it.
func (s *State) List(step interface{ Label() string }, noun string, items []string, say func(what string) string) {
	if len(items) == 1 {
		s.Workspace.Log.Step(step.Label(), say(items[0]))
		return
	}
	prefix := ""
	if s.Stack.Workspace != nil && !s.Stack.Checkout.Main() {
		p := s.Stack.Project() + "_"
		if !slices.ContainsFunc(items, func(i string) bool { return !strings.HasPrefix(i, p) }) {
			prefix = p
		}
	}
	s.Workspace.Log.List(step.Label(), say(Count(fmt.Sprint(len(items)))+" "+noun), prefix, items)
}

// Idle logs a step with nothing to do that only --verbose shows in the tree, such as a hook the config does not have.
// Off a terminal and under --dry-run it prints as Skip does.
func (s *State) Idle(step interface{ Label() string }, reason string) {
	if s.DryRun {
		s.Skip(step, reason)
		return
	}
	s.Workspace.Log.Step(step.Label(), "idle: "+reason)
}

// Say logs lines under the label of a step: [network create] orbit-feat-x_bay.
func (s *State) Say(step interface{ Label() string }, lines ...string) {
	for _, line := range lines {
		s.Workspace.Log.Step(step.Label(), line)
	}
}
