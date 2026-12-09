package step

import (
	"context"
	"fmt"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/cargo"
)

// The commands of before and after that the cargo run steps run: on dock, those of dock and of the mode of each item;
// on undock, those of undock.

// hook is one list of before or after commands, by its name: "db.before:fresh", "idp.after:undock".
type hook struct {
	name     string
	commands []string
}

// hooks gives the commands of an event, item by item in the order of the config. On dock, before.dock comes before
// before.<mode> and after.dock after after.<mode>, so dock wraps the commands of the mode.
func hooks(st *bay.State, after bool, event string) []hook {
	var found []hook
	for _, list := range []string{"files", "volumes", "services"} {
		for _, item := range st.Stack.Cargo(list) {
			// An item the state file lacks never docked, so it has nothing to undock.
			if item.Mode == "" {
				continue
			}
			lists := item.Before
			if after {
				lists = item.After
			}
			keys := []string{event}
			if event == "dock" {
				keys = []string{"dock", item.Mode}
				if after {
					keys = []string{item.Mode, "dock"}
				}
			}
			for _, key := range keys {
				for _, h := range lists {
					if h.On == key && len(h.Commands) > 0 {
						found = append(found, hook{item.ID + "." + kind(after) + ":" + key, h.Commands})
					}
				}
			}
		}
	}
	return found
}

// runHooks runs the commands of an event. With forgive, a failure is a warning and the command goes on.
func runHooks(ctx context.Context, st *bay.State, step interface{ Label() string }, after bool, event string,
	forgive bool) error {
	found := hooks(st, after, event)
	if skipped(st, step, found, after) {
		return nil
	}
	warn := func(err error) error {
		if !forgive || ctx.Err() != nil {
			return err
		}
		st.Workspace.Log.Warn(err.Error() + ". bay goes on")
		return nil
	}
	vars, err := st.Stack.Vars(ctx)
	if err != nil {
		return warn(err)
	}
	ws := st.Workspace
	shell := cargo.Shell{Env: st.Stack.Environ(vars), Dir: st.Stack.Path(), In: ws.In, Out: ws.Out, Err: ws.Err,
		Debug: ws.Log.Debug}
	// The output of the commands goes under the step, one stream, so their lines keep their order. flush prints a last
	// line with no newline before the next line of bay.
	flush := func() {}
	if w, done := ws.Log.Nest(step.Label()); w != nil {
		flush = done
		shell.Out, shell.Err = w, w
		shell.Begin = func(command string) {
			done()
			fmt.Fprintln(w, "$ "+command) //nolint:errcheck // a log line
		}
	}
	for _, h := range found {
		st.Say(step, h.name)
		err := shell.Run(ctx, h.name, h.commands)
		flush()
		if err != nil {
			if err := warn(err); err != nil {
				return err
			}
		}
	}
	return nil
}

func planHooks(st *bay.State, step interface{ Label() string }, after bool, event string) error {
	found := hooks(st, after, event)
	if skipped(st, step, found, after) {
		return nil
	}
	lines := make([]string, len(found))
	for i, h := range found {
		lines[i] = "would run " + h.name
	}
	st.Workspace.Log.Plan(lines...)
	return nil
}

// skipped logs the step as skipped when it has no command, or when bay reset --skip-hooks left them out.
func skipped(st *bay.State, step interface{ Label() string }, found []hook, after bool) bool {
	switch {
	case st.SkipHooks:
		st.Skip(step, "--skip-hooks")
	case len(found) == 0:
		st.Skip(step, "no "+kind(after)+" command")
	default:
		return false
	}
	return true
}

func kind(after bool) string {
	if after {
		return "after"
	}
	return "before"
}
