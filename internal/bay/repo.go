package bay

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/compose/parser"
	"github.com/emaiax/bay/internal/git"
)

// Repo is the git repo with what bay reads from it: its docks, and the Compose files every dock follows. It keeps
// nothing: each call asks git again.
type Repo struct{ git.Repo }

// FindRepo returns the repo that dir is in, from main or a worktree, whose git runs with env, as KEY=value
func FindRepo(ctx context.Context, dir string, env []string) (Repo, error) {
	repo, err := git.Find(ctx, dir, env)

	return Repo{repo}, err
}

// ComposeFiles are the Compose file of main and the name of its override, which every worktree follows.
func (repo Repo) ComposeFiles() parser.Files { return parser.Files{Dir: repo.MainPath} }

// MainDock returns the dock of main, slot 0, from the list of worktrees
func (repo Repo) MainDock(ctx context.Context) (Dock, error) {
	worktrees, err := repo.Worktrees(ctx)
	if err != nil {
		return Dock{}, err
	}

	for _, worktree := range worktrees {
		if worktree.Path == repo.MainPath {
			return mainDock(worktree), nil
		}
	}

	return repo.mainByHead(ctx)
}

// mainDock gives the dock of main from its worktree
func mainDock(worktree git.Worktree) Dock {
	return Dock{Worktree: worktree, Slot: MainSlot, Offset: new(int), Modes: Modes{}}
}

// mainByHead asks git for the branch and HEAD of main, which a bare repo lists under another path
func (repo Repo) mainByHead(ctx context.Context) (Dock, error) {
	main := repo.In(repo.MainPath)

	branch, err := main.CurrentBranch(ctx)
	if err != nil {
		return Dock{}, err
	}

	// On a detached HEAD, main shows its commit instead of a branch.
	var commit string
	if branch == "" {
		if commit, err = main.Head(ctx); err != nil {
			return Dock{}, err
		}
	}

	worktree := main
	worktree.Branch, worktree.Commit, worktree.Detached = branch, commit, branch == ""

	return mainDock(worktree), nil
}

// Docks returns the docked worktrees, without main.
func (repo Repo) Docks(ctx context.Context) ([]Dock, error) {
	listing, err := repo.List(ctx)

	return listing.Docked, err
}

// DockOf returns the docked worktree of branch. A branch is never read as a slot.
func (repo Repo) DockOf(ctx context.Context, branch string) (Dock, bool, error) {
	docks, err := repo.Docks(ctx)
	if err != nil {
		return Dock{}, false, err
	}

	dock, ok := dockIn(docks, branch)

	return dock, ok, nil
}

// dockIn finds the dock of branch in docks
func dockIn(docks []Dock, branch string) (Dock, bool) {
	index := slices.IndexFunc(docks, func(dock Dock) bool { return dock.Is(branch) })
	if index < 0 {
		return Dock{}, false
	}

	return docks[index], true
}

// Listing is the worktrees of the repo, sorted by their state file, and main apart
type Listing struct {
	Main     Dock           // main, slot 0
	Docked   []Dock         // the worktrees with a state file
	Undocked []git.Worktree // the worktrees with none: a worktree with no dock is only a worktree
	Broken   []string       // one error for each worktree with a state file bay cannot read
}

// List returns the worktrees of the repo, main apart. A broken state file goes to Broken and never stops the
// others
func (repo Repo) List(ctx context.Context) (Listing, error) {
	worktrees, err := repo.Worktrees(ctx)
	if err != nil {
		return Listing{}, err
	}

	var listing Listing
	for _, worktree := range worktrees {
		if err := repo.sort(ctx, worktree, &listing); err != nil {
			return Listing{}, err
		}
	}

	if listing.Main.Path == "" {
		if listing.Main, err = repo.mainByHead(ctx); err != nil {
			return Listing{}, err
		}
	}

	return listing, nil
}

// sort adds one worktree to listing, or main as Listing.Main. It skips a worktree deleted by hand, which git marks
// prunable. Only a cancelled context stops the listing
func (repo Repo) sort(ctx context.Context, worktree git.Worktree, listing *Listing) error {
	if worktree.Path == repo.MainPath {
		listing.Main = mainDock(worktree)
		return nil
	}
	if worktree.Prunable || !isDir(worktree.Path) {
		return nil
	}

	record, err := readRecord(ctx, worktree)

	switch {
	case err != nil && ctx.Err() != nil:
		return ctx.Err()
	case err != nil:
		listing.Broken = append(listing.Broken, err.Error())
	case record == nil:
		listing.Undocked = append(listing.Undocked, worktree)
	default:
		dock := Dock{
			Worktree: worktree,
			Created:  record.Branch,
			Slot:     record.Slot,
			Offset:   record.Offset,
			Modes:    record.Modes,
			Sources:  record.Sources,
			Base:     record.Base,
			Owns:     record.Owns,
			Brought:  record.Brought,
		}
		// git knows the current branch. The state file keeps the one bay created, for a detached HEAD.
		dock.Branch = cmp.Or(worktree.Branch, record.Branch)
		listing.Docked = append(listing.Docked, dock)
	}

	return nil
}

// readRecord returns what the state file of the worktree at path holds, nil when it has none.
func readRecord(ctx context.Context, worktree git.Worktree) (*Record, error) {
	state, err := StateFileOf(ctx, worktree)
	if err != nil {
		return nil, err
	}

	return state.Read()
}

func isDir(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}

// Undocked finds a worktree with no state file by its branch, or with arg "" the one that holds cwd. A detached
// worktree has no branch to name it, so it is never found
func (repo Repo) Undocked(ctx context.Context, arg, cwd string) (git.Worktree, bool, error) {
	listing, err := repo.List(ctx)
	if err != nil {
		return git.Worktree{}, false, err
	}

	root := ""
	if arg == "" {
		root = git.Current(ctx, cwd, repo.Env())
	}
	for _, worktree := range listing.Undocked {
		if worktree.Branch != "" && (arg != "" && worktree.Branch == arg || arg == "" && worktree.Path == root) {
			return worktree, true, nil
		}
	}

	return git.Worktree{}, false, nil
}

// Find returns the dock that arg names: a branch, a BAY_NAME or a dock number. With arg "", it returns the dock that
// holds cwd. The branch of main and dock 0 both return main.
func (repo Repo) Find(ctx context.Context, arg, cwd string) (Dock, error) {
	if arg != "" {
		return repo.named(ctx, arg)
	}

	root := git.Current(ctx, cwd, repo.Env())
	if root == repo.MainPath {
		return repo.MainDock(ctx)
	}

	docks, err := repo.Docks(ctx)
	if err != nil {
		return Dock{}, err
	}

	for _, dock := range docks {
		if dock.Path == root {
			return dock, nil
		}
	}

	return Dock{}, fmt.Errorf("%s is not in a worktree of bay. Pass the branch", cwd)
}

// named returns the dock that arg names. The error of a name with no match lists the broken state files.
func (repo Repo) named(ctx context.Context, arg string) (Dock, error) {
	listing, err := repo.List(ctx)
	if err != nil {
		return Dock{}, err
	}

	main := listing.Main
	slot := IsSlot(arg)
	if !slot && main.Branch != "" && arg == main.Branch {
		return main, nil
	}

	if slot {
		return onSlot(main, listing, arg)
	}

	for _, dock := range listing.Docked {
		if dock.Is(arg) {
			return dock, nil
		}
	}

	var broken strings.Builder
	for _, branch := range listing.Broken {
		broken.WriteString("\n" + branch)
	}

	return Dock{}, fmt.Errorf("no worktree for %s. Run bay ls%s", config.Quote(arg), broken.String())
}

// A dock number has no leading zero, so 01 stays a branch name.
var slotNumber = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)

// IsSlot reports whether arg reads as a dock number.
func IsSlot(arg string) bool { return slotNumber.MatchString(arg) }

// onSlot returns the dock on slot arg, 0 for main. With no dock on that slot, it returns the dock of a branch named
// arg. When a slot and a branch both match and differ, it fails: a wrong guess would undock or reset the other stack.
// A worktree with no dock that has the branch counts when no dock does.
func onSlot(main Dock, listing Listing, arg string) (Dock, error) {
	docks := slices.Concat([]Dock{main}, listing.Docked)

	slotIndex := -1
	if number, err := strconv.Atoi(arg); err == nil {
		slotIndex = slices.IndexFunc(docks, func(dock Dock) bool { return dock.Slot == number })
	}

	namedIndex := slices.IndexFunc(docks, func(dock Dock) bool { return dock.Is(arg) })
	undocked := slices.ContainsFunc(listing.Undocked, func(worktree git.Worktree) bool { return names(worktree, arg) })

	switch {
	case slotIndex >= 0 && namedIndex >= 0 && docks[namedIndex].Path != docks[slotIndex].Path, slotIndex >= 0 && namedIndex < 0 && undocked:
		return Dock{}, AmbiguousError{arg}
	case slotIndex >= 0:
		return docks[slotIndex], nil
	case namedIndex >= 0:
		return docks[namedIndex], nil
	}

	return Dock{}, fmt.Errorf("no worktree on dock %s. Run bay ls", arg)
}

// names reports whether arg names a worktree with no dock: its branch, or the name of its branch.
func names(worktree git.Worktree, arg string) bool {
	return worktree.Branch != "" && (arg == worktree.Branch || arg == nameOf(worktree.Branch))
}

// AmbiguousError is an argument that is both a dock number and a branch. It is a usage error.
type AmbiguousError struct{ Arg string }

func (ambiguous AmbiguousError) Error() string {
	return ambiguous.Arg + " is a dock number and also a branch. Run the command from inside its worktree, with no argument"
}

// Released finds the worktree under .worktrees/ that bay undock left, with no state file, by its branch or name. It
// returns it as a Dock with releasedSlot and the hashes the state file kept, so bay undock can finish it.
func (repo Repo) Released(ctx context.Context, arg string) (Dock, bool, error) {
	worktrees, err := repo.Worktrees(ctx)
	if err != nil {
		return Dock{}, false, err
	}

	under := filepath.Join(repo.MainPath, ".worktrees") + "/"
	for _, worktree := range worktrees {
		if worktree.Branch == "" || !strings.HasPrefix(worktree.Path, under) || worktree.Prunable || !isDir(worktree.Path) {
			continue
		}

		state, err := StateFileOf(ctx, worktree)
		if err != nil {
			continue
		}

		if record, err := state.Read(); err != nil || record != nil {
			continue
		}

		dock := Dock{Worktree: worktree, Created: worktree.Branch, Slot: releasedSlot, Brought: state.keptBrought()}
		if dock.Is(arg) {
			return dock, true, nil
		}
	}

	return Dock{}, false, ctx.Err()
}
