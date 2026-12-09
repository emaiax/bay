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
func dump(c Config) any {
	var base any
	if c.Base != "" {
		base = c.Base
	}
	pairs := func(hooks []string, cmds [][]string) []any {
		list := []any{}
		for i, h := range hooks {
			list = append(list, []any{h, cmds[i]})
		}
		return list
	}
	items := []any{}
	for _, i := range c.Cargo {
		var ask any
		if i.Ask != nil {
			ask = i.Ask
		}
		var bm, am []string
		var bc, ac [][]string
		for _, h := range i.Before {
			bm, bc = append(bm, h.On), append(bc, h.Commands)
		}
		for _, h := range i.After {
			am, ac = append(am, h.On), append(ac, h.Commands)
		}
		vars := []any{}
		for _, v := range i.Vars {
			vars = append(vars, []any{v.Name, v.Value})
		}
		item := map[string]any{"list": i.Kind.List, "id": i.ID, "names": i.Names, "mode": i.Mode, "ask": ask,
			"before": pairs(bm, bc), "after": pairs(am, ac), "vars": vars, "dotenv": i.Dotenv}
		// Only an item with a pair holds sources, so the other goldens stay as they are.
		if !slices.Equal(i.Sources, i.Names) {
			item["sources"] = i.Sources
		}
		// Only an item that moves hosts holds host, for the same reason.
		if i.Host {
			item["host"] = true
		}
		items = append(items, item)
	}
	out := map[string]any{"version": c.Version, "project": c.Project, "base": base, "engine": c.Engine,
		"verbosity": c.Verbosity, "port_offset": c.PortOffset, "port_step": c.PortStep, "cargo": items}
	// Only a config that turns the wait off holds it, so the other goldens stay as they are.
	if !c.ContainersWait {
		out["containers_wait"] = false
	}
	// Through JSON, so both sides hold the same types.
	data, _ := json.Marshal(out)
	var v any
	_ = json.Unmarshal(data, &v)
	return v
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
			if json, _ := filepath.Glob(filepath.Join("testdata/load", name+".json")); len(json) > 0 {
				fixture = json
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
			c, err := Load(path)
			if *update {
				writeGolden(t, golden, path, c, err)
				return
			}
			switch kind {
			case "ok":
				if err != nil {
					t.Fatalf("want a config, got %v", err)
				}
				var w any
				if err := json.Unmarshal([]byte(expected), &w); err != nil {
					t.Fatal(err)
				}
				if got := dump(c); !reflect.DeepEqual(got, w) {
					t.Errorf("config differs\n got: %v\nwant: %v", got, w)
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
func writeGolden(t *testing.T, golden, path string, c Config, err error) {
	t.Helper()
	body := "ok\n"
	if err != nil {
		body = "error\n" + strings.ReplaceAll(err.Error(), path, "<path>") + "\n"
	} else {
		data, jerr := json.Marshal(dump(c))
		if jerr != nil {
			t.Fatal(jerr)
		}
		old, _ := os.ReadFile(golden)
		if _, want, _ := strings.Cut(string(old), "\n"); strings.HasPrefix(string(old), "ok\n") {
			var w any
			if json.Unmarshal([]byte(want), &w) == nil && reflect.DeepEqual(dump(c), w) {
				return
			}
		}
		body += string(data) + "\n"
	}
	if err := os.WriteFile(golden, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
