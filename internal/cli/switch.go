package cli

import (
	"cmp"
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/git"
	"github.com/charmbracelet/huh"
)

// runSwitch prints the path of a worktree for the function of shell-init to cd into: a command cannot change the
// directory of its shell. It reads git and the state files only, so the menu opens at once.
func runSwitch(runner *runner, ctx context.Context, opts *options, args []string) error {
	repo, err := bay.FindRepo(ctx, runner.deps.Cwd, runner.deps.Environ())
	if err != nil {
		return bay.Error{Message: err.Error()}
	}
	var path string
	switch {
	case len(args) > 0:
		if path, err = repo.FindWorktree(ctx, args[0], runner.deps.Cwd); err != nil {
			return err
		}
	case !inputTerminal(runner.deps.In):
		return usageError{"bay switch needs a branch or a dock when stdin is not a terminal"}
	default:
		if path, err = runner.pickWorktree(ctx, repo, opts.bools["all"]); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(runner.deps.Out, path); err != nil {
		return err
	}
	if isTerminal(runner.deps.Out) {
		runner.log.Info("bay switch prints the path. Run " + loadLine(runner.deps.Env["SHELL"]) + " in your shell rc to cd there")
	}
	return nil
}

// pickWorktree asks for a worktree in a menu drawn on stderr, with the cursor on the worktree of cwd.
func (runner *runner) pickWorktree(ctx context.Context, repo bay.Repo, all bool) (string, error) {
	home := runner.home()
	labels, paths, err := switchChoices(ctx, repo, all, home)
	if err != nil {
		return "", bay.Error{Message: err.Error()}
	}
	choices := make([]huh.Option[string], len(paths))
	for i := range paths {
		choices[i] = huh.NewOption(labels[i], paths[i])
	}
	path := bay.CurrentWorktree(ctx, runner.deps.Cwd, runner.deps.Environ())
	field := huh.NewSelect[string]().Title("Switch to").Options(choices...).Value(&path)
	return path, ask(runner.deps.In, runner.deps.Err, "switch", field)
}

// switchChoices gives a line and a path per worktree of the menu: main and the docked worktrees by dock, then with all
// the undocked ones by branch. A line has the dock, the branch and the path with ~, as bay ls --path prints them.
func switchChoices(ctx context.Context, repo bay.Repo, all bool, home *string) ([]string, []string, error) {
	docks, undocked, err := repo.AllDocks(ctx, all)
	if err != nil {
		return nil, nil, err
	}
	list := listRows(docks, undocked)
	rows := make([][]string, len(list))
	paths := make([]string, len(list))
	for i, row := range list {
		dock, branch := "-", branchCell(row.Worktree)
		switch {
		case row.dock == nil:
		case row.dock.IsMain():
			dock, branch = "main", branch+" (main)"
		default:
			dock = strconv.Itoa(row.dock.Slot)
		}
		rows[i], paths[i] = []string{dock, branch, tilde(row.Path, home)}, row.Path
	}
	return alignRows(rows), paths, nil
}

// listRow is a line of bay ls or bay switch: a dock, or with --all a worktree with no state file, whose dock is nil
type listRow struct {
	git.Worktree
	dock *bay.Dock
}

// listRows gives a row per dock and per undocked worktree: the docks first by dock, then the others by branch, the
// detached ones last by folder
func listRows(docks []bay.Dock, undocked []git.Worktree) []listRow {
	rows := make([]listRow, 0, len(docks)+len(undocked))
	for i := range docks {
		rows = append(rows, listRow{Worktree: docks[i].Worktree, dock: &docks[i]})
	}
	for _, worktree := range undocked {
		rows = append(rows, listRow{Worktree: worktree})
	}
	slices.SortStableFunc(rows, func(first, second listRow) int {
		return cmp.Or(cmp.Compare(rank(first), rank(second)), cmp.Compare(detached(first), detached(second)), cmp.Compare(first.Branch, second.Branch),
			cmp.Compare(filepath.Base(first.Path), filepath.Base(second.Path)), cmp.Compare(first.Path, second.Path))
	})
	return rows
}
