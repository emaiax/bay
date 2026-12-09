package config

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// dump is the Config in the shape testdata/load/*.golden holds it.
func dump(cfg Config) any {
	var base any
	if cfg.Base != "" {
		base = cfg.Base
	}
	pairs := func(hooks []string, cmds [][]string) []any {
		list := []any{}
		for i, hook := range hooks {
			list = append(list, []any{hook, cmds[i]})
		}
		return list
	}
	items := []any{}
	for _, cargoItem := range cfg.Cargo {
		var ask any
		if cargoItem.Ask != nil {
			ask = cargoItem.Ask
		}
		var beforeOn, afterOn []string
		var beforeCommands, afterCommands [][]string
		for _, hook := range cargoItem.Before {
			beforeOn, beforeCommands = append(beforeOn, hook.On), append(beforeCommands, hook.Commands)
		}
		for _, hook := range cargoItem.After {
			afterOn, afterCommands = append(afterOn, hook.On), append(afterCommands, hook.Commands)
		}
		vars := []any{}
		for _, variable := range cargoItem.Vars {
			vars = append(vars, []any{variable.Name, variable.Value})
		}
		item := map[string]any{"list": cargoItem.Kind.List, "id": cargoItem.ID, "names": cargoItem.Names, "mode": cargoItem.Mode, "ask": ask,
			"before": pairs(beforeOn, beforeCommands), "after": pairs(afterOn, afterCommands), "vars": vars, "dotenv": cargoItem.Dotenv}
		// Only an item with a pair holds sources, so the other goldens stay as they are.
		if !slices.Equal(cargoItem.Sources, cargoItem.Names) {
			item["sources"] = cargoItem.Sources
		}
		// Only an item that moves hosts holds host, for the same reason.
		if cargoItem.Host {
			item["host"] = true
		}
		items = append(items, item)
	}
	out := map[string]any{"version": cfg.Version, "project": cfg.Project, "base": base, "engine": cfg.Engine,
		"verbosity": cfg.Verbosity, "port_offset": cfg.PortOffset, "port_step": cfg.PortStep, "cargo": items}
	// Only a config that turns the wait off holds it, so the other goldens stay as they are.
	if !cfg.ContainersWait {
		out["containers_wait"] = false
	}
	// Through JSON, so both sides hold the same types.
	data, _ := json.Marshal(out)
	var decoded any
	_ = json.Unmarshal(data, &decoded)
	return decoded
}

var update = flag.Bool("update", false, "write each golden that differs from what bay gives")

// TestLoad runs config.Load on every fixture of testdata/load and compares it with the golden of the same file.
// With -update, it writes the golden instead; testdata/load/README.md says when.
func TestLoad(t *testing.T) {
	goldens, err := filepath.Glob("testdata/load/*.golden")
	if err != nil || len(goldens) == 0 {
		t.Fatalf("no fixtures in testdata/load: %v", err)
	}
	for _, golden := range goldens {
		name := strings.TrimSuffix(filepath.Base(golden), ".golden")
		t.Run(name, func(t *testing.T) {
			fixture, _ := filepath.Glob(filepath.Join("testdata/load", name+".y*ml"))
			if jsonFixtures, _ := filepath.Glob(filepath.Join("testdata/load", name+".json")); len(jsonFixtures) > 0 {
				fixture = jsonFixtures
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			// Load reads .bay.yaml or .bay.json, so the fixture goes there.
			path := filepath.Join(t.TempDir(), ".bay"+filepath.Ext(fixture[0]))
			body, err := os.ReadFile(fixture[0])
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, body, 0o644); err != nil {
				t.Fatal(err)
			}
			kind, expected, _ := strings.Cut(string(want), "\n")
			cfg, err := Load(path)
			if *update {
				writeGolden(t, golden, path, cfg, err)
				return
			}
			switch kind {
			case "ok":
				if err != nil {
					t.Fatalf("want a config, got %v", err)
				}
				var golden any
				if err := json.Unmarshal([]byte(expected), &golden); err != nil {
					t.Fatal(err)
				}
				if got := dump(cfg); !reflect.DeepEqual(got, golden) {
					t.Errorf("config differs\n got: %v\nwant: %v", got, golden)
				}
			case "error":
				var got string
				if err != nil {
					got = strings.ReplaceAll(err.Error(), path, "<path>") + "\n"
				}
				if _, isConfig := err.(Error); !isConfig || got != expected {
					t.Errorf("error differs\n got: %q\nwant: %q", got, expected)
				}
			default:
				t.Fatalf("golden %s starts with %q, want ok or error", golden, kind)
			}
		})
	}
}

// writeGolden writes what Load gave, in the format TestLoad reads, unless the golden already says the same.
func writeGolden(t *testing.T, golden, path string, cfg Config, err error) {
	t.Helper()
	body := "ok\n"
	if err != nil {
		body = "error\n" + strings.ReplaceAll(err.Error(), path, "<path>") + "\n"
	} else {
		data, jerr := json.Marshal(dump(cfg))
		if jerr != nil {
			t.Fatal(jerr)
		}
		old, _ := os.ReadFile(golden)
		if _, want, _ := strings.Cut(string(old), "\n"); strings.HasPrefix(string(old), "ok\n") {
			var golden any
			if json.Unmarshal([]byte(want), &golden) == nil && reflect.DeepEqual(dump(cfg), golden) {
				return
			}
		}
		body += string(data) + "\n"
	}
	if err := os.WriteFile(golden, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
