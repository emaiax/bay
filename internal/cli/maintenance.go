package cli

import (
	"context"
	"errors"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/workflow"
	"github.com/emaiax/bay/internal/worktree"
)

// The commands that make a worktree again or take it away: reset, undock and prune.

// runReset makes the stack of a worktree again and asks every mode. With --keep-volumes it rewrites the files, the
// override and the state file instead, and an item of the state file keeps its mode.
func runReset(r *runner, ctx context.Context, opts *options, args []string) error {
	st, err := r.stackState(ctx, opts, args)
	if err != nil {
		return err
	}
	keep := opts.bools["keep-volumes"]
	flow, prior := workflow.BaysReset(), map[string]string(nil)
	if keep {
		flow, prior = workflow.BaysResetKeepVolumes(), st.Stack.Modes()
	}
	pick := r.pick(ctx, opts, st.Workspace, &st.Stack.Checkout)
	answers, err := NewAnswers(st.Workspace.Config.Cargo, opts.strings["inherit"], opts.strings["inherits"], pick, prior)
	if err != nil {
		return err
	}
	if len(args) > 0 {
		st.Branch = args[0]
	}
	st.Answers, st.Confirm, st.DryRun, st.Force = answers, r.confirm(opts), opts.bools["dry-run"], opts.bools["force"]
	st.SkipHooks = !on(opts, "hooks")
	if err := flow.Run(ctx, st); err != nil {
		return err
	}
	return r.report(ctx, st)
}

// runUndock takes the stack of a checkout down. A worktree that a bay undock without --worktree left has no stack: only
// --worktree reaches it, by its branch.
func runUndock(r *runner, ctx context.Context, opts *options, args []string) error {
	ws, err := r.workspace(ctx, opts)
	if err != nil {
		return err
	}
	removeWorktree := opts.bools["worktree"]
	flow := workflow.BaysUndock()
	var stack bay.Stack
	released := false
	if removeWorktree && len(args) > 0 {
		checkout, found, err := ws.Checkouts().Released(ctx, args[0])
		if err != nil {
			return err
		}
		// A released worktree whose branch is a dock number in use is ambiguous: Find says so, since it is undocked.
		if found && worktree.IsDock(args[0]) {
			if _, err := ws.Checkouts().Find(ctx, args[0], r.deps.Cwd); errors.As(err, new(worktree.AmbiguousError)) {
				return err
			}
		}
		if found {
			released, flow, stack = true, workflow.BaysUndockReleased(), ws.StackFor(checkout, "")
		}
	}
	if !released {
		if stack, err = r.stack(ctx, opts, args); err != nil {
			return err
		}
	}
	// The state comes once the stack is found: .bay.env gets no context for a command that ran no workflow.
	st := r.newState(ws)
	st.Stack = stack
	st.Worktree, st.Force, st.DryRun = removeWorktree, opts.bools["force"], opts.bools["dry-run"]
	return flow.Run(ctx, st)
}

// errPruneFailed makes bay prune exit 1 once each failure went to stderr.
var errPruneFailed = errors.New("")

func runPrune(r *runner, ctx context.Context, opts *options, _ []string) error {
	ws, err := r.workspace(ctx, opts)
	if err != nil {
		return err
	}
	st := r.newState(ws)
	st.Yes = opts.bools["yes"]
	if err := workflow.BaysPrune().Run(ctx, st); err != nil {
		return err
	}
	if len(st.Failed) > 0 {
		return errPruneFailed
	}
	return nil
}
