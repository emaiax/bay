package config

import "testing"

func FuzzParseYAML(fuzz *testing.F) {
	fuzz.Add([]byte("version: 1\n"))
	fuzz.Add([]byte("version: 1\nengine: docker\n"))
	fuzz.Add([]byte("version: 1\nfiles:\n  env:\n    name: .env\n    mode: copy\n"))
	fuzz.Add([]byte("version: 1\nbase: origin/main\n"))
	fuzz.Add([]byte("a: &x 1\nb: *x\n"))
	fuzz.Add([]byte("a: 2026-01-01\n"))
	fuzz.Add([]byte("a: 1\na: 2\n"))
	fuzz.Add([]byte(""))
	fuzz.Fuzz(func(t *testing.T, data []byte) {
		val, err := parseYAML("fuzz.yaml", data)
		if err != nil {
			return
		}
		fields, ok := val.(*Map)
		if !ok {
			return
		}
		if err := validateFile("fuzz.yaml", fields); err != nil {
			return
		}
		_ = build("fuzz.yaml", fields)
	})
}

func FuzzParseJSON(fuzz *testing.F) {
	fuzz.Add([]byte(`{"version":1}`))
	fuzz.Add([]byte(`{"version":1,"engine":"docker"}`))
	fuzz.Add([]byte(`{"a":1,"a":2}`))
	fuzz.Add([]byte(`{"version":1} trailing`))
	fuzz.Add([]byte(`[]`))
	fuzz.Add([]byte(``))
	fuzz.Fuzz(func(t *testing.T, data []byte) {
		val, err := parseJSON(data)
		if err != nil {
			return
		}
		fields, ok := val.(*Map)
		if !ok {
			return
		}
		if err := validateFile("fuzz.json", fields); err != nil {
			return
		}
		_ = build("fuzz.json", fields)
	})
}
