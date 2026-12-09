package bay

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Each file of the cargo, linked or copied into the dock, and the hash of a copy

// Bring links (share) or copies (copy) file into the dock, and gives the hash of a copy, or "" for a link: bay
// undock reads the target of a link
func (loaded Cargo) Bring(file File) (string, error) {
	var hash string
	var hashErr error
	err := inWorktree(loaded.Dock.Path, file.Name, func(root *os.Root) error {
		if err := root.MkdirAll(filepath.Dir(file.Name), 0o777); err != nil {
			return err
		}

		if file.Verb == "share" {
			return root.Symlink(file.From, file.Name)
		}

		if err := copyFile(root, file.From, file.Name); err != nil {
			return err
		}

		// Through the same root: the hash reads the copy, never a file a link swapped in out of the worktree
		if file.Verb == "copy" {
			hash, hashErr = hashIn(root, file.Name)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	if hashErr != nil {
		return "", Errorf("hash of the copy %s: %v. Run bay reset once it reads", file.Name, hashErr)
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
		err := inWorktree(loaded.Dock.Path, name, func(root *os.Root) error {
			info, err := root.Lstat(name)
			// A copy that is gone, or whose directory became a file, has no hash to keep. A path that escapes fails
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
				return nil
			}
			if err == nil && info.Mode().IsRegular() {
				brought[name] = hash
			}

			return err
		})
		if err != nil {
			return nil, err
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

// copyFile copies a file into root with its mode and times, as FileUtils.cp with preserve does. It makes a new file:
// cargo.Placement keeps a file the worktree has
func copyFile(root *os.Root, from, into string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close() //nolint:errcheck // a read-only file

	info, err := source.Stat()
	if err != nil {
		return err
	}

	copied, err := root.OpenFile(into, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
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
	if err := root.Chmod(into, info.Mode().Perm()); err != nil {
		return err
	}

	return root.Chtimes(into, info.ModTime(), info.ModTime())
}
