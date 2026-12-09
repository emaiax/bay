package workflow

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
)

func TestDockPrune(t *testing.T) {
	state, _, _ := built(t)
	main, path := state.Hangar.Repo.MainPath, state.Cargo.Dock.Path
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(path, "x.txt"), []byte("x\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	git(path, "add", "x.txt")
	git(path, "commit", "-q", "-m", "x")
	git(path, "push", "-q", "-u", "origin", "feat/x")

	list := &run.State{Hangar: state.Hangar, Console: state.Console}
	out := &state.Console.(*log).out
	if err := DockPrune.Run(t.Context(), list); err != nil || out.String() != "nothing to prune\n" {
		t.Fatalf("prune before the merge = %q, %v", out, err)
	}
	git(main, "merge", "-q", "--no-ff", "-m", "merge", "feat/x")
	git(main, "push", "-q", "origin", "main")
	out.Reset()
	if err := DockPrune.Run(t.Context(), list); err != nil || out.String() != "feat/x\n" {
		t.Fatalf("prune = %q, %v", out, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("prune without --yes removed the worktree: %v", err)
	}
	list.Prune.Yes = true
	var traced *run.State
	list.Hooks.Traced = func(state *run.State) { traced = state }
	if err := DockPrune.Run(t.Context(), list); err != nil || len(list.Prune.Failed) != 0 {
		t.Fatalf("prune --yes = %v, failed %v", err, list.Prune.Failed)
	}
	// .bay.env gets the state of the last removal.
	if traced == nil || traced.Cargo.Dock.Branch != "feat/x" || !traced.Worktree.Merged || traced.Hooks.Traced == nil {
		t.Errorf("traced = %+v", traced)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the worktree stays: %v", err)
	}
}
