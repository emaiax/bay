package config

import (
	"os"
	"path/filepath"
	"strings"
)

// Locate finds the config of the repo whose main worktree is root: .bay.yaml, .bay.json, then the one in home named
// after the directory of root.
func Locate(root, home string) (string, error) {
	candidates := []string{filepath.Join(root, ".bay.yaml"), filepath.Join(root, ".bay.json")}
	// With no home, the last one would be a path under the current directory.
	if home != "" {
		candidates = append(candidates, GlobalPath(root, home))
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, nil
		}
	}
	return "", Error{Message: "no config found. Looked for:\n  " + strings.Join(candidates, "\n  ") +
		"\nRun bay init to write a draft from docker compose config"}
}

// GlobalPath is the config of the repo of main root kept out of it, under home.
func GlobalPath(root, home string) string {
	return filepath.Join(home, ".config", "bay", filepath.Base(root)+".yaml")
}

// For locates and loads the config of the repo whose main worktree is root.
func For(root, home string) (Config, error) {
	path, err := Locate(root, home)
	if err != nil {
		return Config{}, err
	}
	return Load(path)
}
