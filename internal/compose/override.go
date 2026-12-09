package compose

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/config"
)

// Plan is what the override of a worktree changes. Main holds the services in mode share, which main runs; Skip those
// in mode skip, which nobody runs.
type Plan struct {
	Project string
	Offset  int
	Main    []string
	Skip    []string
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
	Ports []Port
}

// Volume is a volume key and its Docker name.
type Volume struct{ Key, Name string }

// NetworkKey is the key of the bay network in the override.
const NetworkKey = "bay"

// Override is the Compose override bay writes for a worktree, and what it publishes.
type Override struct {
	compose Compose
	plan    Plan
	off     []string
	own     []Port
	// reached are the ports the worktree reaches on the host, in the order of the files: its own, and those of the
	// services a source dock runs.
	reached []reach
	// joining are the services that join the bay network: every one that starts, when main shares some.
	joining []string
}

// NewOverride gives the override of plan over the config of a checkout.
func NewOverride(c Compose, plan Plan) Override {
	off := slices.Clone(plan.Main)
	for _, s := range plan.Skip {
		if !slices.Contains(off, s) {
			off = append(off, s)
		}
	}
	var own []Port
	var reached []reach
	// seen counts the ports of each service, container port and protocol, so the second one meets the second of the
	// source.
	seen := map[string]int{}
	for _, p := range c.Ports() {
		source, sourced := plan.Sources[p.Service]
		switch {
		case p.Published == "":
		case !slices.Contains(off, p.Service):
			p = c.unmoved(p, plan.Offset)
			own = append(own, p)
			reached = append(reached, reach{p, Shift(p.Published, plan.Offset), ""})
		case sourced:
			// The port the source dock publishes for the same container port, whatever its files and its offset made it.
			var same []Port
			for _, q := range source.Ports {
				if q.Target == p.Target && q.Protocol == p.Protocol {
					same = append(same, q)
				}
			}
			if n := seen[label(p)]; n < len(same) {
				reached = append(reached, reach{p, same[n].Published, source.Host})
			}
			seen[label(p)]++
		}
	}
	var joining []string
	if len(plan.Main) > 0 {
		for _, name := range c.services {
			if _, ok := c.Networks(name); ok && !slices.Contains(off, name) {
				joining = append(joining, name)
			}
		}
	}
	return Override{compose: c, plan: plan, off: off, own: own, reached: reached, joining: joining}
}

// reach is a port of the files the worktree reaches on the host: published is where, on the host of a source dock, or
// "" for the worktree.
type reach struct {
	Port
	published, host string
}

// Var is one BAY_PORT_* variable.
type Var struct{ Name, Value string }

// Env gives the BAY_PORT_<SERVICE>_<TARGET> of each port the worktree publishes, or reaches in a source dock. Two
// ports that set one variable to two values are an error.
func (o Override) Env() ([]Var, error) {
	if err := o.CheckPorts(); err != nil {
		return nil, err
	}
	var vars []Var
	values := map[string][]string{}
	labels := map[string][]string{}
	for _, p := range o.reached {
		key := "BAY_PORT_" + config.EnvKey(p.Service) + "_" + config.EnvKey(strconv.Itoa(p.Target))
		if _, ok := values[key]; !ok {
			vars = append(vars, Var{Name: key})
		}
		if v := p.published; !slices.Contains(values[key], v) {
			values[key] = append(values[key], v)
		}
		labels[key] = append(labels[key], label(p.Port))
	}
	for i, v := range vars {
		if len(values[v.Name]) > 1 {
			return nil, fmt.Errorf("%s all set %s: %s", joinUniq(labels[v.Name], " and "), v.Name,
				strings.Join(values[v.Name], ", "))
		}
		vars[i].Value = values[v.Name][0]
	}
	return vars, nil
}

// CheckPorts fails on a port the worktree reaches outside 1 to 65535, which an offset added to a high port of main
// gives, before Compose sees it. It reads each end of a range.
func (o Override) CheckPorts() error {
	for _, p := range o.reached {
		for end := range strings.SplitSeq(p.published, "-") {
			if n, err := strconv.Atoi(end); err == nil && n >= 1 && n <= MaxPort {
				continue
			}
			fix := "Publish it on a lower port in main, or bay undock the worktree and dock it again for a smaller offset"
			if p.host != "" {
				fix = "It comes from the dock at " + p.host + ": undock that dock and dock it again for a smaller offset"
			}
			return fmt.Errorf("%s publishes %d on %s, outside 1 to %d. %s", p.Service, p.Target, p.published, MaxPort, fix)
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
func (o Override) TCPPorts() []TCPPort {
	var ports []TCPPort
	for _, p := range o.reached {
		t := TCPPort{p.Service, p.Target, p.published, p.host}
		if p.Protocol == "tcp" && !slices.Contains(ports, t) {
			ports = append(ports, t)
		}
	}
	return ports
}

// PortMap gives each port of main the worktree publishes, or reaches in a source dock, and its port there, for the
// rewrite of a dotenv file. The first service of a port wins.
func (o Override) PortMap() []Move {
	var moves []Move
	for _, p := range o.reached {
		// A range of the source as long as the one of the files moves port by port; any other pair moves nothing.
		from, to := Numbers(p.Published), Numbers(p.published)
		if len(from) == 0 || len(from) != len(to) {
			continue
		}
		for _, m := range Moves([]string{p.Published}, to[0]-from[0]) {
			m.Host = p.host
			if !slices.ContainsFunc(moves, func(n Move) bool { return n.From == m.From }) {
				moves = append(moves, m)
			}
		}
	}
	return moves
}

func (o Override) published(p Port) string { return Shift(p.Published, o.plan.Offset) }

// Own gives the ports the worktree publishes for a service, on the host.
func (o Override) Own(service string) []Port {
	var ports []Port
	for _, p := range o.own {
		if p.Service == service {
			p.Published = o.published(p)
			ports = append(ports, p)
		}
	}
	return ports
}
