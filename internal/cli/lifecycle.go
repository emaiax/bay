package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/workflow"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/pipeline"
)

// The commands that make a worktree or change what runs: dock, run, start, stop and link.

func runDock(r *runner, ctx context.Context, opts *options, args []string) error {
	return r.create(ctx, opts, workflow.BaysDock(), args[0])
}

func runRun(r *runner, ctx context.Context, opts *options, args []string) error {
	return r.create(ctx, opts, workflow.BaysRun(), args[0])
}

// create runs bay dock or bay run for branch, then reports the URLs and how to read the variables.
func (r *runner) create(ctx context.Context, opts *options, flow pipeline.Pipeline[bay.State], branch string) error {
	ws, err := r.workspace(ctx, opts)
	if err != nil {
		return err
	}
	answers, err := NewAnswers(ws.Config.Cargo, opts.strings["inherit"], opts.strings["inherits"], r.pick(ctx, opts, ws, nil), nil)
	if err != nil {
		return err
	}
	st := r.newState(ws)
	st.Branch, st.Answers, st.DryRun = branch, answers, opts.bools["dry-run"]
	st.NoWait = !waits(opts, ws.Config)
	if err := flow.Run(ctx, st); err != nil {
		return err
	}
	return r.report(ctx, st)
}

// report prints, once the steps ran for real, the URLs of the stack and how to read its variables.
func (r *runner) report(ctx context.Context, st *bay.State) error {
	if st.DryRun {
		return nil
	}
	r.log.Close()
	if err := r.urls(ctx, st.Stack); err != nil {
		return err
	}
	_, err := fmt.Fprintln(r.deps.Out, "\n"+strings.TrimSpace("Variables: bay env "+st.Stack.Checkout.Branch))
	return err
}

func runStart(r *runner, ctx context.Context, opts *options, args []string) error {
	st, err := r.stackState(ctx, opts, args)
	if err != nil {
		return err
	}
	st.NoWait = !waits(opts, st.Workspace.Config)
	if err := workflow.BaysStart().Run(ctx, st); err != nil {
		return err
	}
	return r.report(ctx, st)
}

func runStop(r *runner, ctx context.Context, opts *options, args []string) error {
	st, err := r.stackState(ctx, opts, args)
	if err != nil {
		return err
	}
	return workflow.ContainersStop().Run(ctx, st)
}

func runLink(r *runner, ctx context.Context, opts *options, args []string) error {
	st, err := r.stackState(ctx, opts, args)
	if err != nil {
		return err
	}
	return workflow.BaysLink().Run(ctx, st)
}

// waits says whether bay run or bay start waits for the containers: --wait or --no-wait, else containers.wait.
func waits(opts *options, cfg config.Config) bool {
	if v, given := opts.bools["wait"]; given {
		return v
	}
	return cfg.ContainersWait
}

// stackState gives the state of a workflow over the stack of the branch in args, or of the checkout of cwd.
func (r *runner) stackState(ctx context.Context, opts *options, args []string) (*bay.State, error) {
	stack, err := r.stack(ctx, opts, args)
	if err != nil {
		return nil, err
	}
	st := r.newState(stack.Workspace)
	st.Stack = stack
	return st, nil
}
