// Package dock holds the rules of the Compose stack of a dock: its override, the shift of its ports, its slot and
// offset, and the check of a free port on the host
package dock

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// Plan is what the override of a worktree changes. MainServices holds the services in mode share, which main runs; Skip those
// in mode skip, which nobody runs.
type Plan struct {
	Project      string
	Offset       int
	MainServices []string
	Skip         []string
	// Share gives each volume in mode share the Docker name of the volume of main.
	Share   []Volume
	Network string
	// Sources gives the dock each service in mode share runs in when it is not main, by service.
	Sources map[string]Source
}

// Source is the dock a service in mode share runs in: its host, and the ports it publishes for the service, as
// Override.Own of that dock gives them.
type Source struct {
	Host  string
	Ports []parser.Port
}

// Volume is a volume key and its Docker name.
type Volume struct{ Key, Name string }

// networkKey is the key of the bay network in the override.
const networkKey = "bay"

// Override is the Compose override bay writes for a worktree, and what it publishes.
type Override struct {
	compose parser.Compose
	plan    Plan
	off     []string
	own     []parser.Port
	// reached are the ports the worktree reaches on the host, in the order of the files: its own, and those of the
	// services a source dock runs.
	reached []reach
	// joining are the services that join the bay network: every one that starts, when main shares some.
	joining []string
}

// Off are the services that do not start in the worktree: those main runs, then those nobody runs, each once
func (plan Plan) Off() []string {
	off := slices.Clone(plan.MainServices)
	for _, skipped := range plan.Skip {
		if !slices.Contains(off, skipped) {
			off = append(off, skipped)
		}
	}
	return off
}

// NewOverride gives the override of plan over the config of a worktree.
func NewOverride(compose parser.Compose, plan Plan) Override {
	off := plan.Off()
	var own []parser.Port
	var reached []reach
	// seen counts the ports of each service, container port and protocol, so the second one meets the second of the
	// source.
	seen := map[string]int{}
	for _, port := range compose.Ports() {
		source, sourced := plan.Sources[port.Service]
		switch {
		case port.Published == "":
		case !slices.Contains(off, port.Service):
			port = unmoved(compose, port, plan.Offset)
			own = append(own, port)
			reached = append(reached, reach{port, shift(port.Published, plan.Offset), ""})
		case sourced:
			// The port the source dock publishes for the same container port, whatever its files and its offset made it.
			var same []parser.Port
			for _, other := range source.Ports {
				if other.Target == port.Target && other.Protocol == port.Protocol {
					same = append(same, other)
				}
			}
			if count := seen[label(port)]; count < len(same) {
				reached = append(reached, reach{port, same[count].Published, source.Host})
			}
			seen[label(port)]++
		}
	}
	var joining []string
	if len(plan.MainServices) > 0 {
		for _, name := range compose.Services() {
			if _, ok := compose.Networks(name); ok && !slices.Contains(off, name) {
				joining = append(joining, name)
			}
		}
	}
	return Override{compose: compose, plan: plan, off: off, own: own, reached: reached, joining: joining}
}

// reach is a port of the files the worktree reaches on the host: published is where, on the host of a source dock, or
// "" for the worktree.
type reach struct {
	parser.Port
	published, host string
}

// Env gives the BAY_PORT_<SERVICE>_<TARGET> of each port the worktree publishes, or reaches in a source dock. Two
// ports that set one variable to two values are an error.
func (override Override) Env() ([]cargo.Var, error) {
	if err := override.CheckPorts(); err != nil {
		return nil, err
	}
	var vars []cargo.Var
	values := map[string][]string{}
	labels := map[string][]string{}
	for _, reach := range override.reached {
		key := "BAY_PORT_" + config.EnvKey(reach.Service) + "_" + config.EnvKey(strconv.Itoa(reach.Target))
		if _, ok := values[key]; !ok {
			vars = append(vars, cargo.Var{Name: key})
		}
		if published := reach.published; !slices.Contains(values[key], published) {
			values[key] = append(values[key], published)
		}
		labels[key] = append(labels[key], label(reach.Port))
	}
	for i, variable := range vars {
		if len(values[variable.Name]) > 1 {
			return nil, fmt.Errorf("%s all set %s: %s", joinUniq(labels[variable.Name], " and "), variable.Name,
				strings.Join(values[variable.Name], ", "))
		}
		vars[i].Value = values[variable.Name][0]
	}
	return vars, nil
}

// CheckPorts fails on a port the worktree reaches outside 1 to 65535, which an offset added to a high port of main
// gives, before Compose sees it. It reads each end of a range.
func (override Override) CheckPorts() error {
	for _, reach := range override.reached {
		for end := range strings.SplitSeq(reach.published, "-") {
			if number, err := strconv.Atoi(end); err == nil && number >= 1 && number <= MaxPort {
				continue
			}
			fix := "Publish it on a lower port in main, or bay undock the worktree and dock it again for a smaller offset"
			if reach.host != "" {
				fix = "It comes from the dock at " + reach.host + ": undock that dock and dock it again for a smaller offset"
			}
			return fmt.Errorf("%s publishes %d on %s, outside 1 to %d. %s", reach.Service, reach.Target, reach.published, MaxPort, fix)
		}
	}
	return nil
}

// TCPPort is a TCP port the worktree publishes: its service, the port of the container, and the port of the host. Host
// is that of the source dock for a service shared from a dock, and "" for the worktree.
type TCPPort struct {
	Service   string
	Target    int
	Published string
	Host      string
}

// TCPPorts gives each TCP port the worktree publishes, or reaches in a source dock, once, in the order of the Compose
// file.
func (override Override) TCPPorts() []TCPPort {
	var ports []TCPPort
	for _, reach := range override.reached {
		other := TCPPort{reach.Service, reach.Target, reach.published, reach.host}
		if reach.Protocol == "tcp" && !slices.Contains(ports, other) {
			ports = append(ports, other)
		}
	}
	return ports
}

// PortMap gives each port of main the worktree publishes, or reaches in a source dock, and its port there, for the
// rewrite of a dotenv file. The first service of a port wins.
func (override Override) PortMap() []cargo.Port {
	var moves []cargo.Port
	for _, reach := range override.reached {
		// A range of the source as long as the one of the files moves port by port; any other pair moves nothing.
		from, moved := numbers(reach.Published), numbers(reach.published)
		if len(from) == 0 || len(from) != len(moved) {
			continue
		}
		for _, move := range portMoves([]string{reach.Published}, moved[0]-from[0]) {
			move.Host = reach.host
			if !slices.ContainsFunc(moves, func(existing cargo.Port) bool { return existing.From == move.From }) {
				moves = append(moves, move)
			}
		}
	}
	return moves
}

func (override Override) published(port parser.Port) string {
	return shift(port.Published, override.plan.Offset)
}

// Own gives the ports the worktree publishes for a service, on the host.
func (override Override) Own(service string) []parser.Port {
	var ports []parser.Port
	for _, port := range override.own {
		if port.Service == service {
			port.Published = override.published(port)
			ports = append(ports, port)
		}
	}
	return ports
}

func label(port parser.Port) string {
	return fmt.Sprintf("%s:%d/%s", port.Service, port.Target, port.Protocol)
}

func joinUniq(list []string, sep string) string {
	var out []string
	for _, item := range list {
		if !slices.Contains(out, item) {
			out = append(out, item)
		}
	}
	return strings.Join(out, sep)
}
