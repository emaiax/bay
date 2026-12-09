package bay

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitCalls puts a git on PATH that logs each call, and gives the calls so far
func gitCalls(t *testing.T) func() []string {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	shim, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	script := "#!/bin/sh\necho \"$*\" >> " + calls + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+filepath.Dir(real))
	return func() []string {
		data, err := os.ReadFile(calls)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(data)), "\n")
	}
}

// Repo.List runs git worktree list once, and reads the git dir of each worktree from its .git with no process
func TestListRunsGitOnce(t *testing.T) {
	hangar, _ := targetRepo(t)
	calls := gitCalls(t)

	listing, err := hangar.Repo.List(t.Context())
	if err != nil || len(listing.Docked) != 1 || listing.Main.Path != hangar.Repo.MainPath || listing.Main.Branch != "main" {
		t.Fatalf("List = %+v, %v, want the one dock and main", listing, err)
	}
	if lines := calls(); len(lines) != 1 {
		t.Errorf("List ran git %d times, want once:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}

// AllDocks and MainDock take main from the one git worktree list
func TestAllDocksRunsGitOnce(t *testing.T) {
	hangar, _ := targetRepo(t)
	calls := gitCalls(t)

	docks, _, err := hangar.Repo.AllDocks(t.Context(), true)
	if err != nil || len(docks) != 2 || !docks[0].IsMain() || docks[0].Branch != "main" {
		t.Fatalf("AllDocks = %+v, %v, want main and the one dock", docks, err)
	}
	main, err := hangar.Repo.MainDock(t.Context())
	if err != nil || main.Path != hangar.Repo.MainPath || main.Branch != "main" || main.Detached {
		t.Fatalf("MainDock = %+v, %v", main, err)
	}
	if lines := calls(); len(lines) != 2 {
		t.Errorf("AllDocks and MainDock ran git %d times, want once each:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}
