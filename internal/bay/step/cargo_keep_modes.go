package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// CargoKeepModes sets the modes of the worktree for the current config, into state.Modes and state.Stack, for bay
// reset --keep-volumes: an item of the state file keeps its mode, and a new one gets --inherit(s), the question or the
// config. It refuses a move that needs data or commands, since the volumes stay.
type CargoKeepModes struct{ pipeline.ReadOnly }

func (CargoKeepModes) Label() string { return "cargo keep modes" }

func (s CargoKeepModes) Run(ctx context.Context, st *bay.State) error {
	if st.Stack.Checkout.Main() {
		return bay.Error{Message: "main has no state file: bay reset works on a worktree"}
	}
	main, err := st.Workspace.MainCompose(ctx)
	if err != nil {
		return err
	}
	before := st.Stack.Checkout.Modes
	modes, err := st.Answers.Modes(main.VolumeUsers())
	if err != nil {
		return err
	}
	name := st.Stack.Checkout.Name()
	for _, item := range st.Workspace.Config.Cargo {
		was, had := before.Get(item.ID)
		now, _ := modes.Get(item.ID)
		if had && was == now {
			continue
		}
		if reason := item.KeepBlocker(was, had, now); reason != "" {
			if !had {
				was = "nothing"
			}
			return bay.Errorf("%s goes from %s to %s, which %s. Run bay reset %s without --keep-volumes", item.ID, was,
				now, reason, name)
		}
	}
	st.Modes = modes
	st.Stack.Checkout.Modes = modes
	var lines []string
	for _, m := range modes {
		was, had := before.Get(m.ID)
		switch {
		case !had:
			lines = append(lines, m.ID+" "+m.Mode+", new")
		case was != m.Mode:
			lines = append(lines, m.ID+" "+was+" to "+m.Mode)
		}
	}
	for _, m := range before {
		if _, ok := modes.Get(m.ID); !ok {
			lines = append(lines, m.ID+" removed: not in the config")
		}
	}
	if len(lines) == 0 {
		st.Skip(s, "every mode as in the state file")
		return nil
	}
	st.Say(s, lines...)
	return nil
}
