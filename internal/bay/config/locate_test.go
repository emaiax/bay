package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocate(t *testing.T) {
	cases := []struct {
		name  string
		files []string
		want  string
	}{
		{"prefers .bay.yaml in the repo root", []string{"orbit/.bay.yaml", "orbit/.bay.json", "home/.config/bay/orbit.yaml"}, "orbit/.bay.yaml"},
		{"uses .bay.json when there is no .bay.yaml", []string{"orbit/.bay.json", "home/.config/bay/orbit.yaml"}, "orbit/.bay.json"},
		{"falls back to ~/.config/bay/<repo>.yaml, named after the directory of main", []string{"home/.config/bay/orbit.yaml"}, "home/.config/bay/orbit.yaml"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range test.files {
				path := filepath.Join(dir, file)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("version: 1\nproject: orbit\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := Locate(filepath.Join(dir, "orbit"), filepath.Join(dir, "home"))
			if want := filepath.Join(dir, test.want); err != nil || got != want {
				t.Errorf("Locate = %q, %v; want %q", got, err, want)
			}
		})
	}
}

func TestLocateWithNoFile(t *testing.T) {
	dir := t.TempDir()
	root, home := filepath.Join(dir, "orbit"), filepath.Join(dir, "home")
	_, err := Locate(root, home)
	want := "no config found. Looked for:\n  " + root + "/.bay.yaml\n  " + root + "/.bay.json\n  " + home + "/.config/bay/orbit.yaml" + hint
	if configErr, ok := err.(Error); !ok || configErr.Message != want {
		t.Errorf("Locate error = %v, want config.Error %q", err, want)
	}
}

func TestConfigDir(t *testing.T) {
	if got := (Config{Path: "/home/x/.config/bay/orbit.yaml"}).Dir(); got != "/home/x/.config/bay" {
		t.Errorf("Dir = %q", got)
	}
}

func TestLocateWithNoHome(t *testing.T) {
	root := t.TempDir()
	_, err := Locate(root, "")
	want := "no config found. Looked for:\n  " + root + "/.bay.yaml\n  " + root + "/.bay.json" + hint
	if configErr, ok := err.(Error); !ok || configErr.Message != want {
		t.Errorf("Locate error = %v, want %q", err, want)
	}
}

const hint = "\nRun bay init to write a draft from docker compose config"
