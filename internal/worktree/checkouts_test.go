package worktree

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// addWorktree adds a worktree of bay under .worktrees/ of main, with state when it is not "".
func addWorktree(t *testing.T, main, branch, state string) string {
	t.Helper()
	path := filepath.Join(main, ".worktrees", Name(branch))
	if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", path, "-b", branch).CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	if state != "" {
		st, err := StateOf(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(st.Path, []byte(state), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestCheckouts(t *testing.T) {
	main := gitRepo(t)
	warp := addWorktree(t, main, "feat/warp-drive", `{"branch": "feat/warp-drive", "dock": 1, "offset": 100, "modes": {"db": "share"}}`)
	addWorktree(t, main, "feat/plain", "")
	addWorktree(t, main, "feat/broken", `{"branch": 1}`)
	repo, err := FindRepo(t.Context(), main)
	if err != nil {
		t.Fatal(err)
	}
	c := repo.Checkouts()
	all, err := c.All(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].Path != warp || all[0].Name() != "feat-warp-drive" || *all[0].Offset != 100 {
		t.Fatalf("All = %+v", all)
	}
	if len(c.Broken) != 1 {
		t.Errorf("Broken = %v", c.Broken)
	}
	// x of gitRepo and feat/plain have no state file.
	if len(c.Undocked) != 2 || c.Undocked[0].Branch != "feat/plain" || c.Undocked[0].Docked() ||
		c.Undocked[0].Path != filepath.Join(main, ".worktrees", "feat-plain") || c.Undocked[1].Branch != "x" {
		t.Errorf("Undocked = %+v", c.Undocked)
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
	for _, tc := range cases {
		got, err := c.Find(t.Context(), tc.arg, tc.cwd)
		if tc.err != "" {
			if err == nil || err.Error()[:len(tc.err)] != tc.err {
				t.Errorf("Find(%q, %s) err = %v, want %q", tc.arg, tc.cwd, err, tc.err)
			}
			continue
		}
		if err != nil || got.Path != tc.path {
			t.Errorf("Find(%q, %s) = %q, %v; want %q", tc.arg, tc.cwd, got.Path, err, tc.path)
		}
	}
}

func TestFindByDock(t *testing.T) {
	main := gitRepo(t)
	warp := addWorktree(t, main, "feat/warp-drive", `{"branch": "feat/warp-drive", "dock": 2, "offset": 200, "modes": {}}`)
	fortyFive := addWorktree(t, main, "45", `{"branch": "45", "dock": 3, "offset": 300, "modes": {}}`)
	addWorktree(t, main, "2", "")
	addWorktree(t, main, "7", "")
	repo, err := FindRepo(t.Context(), main)
	if err != nil {
		t.Fatal(err)
	}
	c := repo.Checkouts()
	cases := []struct{ arg, path, err string }{
		{"0", main, ""},
		// Dock 3 holds the branch 45, and no checkout is on dock 45: both name the same worktree.
		{"3", fortyFive, ""},
		{"45", fortyFive, ""},
		{"9", "", "no checkout on dock 9. Run bay ls"},
		{"99999999999999999999", "", "no checkout on dock 99999999999999999999. Run bay ls"},
		// 7 names a worktree with no state file and no dock is 7, so nothing matches.
		{"7", "", "no checkout on dock 7. Run bay ls"},
		// Dock 2 is feat/warp-drive, and a worktree has the branch 2.
		{"2", "", "2 is a dock number and also a branch. Run the command from inside its worktree, with no argument"},
		// A leading zero makes it a branch.
		{"02", "", `no worktree for "02". Run bay ls`},
		{"-1", "", `no worktree for "-1". Run bay ls`},
		{"feat/warp-drive", warp, ""},
	}
	for _, tc := range cases {
		got, err := c.Find(t.Context(), tc.arg, main)
		if tc.err != "" {
			if err == nil || err.Error() != tc.err {
				t.Errorf("Find(%q) err = %v, want %q", tc.arg, err, tc.err)
			}
			continue
		}
		if err != nil || got.Path != tc.path {
			t.Errorf("Find(%q) = %q, %v; want %q", tc.arg, got.Path, err, tc.path)
		}
	}
	if _, err := c.Find(t.Context(), "2", main); !errors.As(err, new(AmbiguousError)) {
		t.Errorf("Find(2) err = %T, want AmbiguousError", err)
	}
}
