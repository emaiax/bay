package compose

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// YAML gives the override as bay writes it, values as JSON so no string needs YAML quoting. With no service to
// change, it writes services: {}, since a bare services: is null, which Compose rejects.
func (o Override) YAML() string {
	services := o.servicesSection()
	lines := []string{"name: " + JSONText(o.plan.Project)}
	if len(services) > 0 {
		lines = append(lines, "services:")
		lines = append(lines, services...)
	} else {
		lines = append(lines, "services: {}")
	}
	if len(o.plan.Main) > 0 {
		lines = append(lines, "networks:", "  "+NetworkKey+": "+external(o.plan.Network))
	}
	if len(o.plan.Share) > 0 {
		lines = append(lines, "volumes:")
		// !override drops the driver and labels of the base volume, which Compose rejects next to external.
		for _, v := range o.plan.Share {
			lines = append(lines, "  "+JSONText(v.Key)+": !override "+external(v.Name))
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func external(name string) string { return `{"external":true,"name":` + JSONText(name) + "}" }

func (o Override) servicesSection() []string {
	var lines []string
	for _, name := range o.compose.services {
		if body := o.serviceLines(name); len(body) > 0 {
			lines = append(lines, "  "+JSONText(name)+":")
			lines = append(lines, body...)
		}
	}
	return lines
}

func (o Override) serviceLines(name string) []string {
	// Compose rejects a scale that differs from deploy.replicas, so both go to 0.
	if slices.Contains(o.off, name) {
		return []string{"    scale: 0", `    deploy: {"replicas": 0}`}
	}
	var lines []string
	ports := o.compose.Ports(name)
	if slices.ContainsFunc(ports, func(p Port) bool { return p.Published != "" }) {
		lines = append(lines, "    ports: !override")
		for _, p := range ports {
			lines = append(lines, "      - "+o.portJSON(o.compose.unmoved(p, o.plan.Offset)))
		}
	}
	if slices.Contains(o.joining, name) {
		networks, _ := o.compose.Networks(name)
		names := make([]string, 0, len(networks)+1)
		for _, n := range append(slices.Clone(networks), NetworkKey) {
			names = append(names, JSONText(n))
		}
		lines = append(lines, "    networks: ["+strings.Join(names, ",")+"]")
	}
	return lines
}

// portJSON is the port as Compose gave it, keys in order, with no mode and the published port of the worktree.
func (o Override) portJSON(p Port) string {
	fields, err := orderedFields(p.Raw)
	if err != nil {
		return string(p.Raw)
	}
	var parts []string
	for _, f := range fields {
		value := f.value
		switch {
		case f.key == "mode":
			continue
		case f.key == "published" && p.Published != "":
			value = JSONText(o.published(p))
		}
		parts = append(parts, JSONText(f.key)+":"+value)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

type field struct{ key, value string }

// orderedFields gives the fields of a JSON object in order, each value compact, a string written as JSONText
// writes it.
func orderedFields(raw json.RawMessage) ([]field, error) {
	names, err := keys(raw)
	if err != nil {
		return nil, err
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	fields := make([]field, 0, len(names))
	for _, name := range names {
		v := values[name]
		var s string
		if json.Unmarshal(v, &s) == nil {
			fields = append(fields, field{name, JSONText(s)})
			continue
		}
		var b bytes.Buffer
		if err := json.Compact(&b, v); err != nil {
			return nil, err
		}
		fields = append(fields, field{name, b.String()})
	}
	return fields, nil
}

// JSONText is s as a JSON string: only the quote, the backslash and control characters are
// escaped, so < > & and U+2028 stay as they are.
func JSONText(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// Problems gives what a plain docker compose config shows that differs from the override, or nothing when Compose
// reads it.
func (o Override) Problems(after Compose) []string {
	var missing []string
	want := make([]string, 0, len(o.own)+len(o.off)+len(o.joining))
	for _, p := range o.own {
		want = append(want, p.Service)
	}
	want = append(append(want, o.off...), o.joining...)
	for _, name := range want {
		if !slices.Contains(after.services, name) && !slices.Contains(missing, name) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		problems := make([]string, len(missing))
		for i, name := range missing {
			problems[i] = name + " is missing from docker compose config"
		}
		return problems
	}
	var problems []string
	if after.Name != o.plan.Project {
		name := after.Name
		if name == "" {
			name = "not set"
		}
		problems = append(problems, "the project is "+name+", not "+o.plan.Project+
			": a COMPOSE_PROJECT_NAME in .env, or a Compose that ignores name: in an override")
	}
	problems = append(problems, o.portProblems(after)...)
	for _, name := range o.plan.Main {
		if s := after.Scale(name); s == nil || *s != 0 {
			problems = append(problems, name+" does not have scale 0")
		}
	}
	for _, name := range o.joining {
		if networks, _ := after.Networks(name); !slices.Contains(networks, NetworkKey) {
			problems = append(problems, name+" is not on the network "+o.plan.Network)
		}
	}
	return problems
}

func (o Override) portProblems(after Compose) []string {
	var services []string
	for _, p := range o.own {
		if !slices.Contains(services, p.Service) {
			services = append(services, p.Service)
		}
	}
	var problems []string
	for _, service := range services {
		var shown, expected []string
		for _, p := range after.Ports(service) {
			shown = append(shown, p.Published)
		}
		var ports []Port
		for _, p := range o.own {
			if p.Service == service {
				ports = append(ports, p)
				expected = append(expected, o.published(p))
			}
		}
		for _, p := range ports {
			if !slices.Contains(shown, o.published(p)) {
				problems = append(problems, service+" does not publish "+o.published(p))
			}
			if slices.Contains(shown, p.Published) && !slices.Contains(expected, p.Published) {
				problems = append(problems, service+" publishes "+p.Published+", the port of main")
			}
		}
	}
	return problems
}
