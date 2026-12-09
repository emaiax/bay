package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/emaiax/bay/internal/engine"
)

func runEvents(runner *runner, ctx context.Context, opts *options, args []string) error {
	window := map[string]string{}
	for _, name := range []string{"since", "until"} {
		if values, ok := opts.strings[name]; ok && len(values) > 0 {
			if values[len(values)-1] == "" {
				return usageError{"--" + name + " needs a time: a date or a duration such as 10m"}
			}
			window[name] = values[len(values)-1]
		}
	}
	cargo, err := runner.cargo(ctx, opts, args)
	if err != nil {
		return err
	}
	owns := cargo.Owner()
	return cargo.Hangar.Engine.Events(ctx, window["since"], window["until"], func(event engine.Event) error {
		// A healthcheck runs as an exec: three events each time, which bury the ones that say what changed.
		if !owns(event) || strings.HasPrefix(event.Action, "exec_") {
			return nil
		}
		_, err := fmt.Fprintln(runner.deps.Out, eventLine(event))
		return err
	})
}

// eventLine is an event as bay events prints it: local time, type, action, name, and why a container stopped.
func eventLine(event engine.Event) string {
	line := event.Time.Local().Format("2006-01-02 15:04:05") + "  " + ljust(event.Type, 9) + "  " + ljust(event.Action, 13) + "  " + event.Name
	switch {
	case event.Attributes["exitCode"] != "":
		line += "  exit " + event.Attributes["exitCode"]
	case event.Attributes["signal"] != "":
		line += "  signal " + event.Attributes["signal"]
	}
	return line
}
