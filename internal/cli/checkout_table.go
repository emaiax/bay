package cli

import (
	"maps"
	"math"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/worktree"
)

// CheckoutTable gives the table of bay ls by dock, a column per flag, --containers under each row and ~ for home.
// The row of current, the checkout bay runs in, starts with * painted by mark, every other line with two spaces.
func CheckoutTable(st *bay.State, project string, home *string, current string, mark func(string) string) []string {
	checkouts := slices.Clone(st.Checkouts)
	sortCheckouts(checkouts)
	header := []string{"DOCK", "BRANCH", "HOST", "CONTAINERS"}
	if st.Volumes {
		header = append(header, "VOLUMES")
	}
	if st.ModesFlag {
		header = append(header, "MODES")
	}
	if st.PathFlag {
		header = append(header, "PATH")
	}
	// The columns of sources show only once a dock shares from another, so bay ls stays as it was without one.
	sharing := slices.ContainsFunc(checkouts, func(c worktree.Checkout) bool { return len(c.Sources) > 0 })
	if sharing {
		header = append(header, "SHARES FROM", "SHARED BY")
	}
	rows := [][]string{header}
	for _, c := range checkouts {
		row := checkoutRow(st, c, project, home)
		if sharing {
			row = append(row, sharesFrom(c, checkouts), sharedBy(c, checkouts))
		}
		rows = append(rows, row)
	}
	lines := Table(rows)
	for i := range lines {
		if i > 0 && checkouts[i-1].Path == current {
			lines[i] = mark("* " + lines[i])
		} else {
			lines[i] = "  " + lines[i]
		}
	}
	if !st.ContainersFlag {
		return lines
	}
	indent := strings.Repeat(" ", 2+len(header[0])+len(gap)+2)
	out := []string{lines[0]}
	for i, c := range checkouts {
		out = append(out, lines[i+1])
		if !c.Docked() {
			continue
		}
		out = append(out, listed(st.ContainersOf[worktree.Project(project, c.Name())], indent)...)
	}
	return out
}

func checkoutRow(st *bay.State, c worktree.Checkout, project string, home *string) []string {
	if !c.Docked() {
		return undockedRow(st, c, home)
	}
	name := worktree.Project(project, c.Name())
	dock, branch := strconv.Itoa(c.Dock), branchCell(c)
	if c.Main() {
		dock = "main"
		branch = branchCell(c) + " (main)"
	}
	list := st.ContainersOf[name]
	running := 0
	for _, container := range list {
		if container.State == "running" {
			running++
		}
	}
	row := []string{dock, branch, worktree.Host(project, c.Name()), strconv.Itoa(running) + "/" + strconv.Itoa(len(list))}
	if st.Volumes {
		var total int64
		for volume, size := range st.Sizes {
			if strings.HasPrefix(volume, name+"_") {
				total += size
			}
		}
		row = append(row, human(total))
	}
	if st.ModesFlag {
		modes := make([]string, len(c.Modes))
		for i, m := range c.Modes {
			modes[i] = m.ID + "=" + m.Mode
		}
		row = append(row, strings.Join(modes, " "))
	}
	if st.PathFlag {
		row = append(row, tilde(c.Path, home))
	}
	return row
}

// sharesFrom gives each item a dock shares from another dock, by id, with the dock of its source and the docks its
// chain went through: db ← 1 via 4.
func sharesFrom(c worktree.Checkout, checkouts []worktree.Checkout) string {
	if len(c.Sources) == 0 {
		return "-"
	}
	var parts []string
	for _, id := range slices.Sorted(maps.Keys(c.Sources)) {
		source := c.Sources[id]
		part := id + " ← " + dockOf(source.From, checkouts)
		if len(source.Via) > 0 {
			via := make([]string, len(source.Via))
			for i, branch := range source.Via {
				via[i] = dockOf(branch, checkouts)
			}
			part += " via " + strings.Join(via, ", ")
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ", ")
}

// dockOf names the dock of a branch that a source records, or main for none. A branch no longer docked keeps its name.
func dockOf(branch string, checkouts []worktree.Checkout) string {
	if branch == "" {
		return "main"
	}
	i := slices.IndexFunc(checkouts, func(c worktree.Checkout) bool { return c.Docked() && !c.Main() && c.Is(branch) })
	if i < 0 {
		return branch
	}
	return strconv.Itoa(checkouts[i].Dock)
}

// sharedBy gives how many docks share an item from c: 1 dock, 2 docks.
func sharedBy(c worktree.Checkout, checkouts []worktree.Checkout) string {
	if !c.Docked() || c.Main() {
		return "-"
	}
	n := 0
	for _, d := range checkouts {
		if d.Path == c.Path {
			continue
		}
		for _, s := range d.Sources {
			if s.From != "" && c.Is(s.From) {
				n++
				break
			}
		}
	}
	switch n {
	case 0:
		return "-"
	case 1:
		return "1 dock"
	}
	return strconv.Itoa(n) + " docks"
}

// undockedRow is a worktree bay has no state file for: its branch and path, and - where bay knows nothing.
func undockedRow(st *bay.State, c worktree.Checkout, home *string) []string {
	row := []string{"-", branchCell(c), "-", "-"}
	if st.Volumes {
		row = append(row, "-")
	}
	if st.ModesFlag {
		row = append(row, "-")
	}
	if st.PathFlag {
		row = append(row, tilde(c.Path, home))
	}
	return row
}

// detached is 1 for a checkout on a detached HEAD and 0 on a branch, so the sort puts the detached ones last.
func detached(c worktree.Checkout) int {
	if c.DetachedAt != "" {
		return 1
	}
	return 0
}

// rank is the dock of a checkout for the sort, after every dock for one with no state file.
func rank(c worktree.Checkout) int {
	if !c.Docked() {
		return math.MaxInt
	}
	return c.Dock
}

var exitCode = regexp.MustCompile(`^Exited (\(\d+\))`)

// listed gives the containers of a checkout under its row, by service: the state, with the exit code of one that
// exited.
func listed(list []engine.Container, indent string) []string {
	list = slices.Clone(list)
	slices.SortStableFunc(list, func(a, b engine.Container) int { return strings.Compare(a.Service, b.Service) })
	width := 0
	for _, c := range list {
		width = max(width, len([]rune(c.Service)))
	}
	lines := make([]string, len(list))
	for i, c := range list {
		state := c.State
		if m := exitCode.FindStringSubmatch(c.Status); m != nil {
			state += " " + m[1]
		}
		lines[i] = indent + ljust(c.Service, width) + gap + state
	}
	return lines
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

// branchCell is the branch of a checkout. On a detached HEAD it adds the commit, after the branch bay docked it for, or
// before the folder of a checkout with no branch, which tells those apart.
func branchCell(c worktree.Checkout) string {
	if c.DetachedAt != "" && c.Branch != "" {
		return c.Branch + " (detached " + c.DetachedAt + ")"
	}
	if c.DetachedAt != "" {
		return "(detached " + c.DetachedAt + ") " + filepath.Base(c.Path)
	}
	return c.Branch
}
