package config

import "testing"

func FuzzParseYAML(f *testing.F) {
	f.Add([]byte("version: 1\n"))
	f.Add([]byte("version: 1\nengine: docker\n"))
	f.Add([]byte("version: 1\nfiles:\n  env:\n    name: .env\n    mode: copy\n"))
	f.Add([]byte("version: 1\nbase: origin/main\n"))
	f.Add([]byte("a: &x 1\nb: *x\n"))
	f.Add([]byte("a: 2026-01-01\n"))
	f.Add([]byte("a: 1\na: 2\n"))
	f.Add([]byte(""))
	f.Fuzz(func(t *testing.T, data []byte) {
		val, err := parseYAML("fuzz.yaml", data)
		if err != nil {
			return
		}
		m, ok := val.(*Map)
		if !ok {
			return
		}
		if err := Validate("fuzz.yaml", m); err != nil {
			return
		}
		_ = Build("fuzz.yaml", m)
	})
}

func FuzzParseJSON(f *testing.F) {
	f.Add([]byte(`{"version":1}`))
	f.Add([]byte(`{"version":1,"engine":"docker"}`))
	f.Add([]byte(`{"a":1,"a":2}`))
	f.Add([]byte(`{"version":1} trailing`))
	f.Add([]byte(`[]`))
	f.Add([]byte(``))
	f.Fuzz(func(t *testing.T, data []byte) {
		val, err := parseJSON(data)
		if err != nil {
			return
		}
		m, ok := val.(*Map)
		if !ok {
			return
		}
		if err := Validate("fuzz.json", m); err != nil {
			return
		}
		_ = Build("fuzz.json", m)
	})
}
