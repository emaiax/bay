package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/workflow"
	"github.com/emaiax/bay/internal/worktree"
)

// The commands that read a checkout and change nothing: env, print-urls, ps and ls.

func (r *runner) print(lines ...string) error {
	if len(lines) == 0 {
		return nil
	}
	_, err := fmt.Fprintln(r.deps.Out, strings.Join(lines, "\n"))
	return err
}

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
	text := EnvLines(shown)
	if opts.bools["export"] {
		text = EnvExport(shown, worktree.Stale(shown, r.deps.Env)) + "\n"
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
	lines, err := URLs(ctx, stack)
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
	st.Volumes, st.ModesFlag, st.PathFlag, st.ContainersFlag, st.DockedFlag = opts.bools["volumes"], opts.bools["modes"],
		opts.bools["path"], opts.bools["containers"], opts.bools["docked"]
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
