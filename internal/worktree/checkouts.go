package worktree

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/config"
)

// Checkouts are the checkouts of a repo: main, and each worktree that bay created, which has a state file.
type Checkouts struct {
	git  Git
	main string
	// Broken holds the error of each worktree that All skipped for a broken state file.
	Broken []string
	// Undocked holds each worktree that All skipped for having no state file, with its path and branch, dock NoDock.
	Undocked []Checkout
}

// Checkouts gives the checkouts of the repo.
func (r Repo) Checkouts() *Checkouts { return &Checkouts{git: NewGit(r.Main), main: r.Main} }

var (
	worktreeLine = regexp.MustCompile(`(?m)^worktree (.+)$`)
	branchLine   = regexp.MustCompile(`(?m)^branch refs/heads/(.+)$`)
	prunableLine = regexp.MustCompile(`(?m)^prunable`)
	detachedLine = regexp.MustCompile(`(?m)^detached$`)
	headLine     = regexp.MustCompile(`(?m)^HEAD ([0-9a-f]+)$`)
)

// Main is the checkout of main.
func (c *Checkouts) Main(ctx context.Context) (Checkout, error) {
	branch, err := c.git.Read(ctx, "branch", "--show-current")
	if err != nil {
		return Checkout{}, err
	}
	var commit string
	if branch == "" {
		if commit, err = c.git.Read(ctx, "rev-parse", "HEAD"); err != nil {
			return Checkout{}, err
		}
	}
	return Checkout{Path: c.main, Branch: branch, DetachedAt: short(commit), Dock: MainDock, Offset: new(int),
		Modes: Modes{}}, nil
}

// All gives the worktrees of bay, main left out. It skips one deleted by hand, which git lists as prunable, and one
// with a broken state file, whose error goes to Broken so it never breaks the others.
func (c *Checkouts) All(ctx context.Context) ([]Checkout, error) {
	c.Broken, c.Undocked = nil, nil
	blocks, err := c.listed(ctx)
	if err != nil {
		return nil, err
	}
	var all []Checkout
	for _, block := range blocks {
		checkout, ok, err := c.worktree(ctx, block)
		if err != nil {
			return nil, err
		}
		if ok {
			all = append(all, checkout)
		}
	}
	return all, nil
}

// Find gives the checkout of a branch, of its BAY_NAME, of a dock number, or of cwd when arg is "". The branch of main
// and dock 0 give main.
func (c *Checkouts) Find(ctx context.Context, arg, cwd string) (Checkout, error) {
	if arg != "" {
		return c.named(ctx, arg)
	}
	root := Current(ctx, cwd)
	if root == c.main {
		return c.Main(ctx)
	}
	all, err := c.All(ctx)
	if err != nil {
		return Checkout{}, err
	}
	for _, checkout := range all {
		if checkout.Path == root {
			return checkout, nil
		}
	}
	return Checkout{}, fmt.Errorf("%s is not in a worktree of bay. Pass the branch", cwd)
}

func (c *Checkouts) named(ctx context.Context, arg string) (Checkout, error) {
	main, err := c.Main(ctx)
	if err != nil {
		return Checkout{}, err
	}
	dock := IsDock(arg)
	if !dock && main.Branch != "" && arg == main.Branch {
		return main, nil
	}
	all, err := c.All(ctx)
	if err != nil {
		return Checkout{}, err
	}
	if dock {
		return c.onDock(main, all, arg)
	}
	for _, checkout := range all {
		if checkout.Is(arg) {
			return checkout, nil
		}
	}
	var broken strings.Builder
	for _, b := range c.Broken {
		broken.WriteString("\n" + b)
	}
	return Checkout{}, fmt.Errorf("no worktree for %s. Run bay ls%s", config.Quote(arg), broken.String())
}

// AmbiguousError is an argument that is both a dock number and the name of a branch, a usage error.
type AmbiguousError struct{ Arg string }

func (e AmbiguousError) Error() string {
	return e.Arg + " is a dock number and also a branch. Run the command from inside its worktree, with no argument"
}

// A dock number has no leading zero, so 01 stays the name of a branch.
var dockNumber = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)

// IsDock says whether arg reads as a dock number.
func IsDock(arg string) bool { return dockNumber.MatchString(arg) }

// onDock gives the checkout on the dock arg names, 0 for main, or the docked worktree of a branch named arg when no
// checkout is on that dock. A dock and a worktree that both match and differ make it ambiguous: a wrong guess would
// undock or reset the other stack.
func (c *Checkouts) onDock(main Checkout, all []Checkout, arg string) (Checkout, error) {
	docked := slices.Concat([]Checkout{main}, all)
	onDock := -1
	if n, err := strconv.Atoi(arg); err == nil {
		onDock = slices.IndexFunc(docked, func(w Checkout) bool { return w.Dock == n })
	}
	everyone := slices.Concat(docked, c.Undocked)
	named := slices.IndexFunc(everyone, func(w Checkout) bool { return w.Is(arg) })
	switch {
	case onDock >= 0 && named >= 0 && everyone[named].Path != docked[onDock].Path:
		return Checkout{}, AmbiguousError{arg}
	case onDock >= 0:
		return docked[onDock], nil
	case named >= 0 && everyone[named].Docked():
		return everyone[named], nil
	}
	return Checkout{}, fmt.Errorf("no checkout on dock %s. Run bay ls", arg)
}

// listed gives one block of git worktree list --porcelain per checkout, main first.
func (c *Checkouts) listed(ctx context.Context) ([]string, error) {
	out, err := c.git.Run(ctx, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	return strings.Split(out, "\n\n"), nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func (c *Checkouts) worktree(ctx context.Context, block string) (Checkout, bool, error) {
	m := worktreeLine.FindStringSubmatch(block)
	if m == nil || m[1] == c.main || prunableLine.MatchString(block) {
		return Checkout{}, false, nil
	}
	path := m[1]
	if !isDir(path) {
		return Checkout{}, false, nil
	}
	state, err := StateOf(ctx, path)
	if err == nil {
		var data *StateData
		data, err = state.Read()
		if err == nil && data == nil {
			undocked := Checkout{Path: path, Dock: NoDock, DetachedAt: head(block)}
			if b := branchLine.FindStringSubmatch(block); b != nil {
				undocked.Branch = b[1]
			}
			c.Undocked = append(c.Undocked, undocked)
			return Checkout{}, false, nil
		}
		if err == nil {
			branch := data.Branch
			if b := branchLine.FindStringSubmatch(block); b != nil {
				branch = b[1]
			}
			return Checkout{Path: path, Branch: branch, Created: data.Branch, Dock: data.Dock, Offset: data.Offset,
				Modes: data.Modes, Sources: data.Sources, Base: data.Base, Owns: data.Owns, Brought: data.Brought,
				DetachedAt: head(block)}, true, nil
		}
	}
	if ctx.Err() != nil {
		return Checkout{}, false, ctx.Err()
	}
	c.Broken = append(c.Broken, err.Error())
	return Checkout{}, false, nil
}

// head is the short commit of a block of git worktree list --porcelain on a detached HEAD, "" on a branch.
func head(block string) string {
	m := headLine.FindStringSubmatch(block)
	if m == nil || !detachedLine.MatchString(block) {
		return ""
	}
	return short(m[1])
}

// short cuts a commit to the 7 characters bay ls shows, the same for main and the worktrees.
func short(commit string) string { return commit[:min(len(commit), 7)] }
