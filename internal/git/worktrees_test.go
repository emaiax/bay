package git

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAddWorktree(t *testing.T) {
	main := gitRepo(t)
	run(t, main, "branch", "old")
	run(t, main, "remote", "add", "origin", main)
	run(t, main, "update-ref", "refs/remotes/origin/feat", "HEAD")
	repo := Repo{MainPath: main}
	cases := []struct {
		name     string
		add      NewWorktree
		upstream string
	}{
		{"existing branch", NewWorktree{Branch: "old"}, ""},
		{"branch of origin", NewWorktree{Branch: "feat", Start: "origin/feat", Track: true}, "origin/feat"},
		{"branch from the base", NewWorktree{Branch: "fresh", Start: "main"}, ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			test.add.Path = filepath.Join(main, ".worktrees", test.add.Branch)
			if err := repo.AddWorktree(t.Context(), test.add); err != nil {
				t.Fatal(err)
			}
			branch, err := In(test.add.Path).CurrentBranch(t.Context())
			if err != nil || branch != test.add.Branch {
				t.Fatalf("branch = %q, %v, want %q", branch, err, test.add.Branch)
			}
			upstream, err := In(main).Run(t.Context(), "for-each-ref", "--format=%(upstream:short)",
				"refs/heads/"+test.add.Branch)
			if err != nil || strings.TrimSpace(upstream) != test.upstream {
				t.Errorf("upstream = %q, %v, want %q", upstream, err, test.upstream)
			}
		})
	}
}

func TestIsDetached(t *testing.T) {
	main := gitRepo(t)
	detached := filepath.Join(main, ".worktrees", "detached")
	run(t, main, "worktree", "add", "-q", "--detach", detached)
	for path, want := range map[string]bool{main: false, detached: true, filepath.Join(main, "gone"): true} {
		if got := In(path).IsDetached(t.Context()); got != want {
			t.Errorf("IsDetached(%s) = %v, want %v", path, got, want)
		}
	}
}

func TestNewWorktreeNewBranch(t *testing.T) {
	if (NewWorktree{Branch: "old"}).NewBranch() {
		t.Error("checking out an existing branch made a new branch")
	}
	if !(NewWorktree{Branch: "fresh", Start: "main"}).NewBranch() {
		t.Error("a branch from a start point is no new branch")
	}
}

func TestWorktrees(t *testing.T) {
	main := gitRepo(t)
	gone, detached := filepath.Join(main, ".worktrees", "gone"), filepath.Join(main, ".worktrees", "detached")
	run(t, main, "worktree", "add", "-q", "-b", "gone", gone)
	run(t, main, "worktree", "add", "-q", "--detach", detached)
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	head, err := In(main).Head(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	got, err := Repo{MainPath: main}.Worktrees(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]Worktree{
		main:                                   {Path: main, Branch: "main", Commit: head},
		filepath.Join(main, ".worktrees", "x"): {Path: filepath.Join(main, ".worktrees", "x"), Branch: "x", Commit: head},
		gone:                                   {Path: gone, Branch: "gone", Commit: head, Prunable: true},
		detached:                               {Path: detached, Commit: head, Detached: true},
	}
	if len(got) != len(want) || got[0].Path != main {
		t.Fatalf("Worktrees = %+v, want main first and %d entries", got, len(want))
	}

	for _, worktree := range got {
		if !reflect.DeepEqual(worktree, want[worktree.Path]) {
			t.Errorf("worktree %s = %+v, want %+v", worktree.Path, worktree, want[worktree.Path])
		}
	}
}
