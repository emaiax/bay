package cli

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine"
)

// openHangar gives the hangar of the command: the repo of cwd and its config, once per run. The log takes the level
// of the flags, which win over verbosity.
func (runner *runner) openHangar(ctx context.Context, opts *options) (*bay.Hangar, error) {
	if runner.hangar != nil {
		return runner.hangar, nil
	}
	repo, err := bay.FindRepo(ctx, runner.deps.Cwd, runner.deps.Environ())
	if err != nil {
		return nil, bay.Error{Message: err.Error()}
	}
	cfg, err := config.For(repo.MainPath, runner.deps.Home)
	if err != nil {
		return nil, err
	}
	runner.log.Level = logLevel(opts.bools["verbose"], opts.bools["debug"], opts.bools["quiet"], cfg.Verbosity)
	eng, err := runner.engine(cfg.Engine)
	if err != nil {
		return nil, err
	}
	runner.hangar = &bay.Hangar{Repo: repo, Config: cfg, Engine: eng, Env: runner.deps.Env}
	return runner.hangar, nil
}

// engine gives the engine of Deps, which tests set, or else the one of name, which runs docker with the environment of
// Deps
func (runner *runner) engine(name string) (engine.Engine, error) {
	if runner.deps.Engine != nil {
		return runner.deps.Engine, nil
	}
	return engine.For(name, runner.log, runner.deps.Cwd, runner.deps.Groups, runner.deps.Environ())
}

// cargo gives the cargo of the dock of branch, or of the dock of cwd when branch is "".
func (runner *runner) cargo(ctx context.Context, opts *options, args []string) (bay.Cargo, error) {
	hangar, err := runner.openHangar(ctx, opts)
	if err != nil {
		return bay.Cargo{}, err
	}
	branch := ""
	if len(args) > 0 {
		branch = args[0]
	}
	dock, err := hangar.Dock(ctx, branch, runner.deps.Cwd)

	return hangar.Load(dock), err
}

// newState gives the state of a workflow over the hangar, kept for the .bay.env of --debug.
func (runner *runner) newState(hangar *bay.Hangar) *run.State {
	state := run.NewState(hangar, runner.log)
	state.Debug, state.Watch = runner.log.Debug, runner.log
	state.Hooks.Traced = func(traced *run.State) { runner.state = traced }
	runner.state = state
	return state
}
