package bay

import (
	"context"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/emaiax/bay/internal/bay/cargo"
)

// Each file of the cargo, linked or copied into the dock, and the hash of a copy

// Bring links (share) or copies (copy) file into the dock, and gives the hash of a copy, or "" for a link: bay
// undock reads the target of a link
func (loaded Cargo) Bring(file File) (string, error) {
	target := filepath.Join(loaded.Dock.Path, file.Name)
	if err := os.MkdirAll(filepath.Dir(target), 0o777); err != nil {
		return "", err
	}

	if file.Verb == "share" {
		return "", os.Symlink(file.From, target)
	}

	if err := copyFile(file.From, target); err != nil {
		return "", err
	}

	if file.Verb != "copy" {
		return "", nil
	}

	hash, err := cargo.Hash(target)
	if err != nil {
		return "", Errorf("hash of the copy %s: %v. Run bay reset once it reads", file.Name, err)
	}

	return hash, nil
}

// FromDock says file comes from the dock itself, as a pair reads its source there, and not from main
func (loaded Cargo) FromDock(file File) bool {
	return strings.HasPrefix(file.From, loaded.SourcePath()+string(filepath.Separator))
}

// RecordBrought writes and gives the hashes of copied, and of the copies the dock or reset had that are still regular
// files, for bay undock to tell a copy the user changed. With no state file it writes and gives nothing
func (loaded Cargo) RecordBrought(ctx context.Context, copied map[string]string, reset *Dock) (map[string]string, error) {
	stateFile, err := StateFileOf(ctx, loaded.Dock.Worktree)
	if err != nil {
		return nil, err
	}

	data, err := stateFile.Read()
	if err != nil || data == nil {
		return nil, err
	}

	before := loaded.Dock.Brought
	if before == nil && reset != nil {
		before = reset.Brought
	}

	brought := map[string]string{}
	for name, hash := range before {
		if info, err := os.Lstat(filepath.Join(loaded.Dock.Path, name)); err == nil && info.Mode().IsRegular() {
			brought[name] = hash
		}
	}
	maps.Copy(brought, copied)
	data.Brought = brought

	if err := stateFile.Write(*data); err != nil {
		return brought, Errorf("write the hashes of the copies into %s: %v. bay undock compares them with main instead",
			stateFile.Path, err)
	}

	return brought, nil
}

// copyFile copies a file with its mode and times, as FileUtils.cp with preserve does
func copyFile(from, into string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close() //nolint:errcheck // a read-only file

	info, err := source.Stat()
	if err != nil {
		return err
	}

	copied, err := os.OpenFile(into, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(copied, source); err != nil {
		copied.Close() //nolint:errcheck // the copy error is the one to report
		return err
	}
	if err := copied.Close(); err != nil {
		return err
	}
	if err := os.Chmod(into, info.Mode().Perm()); err != nil {
		return err
	}

	return os.Chtimes(into, info.ModTime(), info.ModTime())
}
