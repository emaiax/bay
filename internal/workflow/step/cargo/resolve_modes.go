package cargo

import (
	"context"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"
)

// ResolveModes sets the mode of each cargo: --inherit and --inherits, then the question, then the config. It lists
// the items by mode, one line per mode
var ResolveModes = run.WorkflowStep{
	Label:    "cargo resolve modes",
	ReadOnly: true,
	Run:      runResolveModes,
}

func runResolveModes(ctx context.Context, state *run.State) error {
	main, err := state.Hangar.MainCompose(ctx)
	if err != nil {
		return err
	}
	state.Items.Modes, err = state.Hooks.Answers.Modes(main.VolumeUsers())
	if err != nil {
		return err
	}
	if len(state.Items.Modes) == 0 {
		state.Idle("no cargo")
		return nil
	}
	// One line per mode, in the order the modes first appear: [copy] idp-users, dotenv
	var order []string
	byMode := map[string][]string{}
	for _, mode := range state.Items.Modes {
		if _, seen := byMode[mode.Mode]; !seen {
			order = append(order, mode.Mode)
		}
		byMode[mode.Mode] = append(byMode[mode.Mode], mode.ID)
	}
	lines := make([]string, len(order))
	for index, mode := range order {
		lines[index] = "[" + mode + "] " + strings.Join(byMode[mode], ", ")
	}
	state.Console.List(state.Label, run.Counted(len(state.Items.Modes), "item"), "", lines)
	return nil
}
