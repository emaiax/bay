package bay

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/git"
)

// targetRepo is a repo with a Compose file in main, the worktree x of gitRepo, a worktree adopted that bay docked,
// and a worktree mine with its own override
func targetRepo(t *testing.T) (*Hangar, string) {
	t.Helper()
	main := gitRepo(t)
	if err := os.WriteFile(filepath.Join(main, "compose.yaml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	docked, mine := filepath.Join(main, ".worktrees", "docked"), filepath.Join(main, ".worktrees", "mine")
	gitIn(t, main, "worktree", "add", "-q", "-b", "docked", docked)
	gitIn(t, main, "worktree", "add", "-q", "-b", "mine", mine)
	stateFile, err := StateFileOf(t.Context(), git.In(docked))
	if err != nil {
		t.Fatal(err)
	}
	if err := stateFile.Write(Record{Slot: 2}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mine, "compose.override.yaml"), []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return &Hangar{Repo: Repo{git.Repo{MainPath: main}}, Config: config.Config{Project: "shop", Base: "main"}}, main
}

func TestTarget(t *testing.T) {
	hangar, main := targetRepo(t)
	gitIn(t, main, "branch", "taken")
	if err := os.MkdirAll(filepath.Join(main, ".worktrees", hangar.ProjectOf("taken")), 0o755); err != nil {
		t.Fatal(err)
	}
	reset := &Dock{Worktree: git.Worktree{Path: "/r"}}
	cases := []struct {
		name   string
		branch string
		reset  *Dock
		want   Target
		err    string
	}{
		{"a new branch", "feat", nil, Target{Path: filepath.Join(main, ".worktrees", hangar.ProjectOf("feat"))}, ""},
		{"a worktree that has the branch", "x", nil, Target{Path: filepath.Join(main, ".worktrees", "x"), Adopt: true}, ""},
		{"bay reset", "x", reset, Target{Path: "/r", Adopt: true}, ""},
		{"a bad name", "a..b", nil, Target{}, "a..b is not a valid branch name"},
		{"a worktree with its own override", "mine", nil, Target{},
			filepath.Join(main, ".worktrees", "mine", "compose.override.yaml") +
				" exists, and bay writes its own. Remove it, then run bay dock mine again"},
		{"a path taken", "taken", nil, Target{}, filepath.Join(main, ".worktrees", hangar.ProjectOf("taken")) +
			" exists. Run bay undock taken --remove-worktree, or pick another branch"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := hangar.Target(t.Context(), test.branch, test.reset)
			if test.err != "" {
				if err == nil || err.Error() != test.err || !errors.As(err, new(Error)) {
					t.Fatalf("Target err = %v (%T), want the bay.Error %q", err, err, test.err)
				}
				return
			}
			if err != nil || got != test.want {
				t.Errorf("Target = %+v, %v, want %+v", got, err, test.want)
			}
		})
	}

	_, err := hangar.Target(t.Context(), "docked", nil)
	docked, ok := errors.AsType[AlreadyDockedError](err)
	if !ok || docked.Path != filepath.Join(main, ".worktrees", "docked") || docked.Branch != "docked" {
		t.Errorf("Target(docked) err = %v, want an AlreadyDockedError", err)
	}

	empty := &Hangar{Repo: Repo{git.Repo{MainPath: t.TempDir()}}}
	if _, err := empty.Target(t.Context(), "feat", nil); !errors.As(err, new(config.Error)) {
		t.Errorf("Target with no Compose file err = %v (%T), want a config.Error", err, err)
	}
}

func TestPickRef(t *testing.T) {
	hangar, main := targetRepo(t)
	gitIn(t, main, "remote", "add", "origin", main)
	gitIn(t, main, "update-ref", "refs/remotes/origin/remote", "HEAD")
	gitIn(t, main, "update-ref", "refs/remotes/origin/main", "HEAD")
	gitIn(t, main, "branch", "local")
	head, err := git.In(main).Head(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		branch string
		reset  *Dock
		ref    string
		add    git.NewWorktree
	}{
		{"a local branch", "local", nil, "local", git.NewWorktree{Path: "/p", Branch: "local"}},
		{"a branch of origin", "remote", nil, "origin/remote",
			git.NewWorktree{Path: "/p", Branch: "remote", Start: "origin/remote", Track: true}},
		{"a new branch", "feat", nil, "origin/main", git.NewWorktree{Path: "/p", Branch: "feat", Start: "origin/main"}},
		{"bay reset", "x", &Dock{Worktree: git.Worktree{Path: main}}, head, git.NewWorktree{}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			ref, add, err := hangar.PickRef(t.Context(), test.branch, "/p", test.reset)
			if err != nil || ref != test.ref || add != test.add {
				t.Errorf("PickRef = %q, %+v, %v, want %q, %+v", ref, add, err, test.ref, test.add)
			}
		})
	}
}
