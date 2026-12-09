package cli

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/workflow"
)

// The commands that make a worktree again or take it away: reset, undock and prune.

// runReset makes the stack of a worktree again and asks every mode. With --keep-volumes it rewrites the files, the
// override and the state file instead, and an item of the state file keeps its mode.
func runReset(runner *runner, ctx context.Context, opts *options, args []string) error {
	state, err := runner.dockState(ctx, opts, args)
	if err != nil {
		return err
	}
	keep := opts.bools["keep-volumes"]
	flow, prior := workflow.DockReset, map[string]string(nil)
	if keep {
		flow, prior = workflow.DockResetKeepVolumes, state.Cargo.Modes()
	}
	pick := runner.pick(ctx, opts, state.Hangar, &state.Cargo.Dock)
	answers, err := bay.NewAnswers(state.Hangar.Config.Cargo, opts.strings["inherit"], opts.strings["inherits"], pick, prior)
	if err != nil {
		return err
	}
	if len(args) > 0 {
		state.Worktree.Branch = args[0]
	}
	state.Hooks.Answers, state.Confirm, state.DryRun, state.Force = answers, runner.confirm(opts), opts.bools["dry-run"], opts.bools["force"]
	state.Items.SkipHooks = !on(opts, "hooks")
	if err := flow.Run(ctx, state); err != nil {
		return err
	}
	return runner.report(ctx, state)
}

// runUndock takes the stack of a worktree down. A worktree that a bay undock left has no stack: only --remove-worktree
// reaches it, by its branch. --worktree is its old name, and --no-worktree keeps the worktree as --keep-worktree does.
func runUndock(runner *runner, ctx context.Context, opts *options, args []string) error {
	// Each flag reads as what it says, and its --no- form as the other one: --no-remove-worktree keeps the worktree.
	remove, removeGiven := opts.bools["remove-worktree"]
	kept, keptGiven := opts.bools["keep-worktree"]
	old, oldGiven := opts.bools["worktree"]
	removeWorktree := removeGiven && remove || keptGiven && !kept || oldGiven && old
	keep := keptGiven && kept || removeGiven && !remove || oldGiven && !old
	if removeWorktree && keep {
		return config.Error{Message: "--remove-worktree and --keep-worktree say opposite things: pass one"}
	}
	hangar, err := runner.openHangar(ctx, opts)
	if err != nil {
		return err
	}
	flow := workflow.DockRemove
	var cargo bay.Cargo
	released := false
	if removeWorktree && len(args) > 0 {
		dock, found, err := hangar.Repo.ReleasedTarget(ctx, args[0], runner.deps.Cwd)
		if err != nil {
			return err
		}
		if found {
			released, flow, cargo = true, workflow.DockRemoveReleased, hangar.Load(dock)
		}
	}
	if !released {
		if cargo, err = runner.cargo(ctx, opts, args); err != nil {
			return err
		}
	}
	// The state comes once the stack is found: .bay.env gets no context for a command that ran no workflow.
	state := runner.newState(hangar)
	state.Cargo = cargo
	state.Worktree.Remove, state.Worktree.Keep, state.Force, state.DryRun = removeWorktree, keep, opts.bools["force"], opts.bools["dry-run"]
	defer runner.cwdGone(hangar)
	return flow.Run(ctx, state)
}

// cwdGone tells a shell left in a worktree bay removed where main is. The function of bay shell-init cds there itself,
// and says so with BAY_SHELL_INIT.
func (runner *runner) cwdGone(hangar *bay.Hangar) {
	if _, err := os.Stat(runner.deps.Cwd); err == nil || !os.IsNotExist(err) || runner.deps.Env["BAY_SHELL_INIT"] != "" {
		return
	}
	main := runner.log.Tilde(hangar.Repo.MainPath)
	if strings.ContainsAny(hangar.Repo.MainPath, " \t\n#'\"$`\\!*?[]{}()&;|<>") {
		main = "'" + strings.ReplaceAll(hangar.Repo.MainPath, "'", `'\''`) + "'"
	}
	runner.log.Warn("the shell is in the worktree bay removed. Run cd " + main)
}

// errPruneFailed makes bay prune exit 1 once each failure went to stderr.
var errPruneFailed = errors.New("")

func runPrune(runner *runner, ctx context.Context, opts *options, _ []string) error {
	hangar, err := runner.openHangar(ctx, opts)
	if err != nil {
		return err
	}
	state := runner.newState(hangar)
	state.Prune.Yes = opts.bools["yes"]
	defer runner.cwdGone(hangar)
	if err := workflow.DockPrune.Run(ctx, state); err != nil {
		return err
	}
	if len(state.Prune.Failed) > 0 {
		return errPruneFailed
	}
	return nil
}
