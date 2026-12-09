package cli

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/worktree"
)

// workspace gives the workspace of the command: the repo of cwd and its config, once per run. The log takes the level
// of the flags, which win over verbosity.
func (r *runner) workspace(ctx context.Context, opts *options) (*bay.Workspace, error) {
	if r.ws != nil {
		return r.ws, nil
	}
	repo, err := worktree.FindRepo(ctx, r.deps.Cwd)
	if err != nil {
		return nil, bay.Error{Message: err.Error()}
	}
	cfg, err := config.For(repo.Main, r.deps.Home)
	if err != nil {
		return nil, err
	}
	r.log.Level = LogLevel(opts.bools["verbose"], opts.bools["debug"], opts.bools["quiet"], cfg.Verbosity)
	eng := r.deps.Engine
	if eng == nil {
		if eng, err = engine.For(cfg.Engine, r.log, r.deps.Cwd, r.deps.Groups); err != nil {
			return nil, err
		}
	}
	r.ws = &bay.Workspace{Repo: repo, Config: cfg, Engine: eng, Env: r.deps.Env, Log: r.log, Out: r.deps.Out,
		In: r.deps.In, Err: r.deps.Err}
	return r.ws, nil
}

// stack gives the stack of branch, or of the checkout of cwd when branch is "".
func (r *runner) stack(ctx context.Context, opts *options, args []string) (bay.Stack, error) {
	ws, err := r.workspace(ctx, opts)
	if err != nil {
		return bay.Stack{}, err
	}
	branch := ""
	if len(args) > 0 {
		branch = args[0]
	}
	return ws.Stack(ctx, branch, r.deps.Cwd)
}

// newState gives the state of a workflow over the workspace, kept for the .bay.env of --debug.
func (r *runner) newState(ws *bay.Workspace) *bay.State {
	st := &bay.State{Workspace: ws}
	st.Debug, st.Watch = r.log.Debug, r.log
	st.Traced = func(s *bay.State) { r.state = s }
	r.state = st
	return st
}
