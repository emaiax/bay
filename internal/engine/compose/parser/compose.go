// Package parser reads the JSON of docker compose config: the services, their ports, networks and volumes, and the
// names of the Compose files
package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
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
	compose := Compose{Name: top.Name, service: map[string]service{}}
	if len(top.Volumes) > 0 && string(top.Volumes) != "null" {
		var err error
		if compose.volumeKeys, err = Keys(top.Volumes); err != nil {
			return Compose{}, fmt.Errorf("docker compose config: %w", err)
		}
		if err := json.Unmarshal(top.Volumes, &compose.volumes); err != nil {
			return Compose{}, fmt.Errorf("docker compose config: %w", err)
		}
	}
	if len(top.Services) == 0 || string(top.Services) == "null" {
		return compose, nil
	}
	names, err := Keys(top.Services)
	if err != nil {
		return Compose{}, fmt.Errorf("docker compose config: %w", err)
	}
	if err := json.Unmarshal(top.Services, &compose.service); err != nil {
		return Compose{}, fmt.Errorf("docker compose config: %w", err)
	}
	compose.services = names
	return compose, nil
}

// Keys gives the keys of a JSON object in their order
func Keys(raw json.RawMessage) ([]string, error) {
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
func (compose Compose) Services() []string { return compose.services }

// Ports gives every port of the services, or of the named ones, published or not.
func (compose Compose) Ports(services ...string) []Port {
	if len(services) == 0 {
		services = compose.services
	}
	var ports []Port
	for _, name := range services {
		for _, raw := range compose.service[name].Ports {
			var decoded struct {
				Target    int    `json:"target"`
				Published any    `json:"published"`
				HostIP    string `json:"host_ip"`
				Protocol  string `json:"protocol"`
			}
			if json.Unmarshal(raw, &decoded) != nil {
				continue
			}
			published := ""
			if decoded.Published != nil {
				published = fmt.Sprint(decoded.Published)
			}
			ports = append(ports, Port{Service: name, Target: decoded.Target, Published: published, HostIP: decoded.HostIP,
				Protocol: decoded.Protocol, Raw: raw})
		}
	}
	return ports
}

// VolumeUsers gives each named volume and the services that mount it, by service name.
func (compose Compose) VolumeUsers() map[string][]string {
	users := map[string][]string{}
	for _, name := range slices.Sorted(slices.Values(compose.services)) {
		for _, volume := range compose.service[name].Volumes {
			if volume.Type == "volume" && volume.Source != "" && !slices.Contains(users[volume.Source], name) {
				users[volume.Source] = append(users[volume.Source], name)
			}
		}
	}
	return users
}

// Networks gives the networks of a service, or false for one with network_mode, which cannot join a network.
func (compose Compose) Networks(name string) ([]string, bool) {
	service := compose.service[name]
	if service.NetworkMode != "" {
		return nil, false
	}
	if len(service.Networks) == 0 || string(service.Networks) == "null" {
		return []string{"default"}, true
	}
	names, err := Keys(service.Networks)
	if err != nil {
		return []string{"default"}, true
	}
	return names, true
}

// VolumeName gives the Docker name of a volume key: <project>_<key>, unless the file sets name. False when the config
// has no such volume, or gives it no name
func (compose Compose) VolumeName(key string) (string, bool) {
	if volume, ok := compose.volumes[key]; ok && volume.Name != "" {
		return volume.Name, true
	}
	return "", false
}

// Over gives compose with the ports of main, which a worktree moves
func (compose Compose) Over(main Compose) Compose {
	compose.base = main.Ports()
	return compose
}

// Base gives the ports of main that Over set, or nil
func (compose Compose) Base() []Port { return compose.base }

// Scale gives the scale of a service, or nil when the files set none.
func (compose Compose) Scale(name string) *int { return compose.service[name].Scale }

// Volumes gives the keys of the named volumes, in the order of the config, without the project prefix.
func (compose Compose) Volumes() []string { return compose.volumeKeys }

// External says whether a volume is external: Compose never creates it.
func (compose Compose) External(key string) bool { return compose.volumes[key].External }

// FixedName says whether a volume has a name of its own, or is external, so every project shares it.
func (compose Compose) FixedName(key string) bool {
	volume := compose.volumes[key]
	return volume.External || volume.Name != compose.Name+"_"+key
}
