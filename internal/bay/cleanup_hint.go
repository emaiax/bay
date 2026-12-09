package bay

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/emaiax/bay/internal/bay/config"
)

// The lines Failed.Hint adds after the error
const (
	keptHint     = "The worktree stays for diagnosis."
	releasedHint = "The stack is gone and the worktree stays."
)

// Failed is what bay dock, bay run or bay reset had done when it failed: the cargo of the dock once loaded, the
// branch, whether it adopted a worktree, the dock bay reset rebuilds, and whether bay reset removed its state file
type Failed struct {
	Cargo    Cargo
	Branch   string
	Adopt    bool
	Reset    *Dock
	Released bool
}

// Hint adds to err, once and keeping its type, the command that cleans up the worktree bay kept for diagnosis, or
// the bay dock that makes the stack again after bay reset removed the state file. Any other err stays as it is
func (failed Failed) Hint(ctx context.Context, err error) error {
	if strings.Contains(err.Error(), keptHint) {
		return err
	}

	var message string
	switch {
	case failed.kept(ctx):
		undock := "bay undock " + failed.Branch + " --remove-worktree --force"
		if failed.Adopt {
			undock = "bay undock " + failed.Branch
		}
		message = err.Error() + "\n" + keptHint + " Run " + undock
	case failed.Reset != nil && failed.Released:
		message = err.Error() + "\n" + releasedHint + " Run bay dock " + failed.Branch
		// bay dock adopts a worktree by the branch it has checked out
		if failed.Reset.IsDetached(ctx) {
			message = err.Error() + "\n" + releasedHint + " Run git switch <branch> in " + failed.Reset.Path +
				", then bay dock <branch>"
		}
	default:
		return err
	}

	if _, ok := errors.AsType[config.Error](err); ok {
		return config.Error{Message: message}
	}

	return Error{Message: message}
}

// kept says whether the worktree exists, and for an adopted one, whether bay wrote its state file
func (failed Failed) kept(ctx context.Context) bool {
	path := failed.Cargo.Dock.Path
	if failed.Cargo.Hangar == nil || path == "" {
		return false
	}

	if _, err := os.Stat(path); err != nil {
		return false
	}

	// bay reset keeps the worktree until it removed the state file
	if !failed.Adopt || failed.Reset != nil && !failed.Released {
		return failed.Reset == nil
	}

	stateFile, err := StateFileOf(ctx, failed.Cargo.Hangar.Repo.In(path))
	if err != nil {
		return false
	}

	data, err := stateFile.Read()

	return err == nil && data != nil
}

// InPreview runs inner with a temporary directory, the preview of the files of the ref under --dry-run, and
// removes the directory after
func InPreview(inner func(dir string) error) error {
	dir, err := os.MkdirTemp("", "bay-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // a temporary directory the system cleans anyway

	return inner(dir)
}
