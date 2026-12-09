package parser

import (
	"os"
	"path/filepath"
	"strings"
)

// FileNames are the Compose files Compose picks without -f, in the order it tries them.
var FileNames = []string{"compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml"}

// Files is the Compose file of a worktree and the override bay writes next to it.
type Files struct{ Dir string }

// File gives the name of the Compose file of the worktree, or "".
func (files Files) File() string {
	for _, name := range FileNames {
		if info, err := os.Stat(filepath.Join(files.Dir, name)); err == nil && info.Mode().IsRegular() {
			return name
		}
	}
	return ""
}

// Override gives the name of the override, compose.override.yaml for compose.yaml, or "" with no Compose file.
func (files Files) Override() string {
	file := files.File()
	if file == "" {
		return ""
	}
	ext := filepath.Ext(file)
	return strings.TrimSuffix(file, ext) + ".override" + ext
}
