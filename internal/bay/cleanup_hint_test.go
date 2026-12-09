package bay

import (
	"errors"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/git"
)

// A failed bay dock, bay run or bay reset names the command that cleans up what it left, once, and keeps the type
// of its error
func TestFailedHint(t *testing.T) {
	main := gitRepo(t)
	path := filepath.Join(main, ".worktrees", "x")
	hangar := &Hangar{Repo: Repo{git.Repo{MainPath: main}}}
	dock := Dock{Worktree: git.Worktree{Path: path, Branch: "x"}, Slot: 1}
	loaded := hangar.Load(dock)
	adopted := filepath.Join(main, ".worktrees", "adopted")
	gitIn(t, main, "worktree", "add", "-q", "-b", "adopted", adopted)
	stateFile, err := StateFileOf(t.Context(), git.In(adopted))
	if err != nil {
		t.Fatal(err)
	}
	if err := stateFile.Write(Record{Slot: 2}); err != nil {
		t.Fatal(err)
	}
	detached := filepath.Join(main, ".worktrees", "detached")
	gitIn(t, main, "worktree", "add", "-q", "--detach", detached)
	boom := errors.New("boom")

	cases := []struct {
		name   string
		failed Failed
		err    error
		want   string
	}{
		{"a worktree bay made", Failed{Cargo: loaded, Branch: "x"}, boom,
			"boom\nThe worktree stays for diagnosis. Run bay undock x --remove-worktree --force"},
		{"an adopted worktree with no state file", Failed{Cargo: loaded, Branch: "x", Adopt: true}, boom, "boom"},
		{"an adopted worktree with its state file",
			Failed{Cargo: hangar.Load(Dock{Worktree: git.Worktree{Path: adopted}}), Branch: "adopted", Adopt: true}, boom,
			"boom\nThe worktree stays for diagnosis. Run bay undock adopted"},
		{"a reset before it removed the state file", Failed{Cargo: loaded, Branch: "x", Reset: &dock}, boom, "boom"},
		{"a reset after it removed the state file", Failed{Branch: "x", Reset: &dock, Released: true}, boom,
			"boom\nThe stack is gone and the worktree stays. Run bay dock x"},
		{"a reset of a detached worktree", Failed{Branch: "x", Reset: &Dock{Worktree: git.Worktree{Path: detached}},
			Released: true}, boom,
			"boom\nThe stack is gone and the worktree stays. Run git switch <branch> in " + detached +
				", then bay dock <branch>"},
		{"no cargo yet", Failed{Branch: "x"}, boom, "boom"},
		{"a worktree that is gone", Failed{Cargo: hangar.Load(Dock{Worktree: git.Worktree{Path: filepath.Join(main, "gone")}}),
			Branch: "gone"}, boom, "boom"},
		{"an error with the hint already", Failed{Cargo: loaded, Branch: "x"},
			errors.New("boom\nThe worktree stays for diagnosis. Run bay undock x"), "boom\nThe worktree stays for diagnosis. Run bay undock x"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := test.failed.Hint(t.Context(), test.err); got.Error() != test.want {
				t.Errorf("Hint = %q, want %q", got.Error(), test.want)
			}
		})
	}

	hinted := Failed{Cargo: loaded, Branch: "x"}.Hint(t.Context(), config.Error{Message: "bad"})
	if _, ok := errors.AsType[config.Error](hinted); !ok {
		t.Errorf("Hint of a config.Error = %T, want a config.Error", hinted)
	}
	if hinted := (Failed{Cargo: loaded, Branch: "x"}).Hint(t.Context(), boom); !errors.As(hinted, new(Error)) {
		t.Errorf("Hint = %T, want a bay.Error", hinted)
	}
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
