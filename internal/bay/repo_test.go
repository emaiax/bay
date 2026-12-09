package bay

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/emaiax/bay/internal/git"
)

// addWorktree adds a worktree of bay under .worktrees/ of main, with state when it is not "".
func addWorktree(t *testing.T, main, branch, state string) string {
	t.Helper()
	path := filepath.Join(main, ".worktrees", nameOf(branch))
	if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", path, "-b", branch).CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	if state != "" {
		stateFile, err := StateFileOf(t.Context(), git.In(path))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(stateFile.Path, []byte(state), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestRepoList(t *testing.T) {
	main := gitRepo(t)
	warp := addWorktree(t, main, "feat/warp-drive", `{"branch": "feat/warp-drive", "dock": 1, "offset": 100, "modes": {"db": "share"}}`)
	addWorktree(t, main, "feat/plain", "")
	addWorktree(t, main, "feat/broken", `{"branch": 1}`)
	repo, err := FindRepo(t.Context(), main, nil)
	if err != nil {
		t.Fatal(err)
	}
	listing, err := repo.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	all := listing.Docked
	if len(all) != 1 || all[0].Path != warp || all[0].Name() != "feat-warp-drive" || *all[0].Offset != 100 {
		t.Fatalf("All = %+v", all)
	}
	if len(listing.Broken) != 1 {
		t.Errorf("Broken = %v", listing.Broken)
	}
	// x of gitRepo and feat/plain have no state file.
	if undocked := listing.Undocked; len(undocked) != 2 || undocked[0].Branch != "feat/plain" ||
		undocked[0].Path != filepath.Join(main, ".worktrees", "feat-plain") || undocked[1].Branch != "x" {
		t.Errorf("Undocked = %+v", undocked)
	}
	cases := []struct{ arg, cwd, path, err string }{
		{"feat/warp-drive", main, warp, ""},
		{"feat-warp-drive", main, warp, ""},
		{"main", main, main, ""},
		{"", filepath.Join(warp), warp, ""},
		{"", main, main, ""},
		{"nope", main, "", `no worktree for "nope". Run bay ls`},
		{"", filepath.Join(main, ".worktrees", "feat-plain"), "", filepath.Join(main, ".worktrees", "feat-plain") + " is not in a worktree of bay. Pass the branch"},
	}
	for _, test := range cases {
		got, err := repo.Find(t.Context(), test.arg, test.cwd)
		if test.err != "" {
			if err == nil || err.Error()[:len(test.err)] != test.err {
				t.Errorf("Find(%q, %s) err = %v, want %q", test.arg, test.cwd, err, test.err)
			}
			continue
		}
		if err != nil || got.Path != test.path {
			t.Errorf("Find(%q, %s) = %q, %v; want %q", test.arg, test.cwd, got.Path, err, test.path)
		}
	}
}

func TestUndocked(t *testing.T) {
	main := gitRepo(t)
	plain := addWorktree(t, main, "feat/plain", "")
	addWorktree(t, main, "feat/warp-drive", `{"branch": "feat/warp-drive", "dock": 1}`)
	repo, err := FindRepo(t.Context(), main, nil)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, arg, cwd, path string
	}{
		{"by its branch", "feat/plain", main, plain},
		{"by the directory bay runs in", "", plain, plain},
		{"a docked worktree", "feat/warp-drive", main, ""},
		{"main by its directory", "", main, ""},
		{"by its folder, which only a branch names", "feat-plain", main, ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			worktree, found, err := repo.Undocked(t.Context(), test.arg, test.cwd)
			if err != nil || found != (test.path != "") || worktree.Path != test.path {
				t.Errorf("Undocked(%q, %s) = %q, %v, %v; want %q", test.arg, test.cwd, worktree.Path, found, err, test.path)
			}
		})
	}
}

func TestFindBySlot(t *testing.T) {
	main := gitRepo(t)
	warp := addWorktree(t, main, "feat/warp-drive", `{"branch": "feat/warp-drive", "dock": 2, "offset": 200, "modes": {}}`)
	fortyFive := addWorktree(t, main, "45", `{"branch": "45", "dock": 3, "offset": 300, "modes": {}}`)
	addWorktree(t, main, "2", "")
	addWorktree(t, main, "7", "")
	repo, err := FindRepo(t.Context(), main, nil)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ arg, path, err string }{
		{"0", main, ""},
		// Dock 3 holds the branch 45, and no worktree is on dock 45: both name the same worktree.
		{"3", fortyFive, ""},
		{"45", fortyFive, ""},
		{"9", "", "no worktree on dock 9. Run bay ls"},
		{"99999999999999999999", "", "no worktree on dock 99999999999999999999. Run bay ls"},
		// 7 names a worktree with no state file and no dock is 7, so nothing matches.
		{"7", "", "no worktree on dock 7. Run bay ls"},
		// Dock 2 is feat/warp-drive, and a worktree has the branch 2.
		{"2", "", "2 is a dock number and also a branch. Run the command from inside its worktree, with no argument"},
		// A leading zero makes it a branch.
		{"02", "", `no worktree for "02". Run bay ls`},
		{"-1", "", `no worktree for "-1". Run bay ls`},
		{"feat/warp-drive", warp, ""},
	}
	for _, test := range cases {
		got, err := repo.Find(t.Context(), test.arg, main)
		if test.err != "" {
			if err == nil || err.Error() != test.err {
				t.Errorf("Find(%q) err = %v, want %q", test.arg, err, test.err)
			}
			continue
		}
		if err != nil || got.Path != test.path {
			t.Errorf("Find(%q) = %q, %v; want %q", test.arg, got.Path, err, test.path)
		}
	}
	if _, err := repo.Find(t.Context(), "2", main); !errors.As(err, new(AmbiguousError)) {
		t.Errorf("Find(2) err = %T, want AmbiguousError", err)
	}
}

// gitRepo makes a repo with one commit on main and a worktree x under .worktrees/, as the one of package git.
func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "first"},
		{"worktree", "add", "-q", filepath.Join(dir, ".worktrees", "x"), "-b", "x"}} {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}
