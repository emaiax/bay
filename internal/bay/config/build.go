package config

import (
	"math"
	"math/big"

	"github.com/emaiax/bay/internal/bay/cargo"
)

// build makes the Config of data that validate passed, with the defaults of the keys it leaves out.
func build(path string, data *Map) Config {
	get := func(fields *Map, key string, fallback any) any {
		if value, ok := fields.Get(key); ok && value != nil {
			return value
		}
		return fallback
	}
	ports := get(data, "ports", &Map{}).(*Map)
	containers := get(data, "containers", &Map{}).(*Map)
	cfg := Config{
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
		get(lists, kind.List, &Map{}).(*Map).Each(func(itemID, body any) {
			cfg.Cargo = append(cfg.Cargo, item(kind, itemID.(string), body.(*Map)))
		})
	}
	return cfg
}

// portStep is the step as an int. The config takes a step of any size, and any step above the highest port
// leaves no dock free, so a larger one counts as the largest int32.
func portStep(step *big.Int) int {
	if !step.IsInt64() || step.Int64() > math.MaxInt32 {
		return math.MaxInt32
	}
	return int(step.Int64())
}

func (fields *Map) mustInt(key string) int64 {
	value, _ := fields.Get(key)
	return value.(*big.Int).Int64()
}

// pairOf gives the source and the target of a name: a string is both.
func pairOf(name any) (source, target string) {
	if pair, ok := name.(*Map); ok {
		sourceValue, _ := pair.Get("source")
		targetValue, _ := pair.Get("target")
		return sourceValue.(string), targetValue.(string)
	}
	return name.(string), name.(string)
}

func stringList(value any) []string {
	if text, ok := value.(string); ok {
		return []string{text}
	}
	var list []string
	for _, element := range value.([]any) {
		list = append(list, element.(string))
	}
	return list
}

// rawNames gives the names of an item as .bay.yaml writes them: names, the list form, else name, else the id. Each one
// is a name or a pair, whose target pairOf gives
func rawNames(itemID string, body *Map) []any {
	if value, ok := body.Get("names"); ok && value != nil {
		return value.([]any)
	}
	if value, ok := body.Get("name"); ok {
		return []any{value}
	}
	return []any{itemID}
}

// item builds one cargo item, with the names of rawNames
func item(kind *cargo.Kind, itemID string, body *Map) cargo.Item {
	item := cargo.Item{Kind: kind, ID: itemID}
	for _, name := range rawNames(itemID, body) {
		source, target := pairOf(name)
		item.Names = append(item.Names, kind.Clean(target))
		item.Sources = append(item.Sources, kind.Clean(source))
	}
	if value, ok := body.Get("mode"); ok {
		item.Mode = value.(string)
	}
	if value, ok := body.Get("ask"); ok {
		item.Ask = stringList(value)
	}
	hooks := func(key string) []cargo.Hook {
		var hooks []cargo.Hook
		if value, ok := body.Get(key); ok {
			value.(*Map).Each(func(mode, cmds any) {
				hooks = append(hooks, cargo.Hook{On: asString(mode), Commands: stringList(cmds)})
			})
		}
		return hooks
	}
	item.Before, item.After = hooks("before"), hooks("after")
	if vars, ok := body.Get("vars"); ok {
		vars.(*Map).Each(func(name, value any) {
			item.Vars = append(item.Vars, cargo.Var{Name: name.(string), Value: asString(value)})
		})
	}
	if value, ok := body.Get("dotenv"); ok {
		item.Dotenv = value.(bool)
	}
	if value, ok := body.Get("host"); ok {
		item.Host = value.(bool)
	}
	return item
}
