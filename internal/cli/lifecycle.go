package cli

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/workflow"
	"github.com/emaiax/bay/internal/workflow/run"
)

// The commands that make a worktree or change what runs: dock, run, start, stop and link.

func runDock(runner *runner, ctx context.Context, opts *options, args []string) error {
	return runner.create(ctx, opts, workflow.DockCreate, args[0])
}

func runRun(runner *runner, ctx context.Context, opts *options, args []string) error {
	return runner.create(ctx, opts, workflow.DockRun, args[0])
}

// create runs bay dock or bay run for branch, then reports the URLs and how to read the variables.
func (runner *runner) create(ctx context.Context, opts *options, flow run.Workflow, branch string) error {
	hangar, err := runner.openHangar(ctx, opts)
	if err != nil {
		return err
	}
	answers, err := bay.NewAnswers(hangar.Config.Cargo, opts.strings["inherit"], opts.strings["inherits"], runner.pick(ctx, opts, hangar, nil), nil)
	if err != nil {
		return err
	}
	state := runner.newState(hangar)
	state.Worktree.Branch, state.Hooks.Answers, state.DryRun = branch, answers, opts.bools["dry-run"]
	state.Containers.NoWait = !waits(opts, hangar.Config)
	if err := flow.Run(ctx, state); err != nil {
		return err
	}
	return runner.report(ctx, state)
}

// report prints, once the steps ran for real, the URLs of the stack.
func (runner *runner) report(ctx context.Context, state *run.State) error {
	if state.DryRun {
		return nil
	}
	runner.log.Hold()
	return runner.urls(ctx, state.Cargo)
}

func runStart(runner *runner, ctx context.Context, opts *options, args []string) error {
	state, err := runner.dockState(ctx, opts, args)
	if err != nil {
		return err
	}
	state.Containers.NoWait = !waits(opts, state.Hangar.Config)
	if err := workflow.DockStart.Run(ctx, state); err != nil {
		return err
	}
	return runner.report(ctx, state)
}

func runStop(runner *runner, ctx context.Context, opts *options, args []string) error {
	state, err := runner.dockState(ctx, opts, args)
	if err != nil {
		return err
	}
	return workflow.ContainerStop.Run(ctx, state)
}

func runLink(runner *runner, ctx context.Context, opts *options, args []string) error {
	state, err := runner.dockState(ctx, opts, args)
	if err != nil {
		return err
	}
	return workflow.DockLink.Run(ctx, state)
}

// waits says whether bay run or bay start waits for the containers: --wait or --no-wait, else containers.wait.
func waits(opts *options, cfg config.Config) bool {
	if value, given := opts.bools["wait"]; given {
		return value
	}
	return cfg.ContainersWait
}

// dockState gives the state of a workflow over the dock of the branch in args, or of the worktree of cwd.
func (runner *runner) dockState(ctx context.Context, opts *options, args []string) (*run.State, error) {
	cargo, err := runner.cargo(ctx, opts, args)
	if err != nil {
		return nil, err
	}
	state := runner.newState(cargo.Hangar)
	state.Cargo = cargo
	return state, nil
}
