package cargo

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// ConfigError is an invalid config, or files of main that the config cannot take: the CLI exits 2 on it.
type ConfigError struct{ Message string }

func (e ConfigError) Error() string { return e.Message }

// Files gives the files of main a name stands for: itself when main has it, or the sorted files a glob matches, dotfiles
// included. .git and the worktrees of bay never match.
func Files(main, name string) ([]string, error) {
	if !IsGlob(name) {
		return plain(main, name)
	}
	// io/fs takes clean paths only, so a glob is cleaned first: ./a/*.env matches as a/*.env.
	matches, err := doublestar.Glob(os.DirFS(main), CleanPath(name), doublestar.WithFilesOnly(), doublestar.WithNoFollow())
	if err != nil {
		return nil, ConfigError{Message: name + ": " + err.Error()}
	}
	var found []string
	for _, m := range matches {
		// WithNoFollow keeps a symlink as a match, so check what it points to, as File.file? does.
		if info, err := os.Stat(filepath.Join(main, m)); err != nil || !info.Mode().IsRegular() {
			continue
		}
		m = CleanPath(m)
		if strings.HasPrefix(m, ".worktrees/") || slices.Contains(strings.Split(m, "/"), ".git") {
			continue
		}
		found = append(found, m)
	}
	slices.Sort(found)
	for _, m := range found {
		if override.MatchString(m) {
			return nil, ConfigError{Message: name + " matches " + m + ", the Compose override that bay writes"}
		}
	}
	return found, nil
}

func plain(main, name string) ([]string, error) {
	full := filepath.Join(main, name)
	if info, err := os.Stat(full); err == nil && info.IsDir() {
		return nil, ConfigError{Message: name + " is a directory in main. Name its files, such as " + name + "/**/*"}
	}
	if _, err := os.Lstat(full); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return []string{name}, nil
}

// Source gives the path a file is read from: the first of dirs that holds it as a regular file, or "" when none does.
// A directory there is a config error, since bay reads one file.
func Source(name string, dirs ...string) (string, error) {
	for _, dir := range dirs {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		switch {
		case err != nil:
		case info.IsDir():
			return "", ConfigError{Message: name + " is a directory. Name one file"}
		case info.Mode().IsRegular():
			return path, nil
		}
	}
	return "", nil
}

// Placement gives what bay does with one file of mode share or copy, and why when it is not the mode: the worktree keeps
// a file it has (there), and copy needs a file behind a symlink of main (target).
func Placement(mode string, there, target bool) (verb, reason string) {
	switch {
	case there:
		return "keep", "already in the worktree"
	case mode == "copy" && !target:
		return "skip", "a broken symlink in main"
	}
	return mode, ""
}
