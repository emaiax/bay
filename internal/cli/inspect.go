package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/workflow"
)

// The commands that read a worktree and change nothing: env, print-urls, inspect, ps and ls.

func (runner *runner) print(lines ...string) error {
	if len(lines) == 0 {
		return nil
	}
	_, err := fmt.Fprintln(runner.deps.Out, strings.Join(lines, "\n"))
	return err
}

// ink paints what bay prints to out, on a terminal and without NO_COLOR, as the log does.
func (runner *runner) ink(color, text string) string {
	return runner.log.paint(runner.deps.Out, color, text, "")
}

func runEnv(runner *runner, ctx context.Context, opts *options, args []string) error {
	cargo, err := runner.cargo(ctx, opts, args)
	if err != nil {
		return err
	}
	vars, err := cargo.Vars(ctx)
	if err != nil {
		return err
	}
	shown := vars.Shown()
	var text string
	if opts.bools["export"] {
		// The line of --export is for eval: never in color.
		text = envExport(shown, bay.Stale(shown, runner.deps.Env)) + "\n"
	} else {
		text = envLines(shown, runner.ink)
	}
	_, err = fmt.Fprint(runner.deps.Out, text)
	return err
}

func runPrintURLs(runner *runner, ctx context.Context, opts *options, args []string) error {
	cargo, err := runner.cargo(ctx, opts, args)
	if err != nil {
		return err
	}
	return runner.urls(ctx, cargo)
}

// urls prints the URLs of dock as bay print-urls does, or a line that it publishes none.
func (runner *runner) urls(ctx context.Context, cargo bay.Cargo) error {
	lines, err := urls(ctx, cargo, runner.ink)
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		runner.log.Info(cargo.Project() + " publishes no TCP port")
		return nil
	}
	return runner.print(lines...)
}

func runPs(runner *runner, ctx context.Context, opts *options, args []string) error {
	cargo, err := runner.cargo(ctx, opts, args)
	if err != nil {
		return err
	}
	state := runner.newState(cargo.Hangar)
	state.Cargo, state.Containers.Share = cargo, opts.bools["share"]
	if err := workflow.ContainerList.Run(ctx, state); err != nil {
		return err
	}
	if len(state.Containers.Rows) == 0 {
		return nil
	}
	return runner.print(containerTable(state.Containers.Rows)...)
}

func runLs(runner *runner, ctx context.Context, opts *options, _ []string) error {
	hangar, err := runner.openHangar(ctx, opts)
	if err != nil {
		return err
	}
	state := runner.newState(hangar)
	state.Listing.Volumes = opts.bools["volumes"]
	columns := lsColumns{modes: opts.bools["modes"], path: opts.bools["path"], containers: opts.bools["containers"],
		all: opts.bools["all"], home: runner.home()}
	if err := workflow.DockList.Run(ctx, state); err != nil {
		return err
	}
	// The row of the current worktree is green on a terminal, as the ✓ of a step.
	mark := func(line string) string { return runner.log.paint(runner.deps.Out, green, line, "") }
	return runner.print(dockTable(state, hangar.Config.Project, columns, bay.CurrentWorktree(ctx, runner.deps.Cwd, runner.deps.Environ()), mark)...)
}

// runInspect prints the state of a docked worktree: what its state file holds and what bay derives from it, or with
// --json the file as it is on disk. Main has no state file: it gets what bay derives, and the docks that share from it.
func runInspect(runner *runner, ctx context.Context, opts *options, args []string) error {
	cargo, err := runner.cargo(ctx, opts, args)
	if err != nil {
		// An argument that is both a dock and a branch stays a usage error, even when an undocked worktree has it.
		if errors.As(err, new(bay.AmbiguousError)) {
			return err
		}
		if branch, ok := runner.undocked(ctx, args); ok {
			return bay.Error{Message: branch + " has no state file. Run bay dock " + branch + " to dock it"}
		}
		return err
	}
	dock := cargo.Dock
	home := runner.home()
	if dock.IsMain() {
		return runner.inspectMain(ctx, cargo, opts.bools["json"], home)
	}
	state, err := bay.StateFileOf(ctx, dock.Worktree)
	if err != nil {
		return err
	}
	if opts.bools["json"] {
		raw, err := state.Raw()
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(runner.deps.Out, raw)
		return err
	}
	offset := "none, the ports follow the dock"
	if dock.Offset != nil {
		offset = strconv.Itoa(*dock.Offset)
	}
	base := dock.Base
	if base == "" {
		base = "-"
	}
	lines := alignRows([][]string{{"branch", dock.Branch}, {"dock", strconv.Itoa(dock.Slot)}, {"offset", offset},
		{"project", cargo.Project()}, {"host", cargo.Host()}, {"path", tilde(dock.Path, home)}, {"base", base},
		{"state", tilde(state.Path, home)}})
	if len(dock.Modes) > 0 {
		rows := [][]string{{"ITEM", "MODE", "FROM"}}
		for _, mode := range dock.Modes {
			from := ""
			if mode.Mode == "share" {
				from = "main"
				if source, ok := dock.Sources[mode.ID]; ok {
					from = cmp.Or(source.From, "main")
					if len(source.Via) > 0 {
						from += " via " + strings.Join(source.Via, ", ")
					}
				}
			}
			rows = append(rows, []string{mode.ID, mode.Mode, from})
		}
		lines = append(append(lines, ""), alignRows(rows)...)
	}
	return runner.print(lines...)
}

// inspectMain prints main as bay inspect prints a dock, with no state file, then each item that docks share from main
// with those docks, in the order of the docks. --json gives the same as one object, since no file holds it.
func (runner *runner) inspectMain(ctx context.Context, cargo bay.Cargo, asJSON bool, home *string) error {
	docks, err := cargo.Hangar.Repo.Docks(ctx)
	if err != nil {
		return err
	}
	var items []string
	shared := map[string][]string{}
	for _, dock := range docks {
		for _, mode := range dock.Modes {
			// An item shared through another dock comes from that dock, even when the chain starts in main: from or via.
			if _, through := dock.Sources[mode.ID]; mode.Mode != "share" || through {
				continue
			}
			if _, ok := shared[mode.ID]; !ok {
				items = append(items, mode.ID)
			}
			shared[mode.ID] = append(shared[mode.ID], dock.Branch)
		}
	}
	dock := cargo.Dock
	if dock.Branch == "" {
		dock.Branch = "(detached " + dock.DetachedAt() + ")"
	}
	if asJSON {
		data, err := json.MarshalIndent(struct {
			Branch  string              `json:"branch"`
			Slot    int                 `json:"dock"`
			Project string              `json:"project"`
			Host    string              `json:"host"`
			Path    string              `json:"path"`
			Shared  map[string][]string `json:"shared"`
		}{dock.Branch, dock.Slot, cargo.Project(), cargo.Host(), dock.Path, shared}, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(runner.deps.Out, string(data))
		return err
	}
	lines := alignRows([][]string{{"branch", dock.Branch}, {"dock", strconv.Itoa(dock.Slot) + " (main)"}, {"offset", "none"},
		{"project", cargo.Project()}, {"host", cargo.Host()}, {"path", tilde(dock.Path, home)}, {"base", "-"}, {"state", "-"}})
	if len(items) > 0 {
		rows := [][]string{{"ITEM", "SHARED WITH"}}
		for _, itemID := range items {
			rows = append(rows, []string{itemID, strings.Join(shared[itemID], ", ")})
		}
		lines = append(append(lines, ""), alignRows(rows)...)
	}
	return runner.print(lines...)
}

// undocked gives the branch of the worktree that the failed lookup of args named, when it has no state file: by its
// branch, or by the directory bay runs in.
func (runner *runner) undocked(ctx context.Context, args []string) (string, bool) {
	if runner.hangar == nil {
		return "", false
	}
	arg := ""
	if len(args) > 0 {
		arg = args[0]
	}
	worktree, found, err := runner.hangar.Repo.Undocked(ctx, arg, runner.deps.Cwd)
	if err != nil {
		runner.log.Debug("cannot list the worktrees for an undocked one: " + err.Error())
	}
	return worktree.Branch, found
}
