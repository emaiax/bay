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

	"github.com/emaiax/bay/internal/bay/cargo"
)

// schema/v1/config.json must accept what bay accepts and reject what it rejects, except for the rules across values
// and the cases of docs/spec/config.md where the two differ.

const root = "../../.."

func compileSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	schema, err := jsonschema.NewCompiler().Compile(filepath.Join(root, "schema/v1/config.json"))
	if err != nil {
		t.Fatalf("schema/v1/config.json is not a valid JSON Schema: %v", err)
	}
	return schema
}

// plain turns a parsed config into the values a JSON Schema validator reads.
func plain(value any) any {
	switch typed := value.(type) {
	case *Map:
		plainMap := map[string]any{}
		typed.Each(func(key, val any) { plainMap[asString(key)] = plain(val) })
		return plainMap
	case []any:
		list := make([]any, len(typed))
		for i, element := range typed {
			list[i] = plain(element)
		}
		return list
	case *big.Int:
		return json.Number(typed.String())
	}
	return value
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
		for _, match := range yamlBlock.FindAllStringSubmatch(string(data), -1) {
			if regexp.MustCompile(`(?m)^version: 1$`).MatchString(match[1]) {
				list = append(list, example{doc, match[1]})
			}
		}
	}
	for _, file := range []string{".bay.yaml", "scenario/orbit/.bay.yaml"} {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		list = append(list, example{file, string(data)})
	}
	return list
}

func TestContractFindsTheExamplesOfTheDocs(t *testing.T) {
	counts := map[string]int{}
	for _, example := range examples(t) {
		counts[example.doc]++
	}
	want := map[string]int{"README.md": 1, "docs/spec/examples.md": 2, ".bay.yaml": 1, "scenario/orbit/.bay.yaml": 1}
	if !maps.Equal(counts, want) {
		t.Errorf("examples by doc = %v, want %v", counts, want)
	}
}

func TestContractAcceptsEveryExample(t *testing.T) {
	schema := compileSchema(t)
	for i, example := range examples(t) {
		t.Run(example.doc, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".bay.yaml")
			if err := os.WriteFile(path, []byte(example.yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			data, err := parse(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(plain(data)); err != nil {
				t.Errorf("example %d of %s fails the schema: %v", i+1, example.doc, err)
			}
			if _, err := Load(path); err != nil {
				t.Errorf("example %d of %s fails config.Load: %v", i+1, example.doc, err)
			}
		})
	}
}

// TestContractAgreesWithLoad checks every schema-* fixture: the schema accepts it exactly when its golden is ok.
func TestContractAgreesWithLoad(t *testing.T) {
	schema := compileSchema(t)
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
			if schemaAccepts := schema.Validate(data) == nil; schemaAccepts != loadAccepts {
				t.Errorf("schema accepts = %v, golden accepts = %v", schemaAccepts, loadAccepts)
			}
		})
	}
}

// Each case of docs/spec/config.md where the schema and bay differ, with what each one says.
func TestContractDiffersWhereTheSpecSays(t *testing.T) {
	schema := compileSchema(t)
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
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			body := test.yaml
			if !strings.HasPrefix(body, "version:") {
				body = "version: 1\nproject: shop\n" + body
			}
			path := filepath.Join(t.TempDir(), ".bay.yaml")
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			data, err := parse(path)
			if err != nil {
				t.Fatal(err)
			}
			_, loadErr := Load(path)
			if got := [2]bool{schema.Validate(plain(data)) == nil, loadErr == nil}; got != [2]bool{test.schema, test.bay} {
				t.Errorf("schema accepts, bay accepts = %v, want %v", got, [2]bool{test.schema, test.bay})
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
	dig := func(value any, keys ...string) any {
		for _, key := range keys {
			value = value.(map[string]any)[key]
		}
		return value
	}
	for _, kind := range cargo.Kinds() {
		item := dig(raw, "properties", "cargo", "properties", kind.List, "additionalProperties", "properties")
		for _, enum := range []any{dig(item, "mode", "enum"), dig(item, "ask", "items", "enum")} {
			var got []string
			for _, mode := range enum.([]any) {
				got = append(got, mode.(string))
			}
			slices.Sort(got)
			want := slices.Sorted(slices.Values(kind.Modes))
			if !slices.Equal(got, want) {
				t.Errorf("%s: schema modes %v, want %v", kind.List, got, want)
			}
		}
	}
}

// The keys of before and after, the enums of engine, verbosity and offset, and the patterns of the project and of a
// var name are the lists validate.go checks, so a change on one side alone fails here
func TestContractListsTheKeysAndPatterns(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(root, "schema/v1/config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	dig := func(value any, keys ...string) any {
		for _, key := range keys {
			value = value.(map[string]any)[key]
		}
		return value
	}
	texts := func(list any) []string {
		var got []string
		for _, value := range list.([]any) {
			got = append(got, value.(string))
		}
		return slices.Sorted(slices.Values(got))
	}
	sorted := func(list []string) []string { return slices.Sorted(slices.Values(list)) }

	for _, kind := range cargo.Kinds() {
		item := dig(raw, "properties", "cargo", "properties", kind.List, "additionalProperties", "properties")
		want := sorted(append(slices.Clone(kind.Modes), cargo.Events...))
		for _, hooks := range []string{"before", "after"} {
			if got := texts(dig(item, hooks, "propertyNames", "enum")); !slices.Equal(got, want) {
				t.Errorf("%s.%s: schema keys %v, want %v", kind.List, hooks, got, want)
			}
		}
	}

	for name, test := range map[string]struct {
		path []string
		want []string
	}{
		"engine":    {[]string{"properties", "engine", "enum"}, engines},
		"verbosity": {[]string{"properties", "verbosity", "enum"}, verbosities},
		"offset":    {[]string{"properties", "ports", "properties", "offset", "enum"}, offsets},
	} {
		if got := texts(dig(raw, test.path...)); !slices.Equal(got, sorted(test.want)) {
			t.Errorf("%s: schema enum %v, want %v", name, got, sorted(test.want))
		}
	}

	for name, test := range map[string]struct {
		path []string
		want string
	}{
		"project": {[]string{"properties", "project", "pattern"}, projectName.String()},
		"vars": {[]string{"properties", "cargo", "properties", "files", "additionalProperties", "properties", "vars",
			"propertyNames", "pattern"}, varName.String()},
	} {
		if got := dig(raw, test.path...); got != test.want {
			t.Errorf("%s: schema pattern %v, want %s", name, got, test.want)
		}
	}
}
