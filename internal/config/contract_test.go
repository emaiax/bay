package config

import (
	"encoding/json"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/emaiax/bay/internal/cargo"
)

// schema/v1/config.json must accept what bay accepts and reject what it rejects, except for the rules across values
// and the cases of docs/spec/config.md where the two differ.

const root = "../.."

func compileSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	s, err := jsonschema.NewCompiler().Compile(filepath.Join(root, "schema/v1/config.json"))
	if err != nil {
		t.Fatalf("schema/v1/config.json is not a valid JSON Schema: %v", err)
	}
	return s
}

// plain turns a parsed config into the values a JSON Schema validator reads.
func plain(v any) any {
	switch x := v.(type) {
	case *Map:
		m := map[string]any{}
		x.Each(func(k, val any) { m[toS(k)] = plain(val) })
		return m
	case []any:
		list := make([]any, len(x))
		for i, e := range x {
			list[i] = plain(e)
		}
		return list
	case *big.Int:
		return json.Number(x.String())
	}
	return v
}

type example struct {
	doc  string
	yaml string
}

var yamlBlock = regexp.MustCompile("(?ms)^```yaml\n(.*?)^```")

// examples are every YAML block of the docs that is a whole config, plus the configs of this repo and of orbit.
func examples(t *testing.T) []example {
	t.Helper()
	var list []example
	for _, doc := range []string{"README.md", "docs/spec/examples.md"} {
		data, err := os.ReadFile(filepath.Join(root, doc))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range yamlBlock.FindAllStringSubmatch(string(data), -1) {
			if regexp.MustCompile(`(?m)^version: 1$`).MatchString(m[1]) {
				list = append(list, example{doc, m[1]})
			}
		}
	}
	for _, f := range []string{".bay.yaml", "scenario/orbit/.bay.yaml"} {
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		list = append(list, example{f, string(data)})
	}
	return list
}

func TestContractFindsTheExamplesOfTheDocs(t *testing.T) {
	counts := map[string]int{}
	for _, e := range examples(t) {
		counts[e.doc]++
	}
	want := map[string]int{"README.md": 1, "docs/spec/examples.md": 2, ".bay.yaml": 1, "scenario/orbit/.bay.yaml": 1}
	if !maps.Equal(counts, want) {
		t.Errorf("examples by doc = %v, want %v", counts, want)
	}
}

func TestContractAcceptsEveryExample(t *testing.T) {
	s := compileSchema(t)
	for i, e := range examples(t) {
		t.Run(e.doc, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".bay.yaml")
			if err := os.WriteFile(path, []byte(e.yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			data, err := Parse(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Validate(plain(data)); err != nil {
				t.Errorf("example %d of %s fails the schema: %v", i+1, e.doc, err)
			}
			if _, err := Load(path); err != nil {
				t.Errorf("example %d of %s fails config.Load: %v", i+1, e.doc, err)
			}
		})
	}
}

// TestContractAgreesWithLoad checks every schema-* fixture: the schema accepts it exactly when its golden is ok.
func TestContractAgreesWithLoad(t *testing.T) {
	s := compileSchema(t)
	goldens, _ := filepath.Glob("testdata/load/schema-*.golden")
	if len(goldens) == 0 {
		t.Fatal("no schema-* fixtures in testdata/load")
	}
	for _, golden := range goldens {
		name := strings.TrimSuffix(filepath.Base(golden), ".golden")
		t.Run(name, func(t *testing.T) {
			want, _ := os.ReadFile(golden)
			body, err := os.ReadFile(strings.TrimSuffix(golden, ".golden") + ".json")
			if err != nil {
				t.Fatal(err)
			}
			data, err := jsonschema.UnmarshalJSON(strings.NewReader(string(body)))
			if err != nil {
				t.Fatal(err)
			}
			loadAccepts := strings.HasPrefix(string(want), "ok\n")
			if schemaAccepts := s.Validate(data) == nil; schemaAccepts != loadAccepts {
				t.Errorf("schema accepts = %v, golden accepts = %v", schemaAccepts, loadAccepts)
			}
		})
	}
}

// Each case of docs/spec/config.md where the schema and bay differ, with what each one says.
func TestContractDiffersWhereTheSpecSays(t *testing.T) {
	s := compileSchema(t)
	cases := []struct {
		name        string
		yaml        string
		schema, bay bool
	}{
		{"a .. segment that stays inside the repo", "cargo:\n  files:\n    a/../b: {name: a/../b, mode: copy}\n", false, true},
		{"an id that is no valid name when the entry sets none", "cargo:\n  services:\n    \"db*\": {mode: fresh}\n", true, false},
		{"version 1.0", "version: 1.0\nproject: shop\n", true, false},
		{"two pairs with one target", "cargo:\n  files:\n    a: {names: [{source: a, target: x}, {source: b, target: x}], mode: copy}\n",
			true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.yaml
			if !strings.HasPrefix(body, "version:") {
				body = "version: 1\nproject: shop\n" + body
			}
			path := filepath.Join(t.TempDir(), ".bay.yaml")
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			data, err := Parse(path)
			if err != nil {
				t.Fatal(err)
			}
			_, loadErr := Load(path)
			if got := [2]bool{s.Validate(plain(data)) == nil, loadErr == nil}; got != [2]bool{tc.schema, tc.bay} {
				t.Errorf("schema accepts, bay accepts = %v, want %v", got, [2]bool{tc.schema, tc.bay})
			}
		})
	}
}

// The schema lists, for each list of cargo, the modes bay accepts, in mode and in ask.
func TestContractListsTheModesOfEachCargo(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(root, "schema/v1/config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	dig := func(v any, keys ...string) any {
		for _, k := range keys {
			v = v.(map[string]any)[k]
		}
		return v
	}
	for _, kind := range cargo.Kinds() {
		item := dig(raw, "properties", "cargo", "properties", kind.List, "additionalProperties", "properties")
		for _, enum := range []any{dig(item, "mode", "enum"), dig(item, "ask", "items", "enum")} {
			var got []string
			for _, m := range enum.([]any) {
				got = append(got, m.(string))
			}
			slices.Sort(got)
			want := slices.Sorted(slices.Values(kind.Modes))
			if !slices.Equal(got, want) {
				t.Errorf("%s: schema modes %v, want %v", kind.List, got, want)
			}
		}
	}
}
