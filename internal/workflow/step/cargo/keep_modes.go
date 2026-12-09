package cargo

import (
	"context"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// KeepModes sets the modes of the worktree for the current config, into state.Items.Modes and state.Cargo.Dock, for bay
// reset --keep-volumes: an item of the state file keeps its mode, and a new one gets --inherit(s), the question or the
// config. It refuses a move that needs data or commands, since the volumes stay. It sets Items.KeepVolumes, so
// the steps after it, such as worktree.CheckConsumers, know the containers stay
var KeepModes = run.WorkflowStep{
	Label:    "cargo keep modes",
	ReadOnly: true,
	Run:      runKeepModes,
}

func runKeepModes(ctx context.Context, state *run.State) error {
	state.Items.KeepVolumes = true
	if state.Cargo.Dock.IsMain() {
		return bay.ErrResetMain
	}
	main, err := state.Hangar.MainCompose(ctx)
	if err != nil {
		return err
	}
	before := state.Cargo.Dock.Modes
	modes, err := state.Hooks.Answers.Modes(main.VolumeUsers())
	if err != nil {
		return err
	}
	if err := state.Hangar.CheckKeepModes(before, modes, state.Cargo.Dock.Name()); err != nil {
		return err
	}
	state.Items.Modes = modes
	state.Cargo.Dock.Modes = modes
	var lines []string
	for _, mode := range modes {
		was, had := before.Get(mode.ID)
		switch {
		case !had:
			lines = append(lines, mode.ID+" "+mode.Mode+", new")
		case was != mode.Mode:
			lines = append(lines, mode.ID+" "+was+" to "+mode.Mode)
		}
	}
	for _, mode := range before {
		if _, ok := modes.Get(mode.ID); !ok {
			lines = append(lines, mode.ID+" removed: not in the config")
		}
	}
	if len(lines) == 0 {
		state.Skip("every mode as in the state file")
		return nil
	}
	state.Say(lines...)
	return nil
}
