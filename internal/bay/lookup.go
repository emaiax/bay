package bay

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/emaiax/bay/internal/git"
)

// The worktrees as bay switch, the completions and the debug file read them

// AllDocks gives main and the docked worktrees, and with undocked the worktrees with no state file
func (repo Repo) AllDocks(ctx context.Context, undocked bool) ([]Dock, []git.Worktree, error) {
	listing, err := repo.List(ctx)
	if err != nil {
		return nil, nil, err
	}

	var worktrees []git.Worktree
	if undocked {
		worktrees = listing.Undocked
	}

	return append([]Dock{listing.Main}, listing.Docked...), worktrees, nil
}

// FindWorktree gives the path of the worktree arg names as every command finds one, or else of the undocked worktree
// of that branch, which only bay switch has a use for
func (repo Repo) FindWorktree(ctx context.Context, arg, cwd string) (string, error) {
	dock, err := repo.Find(ctx, arg, cwd)
	if ambiguous := (AmbiguousError{}); errors.As(err, &ambiguous) {
		return "", ambiguous
	}
	if err == nil {
		return dock.Path, nil
	}

	// Find took an empty arg as the worktree of cwd already. A listing that fails keeps the error of Find
	if arg != "" {
		if worktree, found, _ := repo.Undocked(ctx, arg, cwd); found {
			return worktree.Path, nil
		}
	}

	return "", Error{Message: err.Error()}
}

// CurrentWorktree gives the real path of the worktree of dir, or "" outside one. git runs with env, as KEY=value
func CurrentWorktree(ctx context.Context, dir string, env []string) string {
	return git.Current(ctx, dir, env)
}

// WorktreeRoot gives the root of the worktree of dir, or dir itself outside one. git runs with env, as KEY=value
func WorktreeRoot(ctx context.Context, dir string, env []string) string {
	if root, ok := git.Toplevel(ctx, dir, env); ok {
		return root
	}

	return dir
}

// Raw gives the state file as it is on disk, without its last newline
func (stateFile StateFile) Raw() (string, error) {
	data, err := os.ReadFile(stateFile.Path)

	return strings.TrimRight(string(data), "\n"), err
}

// ReleasedTarget gives the released worktree arg names for bay undock --remove-worktree. A branch that is also a slot
// in use is ambiguous, which Find says since the released worktree has no dock
func (repo Repo) ReleasedTarget(ctx context.Context, arg, cwd string) (Dock, bool, error) {
	dock, found, err := repo.Released(ctx, arg)
	if err != nil || !found {
		return Dock{}, false, err
	}

	if IsSlot(arg) {
		if _, err := repo.Find(ctx, arg, cwd); errors.As(err, new(AmbiguousError)) {
			return Dock{}, false, err
		}
	}

	return dock, true, nil
}
