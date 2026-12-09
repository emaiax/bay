package dock

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/engine/compose/parser"
	"github.com/emaiax/bay/internal/jsontext"
)

// YAML gives the override as bay writes it, values as JSON so no string needs YAML quoting. With no service to
// change, it writes services: {}, since a bare services: is null, which Compose rejects.
func (override Override) YAML() string {
	services := override.servicesSection()
	lines := []string{"name: " + jsontext.Quote(override.plan.Project)}
	if len(services) > 0 {
		lines = append(lines, "services:")
		lines = append(lines, services...)
	} else {
		lines = append(lines, "services: {}")
	}
	if len(override.plan.MainServices) > 0 {
		lines = append(lines, "networks:", "  "+networkKey+": "+external(override.plan.Network))
	}
	if len(override.plan.Share) > 0 {
		lines = append(lines, "volumes:")
		// !override drops the driver and labels of the base volume, which Compose rejects next to external.
		for _, volume := range override.plan.Share {
			lines = append(lines, "  "+jsontext.Quote(volume.Key)+": !override "+external(volume.Name))
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func external(name string) string { return `{"external":true,"name":` + jsontext.Quote(name) + "}" }

func (override Override) servicesSection() []string {
	var lines []string
	for _, name := range override.compose.Services() {
		if body := override.serviceLines(name); len(body) > 0 {
			lines = append(lines, "  "+jsontext.Quote(name)+":")
			lines = append(lines, body...)
		}
	}
	return lines
}

func (override Override) serviceLines(name string) []string {
	// Compose rejects a scale that differs from deploy.replicas, so both go to 0.
	if slices.Contains(override.off, name) {
		return []string{"    scale: 0", `    deploy: {"replicas": 0}`}
	}
	var lines []string
	ports := override.compose.Ports(name)
	if slices.ContainsFunc(ports, func(port parser.Port) bool { return port.Published != "" }) {
		lines = append(lines, "    ports: !override")
		for _, port := range ports {
			lines = append(lines, "      - "+override.portJSON(unmoved(override.compose, port, override.plan.Offset)))
		}
	}
	if slices.Contains(override.joining, name) {
		networks, _ := override.compose.Networks(name)
		names := make([]string, 0, len(networks)+1)
		for _, network := range append(slices.Clone(networks), networkKey) {
			names = append(names, jsontext.Quote(network))
		}
		lines = append(lines, "    networks: ["+strings.Join(names, ",")+"]")
	}
	return lines
}

// portJSON is the port as Compose gave it, keys in order, with no mode and the published port of the worktree.
func (override Override) portJSON(port parser.Port) string {
	fields, err := orderedFields(port.Raw)
	if err != nil {
		return string(port.Raw)
	}
	var parts []string
	for _, field := range fields {
		value := field.value
		switch {
		case field.key == "mode":
			continue
		case field.key == "published" && port.Published != "":
			value = jsontext.Quote(override.published(port))
		}
		parts = append(parts, jsontext.Quote(field.key)+":"+value)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

type field struct{ key, value string }

// orderedFields gives the fields of a JSON object in order, each value compact, a string written as jsontext.Quote
// writes it.
func orderedFields(raw json.RawMessage) ([]field, error) {
	names, err := parser.Keys(raw)
	if err != nil {
		return nil, err
	}
	var values map[string]json.RawMessage
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	fields := make([]field, 0, len(names))
	for _, name := range names {
		fieldRaw := values[name]
		var text string
		if json.Unmarshal(fieldRaw, &text) == nil {
			fields = append(fields, field{name, jsontext.Quote(text)})
			continue
		}
		var buffer bytes.Buffer
		if err := json.Compact(&buffer, fieldRaw); err != nil {
			return nil, err
		}
		fields = append(fields, field{name, buffer.String()})
	}
	return fields, nil
}

// Problems gives what a plain docker compose config shows that differs from the override, or nothing when Compose
// reads it.
func (override Override) Problems(after parser.Compose) []string {
	var missing []string
	want := make([]string, 0, len(override.own)+len(override.off)+len(override.joining))
	for _, port := range override.own {
		want = append(want, port.Service)
	}
	want = append(append(want, override.off...), override.joining...)
	for _, name := range want {
		if !slices.Contains(after.Services(), name) && !slices.Contains(missing, name) {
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
	if after.Name != override.plan.Project {
		name := after.Name
		if name == "" {
			name = "not set"
		}
		problems = append(problems, "the project is "+name+", not "+override.plan.Project+
			": a COMPOSE_PROJECT_NAME in .env, or a Compose that ignores name: in an override")
	}
	problems = append(problems, override.portProblems(after)...)
	for _, name := range override.plan.MainServices {
		if scale := after.Scale(name); scale == nil || *scale != 0 {
			problems = append(problems, name+" does not have scale 0")
		}
	}
	for _, name := range override.joining {
		if networks, _ := after.Networks(name); !slices.Contains(networks, networkKey) {
			problems = append(problems, name+" is not on the network "+override.plan.Network)
		}
	}
	return problems
}

func (override Override) portProblems(after parser.Compose) []string {
	var services []string
	for _, port := range override.own {
		if !slices.Contains(services, port.Service) {
			services = append(services, port.Service)
		}
	}
	var problems []string
	for _, service := range services {
		var shown, expected []string
		for _, port := range after.Ports(service) {
			shown = append(shown, port.Published)
		}
		var ports []parser.Port
		for _, port := range override.own {
			if port.Service == service {
				ports = append(ports, port)
				expected = append(expected, override.published(port))
			}
		}
		for _, port := range ports {
			if !slices.Contains(shown, override.published(port)) {
				problems = append(problems, service+" does not publish "+override.published(port))
			}
			if slices.Contains(shown, port.Published) && !slices.Contains(expected, port.Published) {
				problems = append(problems, service+" publishes "+port.Published+", the port of main")
			}
		}
	}
	return problems
}
