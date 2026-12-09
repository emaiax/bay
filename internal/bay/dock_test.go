package bay

import (
	"testing"

	"github.com/emaiax/bay/internal/git"
)

// A dock names itself in the sources of others by the branch bay dock created, and a detached HEAD has no branch
// checked out, even though Branch keeps the one of the state file
func TestDockBranches(t *testing.T) {
	cases := []struct {
		name              string
		dock              Dock
		recorded, checked string
	}{
		{"on its branch", Dock{Worktree: git.Worktree{Branch: "feat/x"}, Created: "feat/x", Owns: &Owns{}}, "feat/x", "feat/x"},
		{"on another branch", Dock{Worktree: git.Worktree{Branch: "feat/y"}, Created: "feat/x", Owns: &Owns{}}, "feat/x", "feat/y"},
		{"detached", Dock{Worktree: git.Worktree{Branch: "feat/x", Commit: "abc1234ff", Detached: true}, Created: "feat/x",
			Owns: &Owns{}}, "feat/x", ""},
		{"adopted, no record of the branch", Dock{Worktree: git.Worktree{Branch: "feat/z"}}, "feat/z", "feat/z"},
	}
	for _, test := range cases {
		if got := test.dock.RecordedBranch(); got != test.recorded {
			t.Errorf("%s: RecordedBranch = %q, want %q", test.name, got, test.recorded)
		}
		if got := test.dock.CheckedOut(); got != test.checked {
			t.Errorf("%s: CheckedOut = %q, want %q", test.name, got, test.checked)
		}
	}
}
