package cli

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/workflow"
	"github.com/emaiax/bay/internal/worktree"
)

// The commands that read a checkout and change nothing: env, print-urls, inspect, ps and ls.

func (r *runner) print(lines ...string) error {
	if len(lines) == 0 {
		return nil
	}
	_, err := fmt.Fprintln(r.deps.Out, strings.Join(lines, "\n"))
	return err
}

// ink paints what bay prints to out, on a terminal and without NO_COLOR, as the log does.
func (r *runner) ink(color, text string) string { return r.log.paint(r.deps.Out, color, text, "") }

func runEnv(r *runner, ctx context.Context, opts *options, args []string) error {
	stack, err := r.stack(ctx, opts, args)
	if err != nil {
		return err
	}
	vars, err := stack.Vars(ctx)
	if err != nil {
		return err
	}
	shown := vars.Shown()
	var text string
	if opts.bools["export"] {
		// The line of --export is for eval: never in color.
		text = EnvExport(shown, worktree.Stale(shown, r.deps.Env)) + "\n"
	} else {
		text = EnvLines(shown, r.ink)
	}
	_, err = fmt.Fprint(r.deps.Out, text)
	return err
}

func runPrintURLs(r *runner, ctx context.Context, opts *options, args []string) error {
	stack, err := r.stack(ctx, opts, args)
	if err != nil {
		return err
	}
	return r.urls(ctx, stack)
}

// urls prints the URLs of stack as bay print-urls does, or a line that it publishes none.
func (r *runner) urls(ctx context.Context, stack bay.Stack) error {
	lines, err := URLs(ctx, stack, r.ink)
	if err != nil {
		return err
	}
	if len(lines) == 0 {
		r.log.Info(stack.Project() + " publishes no TCP port")
		return nil
	}
	return r.print(lines...)
}

func runPs(r *runner, ctx context.Context, opts *options, args []string) error {
	stack, err := r.stack(ctx, opts, args)
	if err != nil {
		return err
	}
	st := r.newState(stack.Workspace)
	st.Stack, st.Share = stack, opts.bools["share"]
	if err := workflow.ContainersList().Run(ctx, st); err != nil {
		return err
	}
	if len(st.Containers) == 0 {
		return nil
	}
	return r.print(ContainerTable(st.Containers)...)
}

func runLs(r *runner, ctx context.Context, opts *options, _ []string) error {
	ws, err := r.workspace(ctx, opts)
	if err != nil {
		return err
	}
	st := r.newState(ws)
	st.Volumes, st.ModesFlag, st.PathFlag, st.ContainersFlag, st.AllFlag = opts.bools["volumes"], opts.bools["modes"],
		opts.bools["path"], opts.bools["containers"], opts.bools["all"]
	if err := workflow.BaysList().Run(ctx, st); err != nil {
		return err
	}
	var home *string
	if h, ok := r.deps.Env["HOME"]; ok {
		home = &h
	}
	// The row of the current checkout is green on a terminal, as the ✓ of a step.
	mark := func(line string) string { return r.log.paint(r.deps.Out, green, line, "") }
	return r.print(CheckoutTable(st, ws.Config.Project, home, worktree.Current(ctx, r.deps.Cwd), mark)...)
}

// runInspect prints the state of a docked worktree: what its state file holds and what bay derives from it, or with
// --json the file as it is on disk. Main has no state file: it gets what bay derives, and the docks that share from it.
func runInspect(r *runner, ctx context.Context, opts *options, args []string) error {
	stack, err := r.stack(ctx, opts, args)
	if err != nil {
		if branch, ok := r.undocked(ctx, args); ok {
			return bay.Error{Message: branch + " has no state file. Run bay dock " + branch + " to dock it"}
		}
		return err
	}
	c := stack.Checkout
	var home *string
	if h, ok := r.deps.Env["HOME"]; ok {
		home = &h
	}
	if c.Main() {
		return r.inspectMain(ctx, stack, opts.bools["json"], home)
	}
	state, err := worktree.StateOf(ctx, c.Path)
	if err != nil {
		return err
	}
	if opts.bools["json"] {
		data, err := os.ReadFile(state.Path)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(r.deps.Out, strings.TrimRight(string(data), "\n"))
		return err
	}
	offset := "none, the ports follow the dock"
	if c.Offset != nil {
		offset = strconv.Itoa(*c.Offset)
	}
	base := c.Base
	if base == "" {
		base = "-"
	}
	lines := Table([][]string{{"branch", c.Branch}, {"dock", strconv.Itoa(c.Dock)}, {"offset", offset},
		{"project", stack.Project()}, {"host", stack.Host()}, {"path", tilde(c.Path, home)}, {"base", base},
		{"state", tilde(state.Path, home)}})
	if len(c.Modes) > 0 {
		rows := [][]string{{"ITEM", "MODE", "FROM"}}
		for _, m := range c.Modes {
			from := ""
			if m.Mode == "share" {
				from = "main"
				if s, ok := c.Sources[m.ID]; ok {
					from = cmp.Or(s.From, "main")
					if len(s.Via) > 0 {
						from += " via " + strings.Join(s.Via, ", ")
					}
				}
			}
			rows = append(rows, []string{m.ID, m.Mode, from})
		}
		lines = append(append(lines, ""), Table(rows)...)
	}
	return r.print(lines...)
}

// inspectMain prints main as bay inspect prints a dock, with no state file, then each item that docks share from main
// with those docks, in the order of the docks. --json gives the same as one object, since no file holds it.
func (r *runner) inspectMain(ctx context.Context, stack bay.Stack, asJSON bool, home *string) error {
	docks, err := stack.Workspace.Checkouts().All(ctx)
	if err != nil {
		return err
	}
	var items []string
	shared := map[string][]string{}
	for _, d := range docks {
		for _, m := range d.Modes {
			// An item shared through another dock comes from that dock, even when the chain starts in main: from or via.
			if _, through := d.Sources[m.ID]; m.Mode != "share" || through {
				continue
			}
			if _, ok := shared[m.ID]; !ok {
				items = append(items, m.ID)
			}
			shared[m.ID] = append(shared[m.ID], d.Branch)
		}
	}
	c := stack.Checkout
	if c.Branch == "" {
		c.Branch = "(detached " + c.DetachedAt + ")"
	}
	if asJSON {
		data, err := json.MarshalIndent(struct {
			Branch  string              `json:"branch"`
			Dock    int                 `json:"dock"`
			Project string              `json:"project"`
			Host    string              `json:"host"`
			Path    string              `json:"path"`
			Shared  map[string][]string `json:"shared"`
		}{c.Branch, c.Dock, stack.Project(), stack.Host(), c.Path, shared}, "", "  ")
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(r.deps.Out, string(data))
		return err
	}
	lines := Table([][]string{{"branch", c.Branch}, {"dock", strconv.Itoa(c.Dock) + " (main)"}, {"offset", "none"},
		{"project", stack.Project()}, {"host", stack.Host()}, {"path", tilde(c.Path, home)}, {"base", "-"}, {"state", "-"}})
	if len(items) > 0 {
		rows := [][]string{{"ITEM", "SHARED WITH"}}
		for _, id := range items {
			rows = append(rows, []string{id, strings.Join(shared[id], ", ")})
		}
		lines = append(append(lines, ""), Table(rows)...)
	}
	return r.print(lines...)
}

// undocked gives the branch of the worktree that the failed lookup of args named, when it has no state file: by its
// branch, or by the directory bay runs in.
func (r *runner) undocked(ctx context.Context, args []string) (string, bool) {
	if r.ws == nil {
		return "", false
	}
	root := worktree.Current(ctx, r.deps.Cwd)
	for _, c := range r.ws.Checkouts().Undocked {
		if c.Branch != "" && (len(args) > 0 && c.Branch == args[0] || len(args) == 0 && c.Path == root) {
			return c.Branch, true
		}
	}
	return "", false
}
