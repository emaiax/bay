package cargo

import (
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/cargo"
)

// runHooks runs the commands of an event. With forgive, a failure is a warning and the command goes on.
func runHooks(ctx context.Context, state *run.State, after bool, event string,
	forgive bool) error {
	defer state.Hangar.ForgetCompose()
	found := state.Cargo.Hooks(after, event)
	if skipped(state, found, after) {
		return nil
	}
	warn := func(err error) error {
		if !forgive || ctx.Err() != nil {
			return err
		}
		state.Console.Warn(err.Error() + ". bay goes on")
		return nil
	}
	vars, err := state.Cargo.Vars(ctx)
	if err != nil {
		return warn(err)
	}
	// Each command is a process of the step, its output under it. flush prints a last line with no newline before the
	// next line of bay.
	console, item := state.Console, ""
	out, errs, flush := console.Nest(state.Label)
	shell := cargo.Shell{Env: state.Cargo.Environ(vars), Dir: state.Cargo.Dock.Path, In: console.In(), Out: out, Err: errs,
		Debug: console.Debug}
	shell.Begin = func(command string) func() {
		flush()
		end := console.Command(state.Label, item, command)
		return func() {
			flush()
			end()
		}
	}
	state.Say(hookSummary(found))
	for _, hook := range found {
		item = hook.ID
		err := shell.Run(ctx, hook.Name, hook.Commands)
		flush()
		if err != nil {
			if err := warn(err); err != nil {
				return err
			}
		}
	}
	return nil
}

// hookSummary names the items whose commands run, grouped by the event or the mode they run on, each in the order it
// first runs: "fresh: db_data, db" or "dock: idp; fresh: db_data".
func hookSummary(found []bay.NamedHook) string {
	var keys []string
	items := map[string][]string{}
	for _, hook := range found {
		if !slices.Contains(keys, hook.On) {
			keys = append(keys, hook.On)
		}
		if !slices.Contains(items[hook.On], hook.ID) {
			items[hook.On] = append(items[hook.On], hook.ID)
		}
	}
	parts := make([]string, len(keys))
	for i, key := range keys {
		names := make([]string, len(items[key]))
		for j, itemID := range items[key] {
			names[j] = run.Name(itemID)
		}
		parts[i] = key + ": " + strings.Join(names, ", ")
	}
	return strings.Join(parts, "; ")
}

func planHooks(state *run.State, after bool, event string) error {
	found := state.Cargo.Hooks(after, event)
	if skipped(state, found, after) {
		return nil
	}
	lines := make([]string, len(found))
	for i, hook := range found {
		lines[i] = "would run " + hook.Name
	}
	state.Console.Plan(lines...)
	return nil
}

// skipped logs the step as skipped when it has no command, or when bay reset --skip-hooks left them out.
func skipped(state *run.State, found []bay.NamedHook, after bool) bool {
	switch {
	case state.Items.SkipHooks:
		state.Skip("--skip-hooks")
	case len(found) == 0:
		state.Idle("no " + bay.HookKind(after) + " command")
	default:
		return false
	}
	return true
}
