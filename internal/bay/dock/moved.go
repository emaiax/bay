package dock

import (
	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// Moved gives the ports this config publishes itself, moved by offset. The services of off, in mode share or skip,
// and those the files scale to 0, do not start here. Those of sources run in a dock, whose ports the worktree reaches.
func Moved(compose parser.Compose, offset int, off []string, sources map[string]Source) Override {
	var scaledOff []string
	for _, name := range compose.Services() {
		if scale := compose.Scale(name); scale != nil && *scale == 0 {
			scaledOff = append(scaledOff, name)
		}
	}
	return NewOverride(compose, Plan{Offset: offset, MainServices: Plan{MainServices: off, Skip: scaledOff}.Off(), Sources: sources})
}

// unmoved gives port with the port of main when it is that port moved by offset already: Compose read it from a var
// of the worktree .env written from BAY_PORT_*, such as ${PORT:-4000}. A port the branch changed stays its own
func unmoved(compose parser.Compose, port parser.Port, offset int) parser.Port {
	for _, basePort := range compose.Base() {
		if basePort.Service == port.Service && basePort.Target == port.Target && basePort.Protocol == port.Protocol && basePort.Published != "" &&
			shift(basePort.Published, offset) == port.Published {
			port.Published = basePort.Published
			break
		}
	}
	return port
}
