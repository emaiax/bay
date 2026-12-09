// Package config finds, parses, validates and builds .bay.yaml, the config of a repo.
package config

import (
	"path/filepath"
	"strings"

	"github.com/emaiax/bay/internal/bay/cargo"
)

// Error is an invalid config or a wrong usage: the CLI exits 2 on it. cargo defines it, since config imports cargo and
// the files of main can break the config too.
type Error = cargo.ConfigError

// Config is the config of a repo, once validate passed it. Base is "" when the config sets none.
type Config struct {
	Path       string
	Version    int
	Project    string
	Base       string
	Engine     string
	Verbosity  string
	PortOffset string
	PortStep   int
	// ContainersWait says whether bay run and bay start wait for the containers, as containers.wait says.
	ContainersWait bool
	Cargo          CargoManifest
}

// Dir is the directory of the config file.
func (cfg Config) Dir() string { return filepath.Dir(cfg.Path) }

// CargoManifest is the cargo a config lists: files, volumes and services, in that order.
type CargoManifest []cargo.Item

// Of gives the items of one list.
func (manifest CargoManifest) Of(list string) []cargo.Item {
	var items []cargo.Item
	for _, item := range manifest {
		if item.Kind.List == list {
			items = append(items, item)
		}
	}
	return items
}

// HasID says whether an item has itemID.
func (manifest CargoManifest) HasID(itemID string) bool {
	for _, item := range manifest {
		if item.ID == itemID {
			return true
		}
	}
	return false
}

// ServicesIn gives the names of the services that modes, id to mode, put in mode.
func (manifest CargoManifest) ServicesIn(modes map[string]string, mode string) []string {
	var names []string
	for _, item := range manifest.Of(cargo.ServiceCargo.List) {
		if modes[item.ID] == mode {
			names = append(names, item.Names...)
		}
	}
	return names
}

// Load parses the file, validates it and builds the Config. A problem returns one Error with every message at once,
// each after the path of the file.
func Load(path string) (Config, error) {
	data, err := parse(path)
	if err != nil {
		return Config{}, err
	}
	fields, ok := data.(*Map)
	if !ok {
		return Config{}, Error{Message: path + ": the config must be a map"}
	}
	if err := validateFile(path, fields); err != nil {
		return Config{}, err
	}
	return build(path, fields), nil
}

// validateFile checks data against every rule of the config and returns every problem at once, as one Error with one line
// each after the path of the file.
func validateFile(path string, data *Map) error {
	problems := validate(data)
	if len(problems) == 0 {
		return nil
	}
	lines := make([]string, 0, len(problems))
	for _, problem := range byPath(problems) {
		lines = append(lines, path+": "+message(problem))
	}
	return Error{Message: strings.Join(lines, "\n")}
}
