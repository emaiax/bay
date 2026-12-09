package cargo

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// Files gives the files of main a name stands for: itself when main has it, or the sorted files a glob matches, dotfiles
// included. .git and the worktrees of bay never match.
func Files(main, name string) ([]string, error) {
	if !IsGlob(name) {
		return plain(main, name)
	}
	// io/fs takes clean paths only, so a glob is cleaned first: ./a/*.env matches as a/*.env.
	matches, err := doublestar.Glob(os.DirFS(main), cleanPath(name), doublestar.WithFilesOnly(), doublestar.WithNoFollow())
	if err != nil {
		return nil, ConfigError{Message: name + ": " + err.Error()}
	}
	var found []string
	for _, match := range matches {
		// WithNoFollow keeps a symlink as a match, so check what it points to, as File.file? does.
		if info, err := os.Stat(filepath.Join(main, match)); err != nil || !info.Mode().IsRegular() {
			continue
		}
		match = cleanPath(match)
		if strings.HasPrefix(match, ".worktrees/") || slices.Contains(strings.Split(match, "/"), ".git") {
			continue
		}
		found = append(found, match)
	}
	slices.Sort(found)
	for _, match := range found {
		if override.MatchString(match) {
			return nil, ConfigError{Message: name + " matches " + match + ", the Compose override that bay writes"}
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

// Hash is the sha256 of a file, as the state file keeps it: "sha256:9f86d0...". A copy can be a dump of gigabytes, so it
// streams
func Hash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close() //nolint:errcheck // a read-only file

	return HashOf(file)
}

// HashOf is Hash of what reader holds, as a file of the worktree opened through its root
func HashOf(reader io.Reader) (string, error) {
	hasher := sha256.New()
	if _, err := io.Copy(hasher, reader); err != nil {
		return "", err
	}

	return fmt.Sprintf("sha256:%x", hasher.Sum(nil)), nil
}
