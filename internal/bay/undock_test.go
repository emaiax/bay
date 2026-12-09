package bay

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/emaiax/bay/internal/git"
)

func TestKeepBranchAndForcesBranch(t *testing.T) {
	cases := []struct {
		name   string
		dock   Dock
		keep   string
		owns   bool
		forces bool
	}{
		{"no record", Dock{Worktree: git.Worktree{Branch: "x"}}, "", false, false},
		{"a branch there before", Dock{Worktree: git.Worktree{Branch: "x"}, Created: "x", Owns: &Owns{Worktree: true}},
			"it was there before bay dock", true, false},
		{"another branch than the one bay dock created",
			Dock{Worktree: git.Worktree{Branch: "y"}, Created: "x", Owns: &Owns{Worktree: true, Branch: true}},
			"bay dock created x, not it", true, false},
		{"the branch bay dock created", Dock{Worktree: git.Worktree{Branch: "x"}, Created: "x", Owns: &Owns{Branch: true}},
			"", false, true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			keep := test.dock.KeepBranch()
			if keep != test.keep || test.dock.OwnsWorktree() != test.owns {
				t.Errorf("KeepBranch = %q, OwnsWorktree = %v, want %q, %v", keep, test.dock.OwnsWorktree(), test.keep, test.owns)
			}
			if got := test.dock.ForcesBranch(false, false, keep); got != test.forces {
				t.Errorf("ForcesBranch = %v, want %v", got, test.forces)
			}
			if !test.dock.ForcesBranch(true, false, keep) || !test.dock.ForcesBranch(false, true, keep) {
				t.Error("ForcesBranch under --force or on a merged branch = false, want true")
			}
		})
	}
}

func TestCreatedLeftAndDropBranch(t *testing.T) {
	main := gitRepo(t)
	path := filepath.Join(main, ".worktrees", "x")
	gitIn(t, path, "switch", "-q", "-c", "other")
	repo := Repo{git.Repo{MainPath: main}}
	left := Dock{Worktree: git.Worktree{Path: path, Branch: "other"}, Created: "x", Owns: &Owns{Branch: true}}
	if !repo.CreatedLeft(t.Context(), left) {
		t.Error("CreatedLeft = false for the branch x the worktree left, want true")
	}
	if repo.CreatedLeft(t.Context(), Dock{Worktree: git.Worktree{Path: path, Branch: "x"}, Created: "x",
		Owns: &Owns{Branch: true}}) {
		t.Error("CreatedLeft = true for the branch checked out, want false")
	}

	gitIn(t, main, "branch", "ahead", "x")
	gitIn(t, path, "commit", "-q", "--allow-empty", "-m", "work")
	gitIn(t, main, "branch", "-f", "ahead", "other")
	said, err := repo.DropBranch(t.Context(), "ahead", false)
	if refused, ok := errors.AsType[BranchRefusedError](err); !ok || refused.Stderr == "" || said != "" {
		t.Errorf("DropBranch of an unmerged branch = %q, %v, want the refusal of git", said, err)
	}
	said, err = repo.DropBranch(t.Context(), "ahead", true)
	if err != nil || said == "" {
		t.Errorf("DropBranch -D = %q, %v, want what git said", said, err)
	}
}
