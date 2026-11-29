// Package compose is what bay reads from and writes to the Compose files: the parsed config, the published ports, the
// override, the dock of a worktree, and the port check of the host.
package compose

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/config"
)

// Compose is the output of docker compose config --format json.
type Compose struct {
	Name     string
	services []string
	service  map[string]service
	volumes  map[string]struct {
		Name     string `json:"name"`
		External bool   `json:"external"`
	}
	// volumeKeys are the keys of volumes in the order of the config.
	volumeKeys []string
	// base are the ports of main, which a worktree moves.
	base []Port
}

type service struct {
	Ports       []json.RawMessage `json:"ports"`
	Networks    json.RawMessage   `json:"networks"`
	NetworkMode string            `json:"network_mode"`
	Scale       *int              `json:"scale"`
	Volumes     []struct {
		Type   string `json:"type"`
		Source string `json:"source"`
	} `json:"volumes"`
}

// Port is one port of a service. Published is "" for a port with no host number.
type Port struct {
	Service          string
	Target           int
	Published        string
	HostIP, Protocol string
	// Raw is the port as Compose wrote it, keys in order, for the override.
	Raw json.RawMessage
}

// Parse reads the JSON of docker compose config.
func Parse(data []byte) (Compose, error) {
	var top struct {
		Name     string          `json:"name"`
		Services json.RawMessage `json:"services"`
		Volumes  json.RawMessage `json:"volumes"`
	}
	if err := json.Unmarshal(data, &top); err != nil {
		return Compose{}, fmt.Errorf("docker compose config: %w", err)
	}
	c := Compose{Name: top.Name, service: map[string]service{}}
	if len(top.Volumes) > 0 && string(top.Volumes) != "null" {
		var err error
		if c.volumeKeys, err = keys(top.Volumes); err != nil {
			return Compose{}, fmt.Errorf("docker compose config: %w", err)
		}
		if err := json.Unmarshal(top.Volumes, &c.volumes); err != nil {
			return Compose{}, fmt.Errorf("docker compose config: %w", err)
		}
	}
	if len(top.Services) == 0 || string(top.Services) == "null" {
		return c, nil
	}
	names, err := keys(top.Services)
	if err != nil {
		return Compose{}, fmt.Errorf("docker compose config: %w", err)
	}
	if err := json.Unmarshal(top.Services, &c.service); err != nil {
		return Compose{}, fmt.Errorf("docker compose config: %w", err)
	}
	c.services = names
	return c, nil
}

// keys gives the keys of a JSON object in their order.
func keys(raw json.RawMessage) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, fmt.Errorf("expected an object, got %s", raw)
	}
	var names []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		names = append(names, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return names, nil
}

// Services gives the names of the services, in the order of the config.
func (c Compose) Services() []string { return c.services }

// Ports gives every port of the services, or of the named ones, published or not.
func (c Compose) Ports(services ...string) []Port {
	if len(services) == 0 {
		services = c.services
	}
	var ports []Port
	for _, name := range services {
		for _, raw := range c.service[name].Ports {
			var p struct {
				Target    int    `json:"target"`
				Published any    `json:"published"`
				HostIP    string `json:"host_ip"`
				Protocol  string `json:"protocol"`
			}
			if json.Unmarshal(raw, &p) != nil {
				continue
			}
			published := ""
			if p.Published != nil {
				published = fmt.Sprint(p.Published)
			}
			ports = append(ports, Port{Service: name, Target: p.Target, Published: published, HostIP: p.HostIP,
				Protocol: p.Protocol, Raw: raw})
		}
	}
	return ports
}

// VolumeUsers gives each named volume and the services that mount it, by service name.
func (c Compose) VolumeUsers() map[string][]string {
	users := map[string][]string{}
	for _, name := range slices.Sorted(slices.Values(c.services)) {
		for _, v := range c.service[name].Volumes {
			if v.Type == "volume" && v.Source != "" && !slices.Contains(users[v.Source], name) {
				users[v.Source] = append(users[v.Source], name)
			}
		}
	}
	return users
}

// Networks gives the networks of a service, or false for one with network_mode, which cannot join a network.
func (c Compose) Networks(name string) ([]string, bool) {
	s := c.service[name]
	if s.NetworkMode != "" {
		return nil, false
	}
	if len(s.Networks) == 0 || string(s.Networks) == "null" {
		return []string{"default"}, true
	}
	names, err := keys(s.Networks)
	if err != nil {
		return []string{"default"}, true
	}
	return names, true
}

// VolumeName gives the Docker name of a volume key: <project>_<key>, unless the file sets name.
func (c Compose) VolumeName(key string) (string, error) {
	if v, ok := c.volumes[key]; ok && v.Name != "" {
		return v.Name, nil
	}
	return "", config.Error{Message: "no volume " + key + " in docker compose config"}
}

// Over gives the config of a worktree with the ports of main as the ports it moves.
func (c Compose) Over(main Compose) Compose {
	c.base = main.Ports()
	return c
}

// unmoved gives p with the port of main when p is that port moved by offset already: Compose read it from a var of the
// worktree .env written from BAY_PORT_*, such as ${PORT:-4000}. A port the branch changed stays its own.
func (c Compose) unmoved(p Port, offset int) Port {
	for _, m := range c.base {
		if m.Service == p.Service && m.Target == p.Target && m.Protocol == p.Protocol && m.Published != "" &&
			Shift(m.Published, offset) == p.Published {
			p.Published = m.Published
			break
		}
	}
	return p
}

// Scale gives the scale of a service, or nil when the files set none.
func (c Compose) Scale(name string) *int { return c.service[name].Scale }

// Moved gives the ports this config publishes itself, moved by offset. The services of off, in mode share or skip,
// and those the files scale to 0, do not start here. Those of sources run in a dock, whose ports the worktree reaches.
func (c Compose) Moved(offset int, off []string, sources map[string]Source) Override {
	off = slices.Clone(off)
	for _, name := range c.services {
		if s := c.Scale(name); s != nil && *s == 0 && !slices.Contains(off, name) {
			off = append(off, name)
		}
	}
	return NewOverride(c, Plan{Offset: offset, Main: off, Sources: sources})
}

func label(p Port) string { return fmt.Sprintf("%s:%d/%s", p.Service, p.Target, p.Protocol) }

func joinUniq(list []string, sep string) string {
	var out []string
	for _, s := range list {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return strings.Join(out, sep)
}

// Volumes gives the keys of the named volumes, in the order of the config, without the project prefix.
func (c Compose) Volumes() []string { return c.volumeKeys }

// External says whether a volume is external: Compose never creates it.
func (c Compose) External(key string) bool { return c.volumes[key].External }

// FixedName says whether a volume has a name of its own, or is external, so every project shares it.
func (c Compose) FixedName(key string) bool {
	v := c.volumes[key]
	return v.External || v.Name != c.Name+"_"+key
}
