package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/emaiax/bay/internal/engine"
)

func runEvents(r *runner, ctx context.Context, opts *options, args []string) error {
	window := map[string]string{}
	for _, name := range []string{"since", "until"} {
		if v, ok := opts.strings[name]; ok && len(v) > 0 {
			if v[len(v)-1] == "" {
				return usageError{"--" + name + " needs a time: a date or a duration such as 10m"}
			}
			window[name] = v[len(v)-1]
		}
	}
	stack, err := r.stack(ctx, opts, args)
	if err != nil {
		return err
	}
	owns := stack.Owner()
	return stack.Workspace.Engine.Events(ctx, window["since"], window["until"], func(e engine.Event) error {
		// A healthcheck runs as an exec: three events each time, which bury the ones that say what changed.
		if !owns(e) || strings.HasPrefix(e.Action, "exec_") {
			return nil
		}
		_, err := fmt.Fprintln(r.deps.Out, eventLine(e))
		return err
	})
}

// eventLine is an event as bay events prints it: local time, type, action, name, and why a container stopped.
func eventLine(e engine.Event) string {
	line := e.Time.Local().Format("2006-01-02 15:04:05") + "  " + ljust(e.Type, 9) + "  " + ljust(e.Action, 13) + "  " + e.Name
	switch {
	case e.Attributes["exitCode"] != "":
		line += "  exit " + e.Attributes["exitCode"]
	case e.Attributes["signal"] != "":
		line += "  signal " + e.Attributes["signal"]
	}
	return line
}
