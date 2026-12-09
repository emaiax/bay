// Package config finds, parses, validates and builds .bay.yaml, the config of a repo.
package config

import (
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/emaiax/bay/internal/cargo"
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
	Cargo          Manifest
}

// Dir is the directory of the config file.
func (c Config) Dir() string { return filepath.Dir(c.Path) }

// Manifest is the cargo of a config: files, volumes and services, in that order.
type Manifest []cargo.Item

// Of gives the items of one list.
func (m Manifest) Of(list string) []cargo.Item {
	var items []cargo.Item
	for _, i := range m {
		if i.Kind.List == list {
			items = append(items, i)
		}
	}
	return items
}

// HasID says whether an item has id.
func (m Manifest) HasID(id string) bool {
	for _, i := range m {
		if i.ID == id {
			return true
		}
	}
	return false
}

// ServicesIn gives the names of the services that modes, id to mode, put in mode.
func (m Manifest) ServicesIn(modes map[string]string, mode string) []string {
	var names []string
	for _, i := range m.Of(cargo.ServiceCargo.List) {
		if modes[i.ID] == mode {
			names = append(names, i.Names...)
		}
	}
	return names
}

// Locate finds the config of the repo whose main checkout is root: .bay.yaml, .bay.json, then the one in home named
// after the directory of root.
func Locate(root, home string) (string, error) {
	candidates := []string{filepath.Join(root, ".bay.yaml"), filepath.Join(root, ".bay.json")}
	// With no home, the last one would be a path under the current directory.
	if home != "" {
		candidates = append(candidates, GlobalPath(root, home))
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.Mode().IsRegular() {
			return c, nil
		}
	}
	return "", Error{Message: "no config found. Looked for:\n  " + strings.Join(candidates, "\n  ") +
		"\nRun bay init to write a draft from docker compose config"}
}

// GlobalPath is the config of the repo of main root kept out of it, under home.
func GlobalPath(root, home string) string {
	return filepath.Join(home, ".config", "bay", filepath.Base(root)+".yaml")
}

// For locates and loads the config of the repo whose main checkout is root.
func For(root, home string) (Config, error) {
	path, err := Locate(root, home)
	if err != nil {
		return Config{}, err
	}
	return Load(path)
}

// Load parses the file, validates it and builds the Config. A problem returns one Error with every message at once,
// each after the path of the file.
func Load(path string) (Config, error) {
	data, err := Parse(path)
	if err != nil {
		return Config{}, err
	}
	m, ok := data.(*Map)
	if !ok {
		return Config{}, Error{Message: path + ": the config must be a map"}
	}
	if err := Validate(path, m); err != nil {
		return Config{}, err
	}
	return Build(path, m), nil
}

// Validate checks data against every rule of the config and returns every problem at once, as one Error with one line
// each after the path of the file.
func Validate(path string, data *Map) error {
	problems := validate(data)
	if len(problems) == 0 {
		return nil
	}
	lines := make([]string, 0, len(problems))
	for _, p := range byPath(problems) {
		lines = append(lines, path+": "+message(p))
	}
	return Error{Message: strings.Join(lines, "\n")}
}

// Build makes the Config of data that validate passed, with the defaults of the keys it leaves out.
func Build(path string, data *Map) Config {
	get := func(m *Map, key string, def any) any {
		if v, ok := m.Get(key); ok && v != nil {
			return v
		}
		return def
	}
	ports := get(data, "ports", &Map{}).(*Map)
	containers := get(data, "containers", &Map{}).(*Map)
	c := Config{
		Path:           path,
		Version:        int(data.mustInt("version")),
		Project:        get(data, "project", "").(string),
		Base:           get(data, "base", "").(string),
		Engine:         get(data, "engine", "docker").(string),
		Verbosity:      get(data, "verbosity", "info").(string),
		PortOffset:     get(ports, "offset", "hash").(string),
		PortStep:       portStep(get(ports, "step", big.NewInt(10)).(*big.Int)),
		ContainersWait: get(containers, "wait", true).(bool),
	}
	lists := get(data, "cargo", &Map{}).(*Map)
	for _, kind := range cargo.Kinds() {
		get(lists, kind.List, &Map{}).(*Map).Each(func(id, body any) {
			c.Cargo = append(c.Cargo, item(kind, id.(string), body.(*Map)))
		})
	}
	return c
}

// portStep is the step as an int. The config takes a step of any size, and any step above the highest port
// leaves no dock free, so a larger one counts as the largest int32.
func portStep(step *big.Int) int {
	if !step.IsInt64() || step.Int64() > math.MaxInt32 {
		return math.MaxInt32
	}
	return int(step.Int64())
}

func (m *Map) mustInt(key string) int64 {
	v, _ := m.Get(key)
	return v.(*big.Int).Int64()
}

// pairOf gives the source and the target of a name: a string is both.
func pairOf(name any) (source, target string) {
	if pair, ok := name.(*Map); ok {
		s, _ := pair.Get("source")
		t, _ := pair.Get("target")
		return s.(string), t.(string)
	}
	return name.(string), name.(string)
}

func stringList(v any) []string {
	if s, ok := v.(string); ok {
		return []string{s}
	}
	var list []string
	for _, e := range v.([]any) {
		list = append(list, e.(string))
	}
	return list
}

// item builds one cargo item. name defaults to the id, names is the list form, and a pair names its target.
func item(kind *cargo.Kind, id string, body *Map) cargo.Item {
	i := cargo.Item{Kind: kind, ID: id}
	names := []any{id}
	if v, ok := body.Get("names"); ok && v != nil {
		names = v.([]any)
	} else if v, ok := body.Get("name"); ok {
		names = []any{v}
	}
	for _, name := range names {
		source, target := pairOf(name)
		i.Names = append(i.Names, kind.Clean(target))
		i.Sources = append(i.Sources, kind.Clean(source))
	}
	if v, ok := body.Get("mode"); ok {
		i.Mode = v.(string)
	}
	if v, ok := body.Get("ask"); ok {
		i.Ask = stringList(v)
	}
	hooks := func(key string) []cargo.Hook {
		var hs []cargo.Hook
		if v, ok := body.Get(key); ok {
			v.(*Map).Each(func(mode, cmds any) { hs = append(hs, cargo.Hook{On: toS(mode), Commands: stringList(cmds)}) })
		}
		return hs
	}
	i.Before, i.After = hooks("before"), hooks("after")
	if v, ok := body.Get("vars"); ok {
		v.(*Map).Each(func(name, value any) { i.Vars = append(i.Vars, cargo.Var{Name: name.(string), Value: toS(value)}) })
	}
	if v, ok := body.Get("dotenv"); ok {
		i.Dotenv = v.(bool)
	}
	if v, ok := body.Get("host"); ok {
		i.Host = v.(bool)
	}
	return i
}
