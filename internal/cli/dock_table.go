package cli

import (
	"math"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/git"
)

// lsColumns are the flags of bay ls the table reads, and the home that its paths start with ~ for
type lsColumns struct {
	modes, path, containers, all bool
	home                         *string
}

// dockTable gives the table of bay ls by dock, a column per flag, --containers under each row and ~ for home.
// The row of current, the worktree bay runs in, starts with * painted by mark, every other line with two spaces.
func dockTable(state *run.State, project string, columns lsColumns, current string, mark func(string) string) []string {
	docks := state.Listing.Docks
	var undocked []git.Worktree
	if columns.all {
		undocked = state.Listing.Undocked
	}
	list := listRows(slices.Clone(docks), undocked)
	header := []string{"DOCK", "BRANCH", "HOST", "CONTAINERS"}
	if state.Listing.Volumes {
		header = append(header, "VOLUMES")
	}
	if columns.modes {
		header = append(header, "MODES")
	}
	if columns.path {
		header = append(header, "PATH")
	}
	// The columns of sources show only once a dock shares from another, so bay ls stays as it was without one.
	sharing := slices.ContainsFunc(docks, func(dock bay.Dock) bool { return len(dock.Sources) > 0 })
	if sharing {
		header = append(header, "SHARES FROM", "SHARED BY")
	}
	rows := [][]string{header}
	for _, listed := range list {
		if listed.dock == nil {
			row := undockedRow(state, listed.Worktree, columns)
			if sharing {
				row = append(row, "-", "-")
			}
			rows = append(rows, row)
			continue
		}
		row := dockRow(state, *listed.dock, project, columns)
		if sharing {
			row = append(row, sharesFrom(*listed.dock, docks), sharedBy(*listed.dock, docks))
		}
		rows = append(rows, row)
	}
	lines := alignRows(rows)
	for i := range lines {
		if i > 0 && list[i-1].Path == current {
			lines[i] = mark("* " + lines[i])
		} else {
			lines[i] = "  " + lines[i]
		}
	}
	if !columns.containers {
		return lines
	}
	indent := strings.Repeat(" ", 2+len(header[0])+len(gap)+2)
	out := []string{lines[0]}
	for i, row := range list {
		out = append(out, lines[i+1])
		if row.dock == nil {
			continue
		}
		out = append(out, listed(state.Listing.ContainersOf[row.dock.Project(project)], indent)...)
	}
	return out
}

func dockRow(state *run.State, docked bay.Dock, project string, columns lsColumns) []string {
	name := docked.Project(project)
	dock, branch := strconv.Itoa(docked.Slot), branchCell(docked.Worktree)
	if docked.IsMain() {
		dock = "main"
		branch += " (main)"
	}
	list := state.Listing.ContainersOf[name]
	running := 0
	for _, container := range list {
		if container.State == "running" {
			running++
		}
	}
	row := []string{dock, branch, docked.Host(project), strconv.Itoa(running) + "/" + strconv.Itoa(len(list))}
	if state.Listing.Volumes {
		row = append(row, human(bay.VolumeSize(state.Listing.Sizes, name)))
	}
	if columns.modes {
		modes := make([]string, len(docked.Modes))
		for i, mode := range docked.Modes {
			modes[i] = mode.ID + "=" + mode.Mode
		}
		row = append(row, strings.Join(modes, " "))
	}
	if columns.path {
		row = append(row, tilde(docked.Path, columns.home))
	}
	return row
}

// sharesFrom gives each item a dock shares from another dock, by id, with the dock of its source and the docks its
// chain went through: db ← 1 via 4.
func sharesFrom(dock bay.Dock, docks []bay.Dock) string {
	slots := dock.SourceSlots(docks)
	if len(slots) == 0 {
		return "-"
	}
	parts := make([]string, len(slots))
	for i, slot := range slots {
		parts[i] = slot.ItemID + " ← " + slot.From
		if len(slot.Via) > 0 {
			parts[i] += " via " + strings.Join(slot.Via, ", ")
		}
	}
	return strings.Join(parts, ", ")
}

// sharedBy gives how many docks share an item from dock: 1 dock, 2 docks.
func sharedBy(dock bay.Dock, docks []bay.Dock) string {
	switch count := dock.ConsumerCount(docks); count {
	case 0:
		return "-"
	case 1:
		return "1 dock"
	default:
		return strconv.Itoa(count) + " docks"
	}
}

// undockedRow is a worktree bay has no state file for: its branch and path, and - where bay knows nothing.
func undockedRow(state *run.State, worktree git.Worktree, columns lsColumns) []string {
	row := []string{"-", branchCell(worktree), "-", "-"}
	if state.Listing.Volumes {
		row = append(row, "-")
	}
	if columns.modes {
		row = append(row, "-")
	}
	if columns.path {
		row = append(row, tilde(worktree.Path, columns.home))
	}
	return row
}

// detached is 1 for a worktree on a detached HEAD and 0 on a branch, so the sort puts the detached ones last.
func detached(row listRow) int {
	if row.Detached {
		return 1
	}
	return 0
}

// rank is the dock of a worktree for the sort, after every dock for one with no state file.
func rank(row listRow) int {
	if row.dock == nil {
		return math.MaxInt
	}
	return row.dock.Slot
}

var exitCode = regexp.MustCompile(`^Exited (\(\d+\))`)

// listed gives the containers of a worktree under its row, by service: the state, with the exit code of one that
// exited.
func listed(list []engine.Container, indent string) []string {
	list = slices.Clone(list)
	slices.SortStableFunc(list, func(first, second engine.Container) int { return strings.Compare(first.Service, second.Service) })
	width := 0
	for _, container := range list {
		width = max(width, len([]rune(container.Service)))
	}
	lines := make([]string, len(list))
	for i, container := range list {
		state := container.State
		if match := exitCode.FindStringSubmatch(container.Status); match != nil {
			state += " " + match[1]
		}
		lines[i] = indent + ljust(container.Service, width) + gap + state
	}
	return lines
}

// home is the HOME of bay, or nil when it is unset, for tilde
func (runner *runner) home() *string {
	if homeDir, ok := runner.deps.Env["HOME"]; ok {
		return &homeDir
	}
	return nil
}

// tilde writes the home directory of a path as ~, as a shell prints it.
func tilde(path string, home *string) string {
	// An empty HOME that is set starts every absolute path, so it gets ~ in front. home is nil when unset.
	if home != nil && (path == *home || strings.HasPrefix(path, *home+"/")) {
		return "~" + strings.TrimPrefix(path, *home)
	}
	return path
}

var units = []string{"B", "kB", "MB", "GB", "TB"}

// human writes a size in bytes with one decimal at most, as 1.5GB.
func human(bytes int64) string {
	power := 0
	if bytes > 0 {
		power = min(int(math.Floor(math.Log(float64(bytes))/math.Log(1000))), len(units)-1)
	}
	value := math.Round(float64(bytes)/math.Pow(1000, float64(power))*10) / 10
	return strings.TrimSuffix(strconv.FormatFloat(value, 'f', -1, 64), ".0") + units[power]
}

// branchCell is the branch of a worktree. On a detached HEAD it adds the commit, after the branch bay docked it for, or
// before the folder of a worktree with no branch, which tells those apart.
func branchCell(worktree git.Worktree) string {
	if worktree.Detached && worktree.Branch != "" {
		return worktree.Branch + " (detached " + worktree.DetachedAt() + ")"
	}
	if worktree.Detached {
		return "(detached " + worktree.DetachedAt() + ") " + filepath.Base(worktree.Path)
	}
	return worktree.Branch
}
