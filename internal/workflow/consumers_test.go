package workflow

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/container"
	"github.com/emaiax/bay/internal/workflow/step/worktree"

	"github.com/emaiax/bay/internal/bay"
)

// on points state at the dock of branch.
func on(t *testing.T, state *run.State, branch string) *run.State {
	t.Helper()
	dock, err := state.Hangar.Repo.Find(t.Context(), branch, "")
	if err != nil {
		t.Fatal(err)
	}
	state.Cargo = state.Hangar.Load(dock)
	return state
}

const refusal = "feat/mid shares db from this dock. Undock or reset it first, or pass --force"

// bay undock and bay reset of a source refuse before they change anything, under --dry-run too.
func TestSourceRefusesUndockAndReset(t *testing.T) {
	flows := map[string]run.Workflow{"undock": DockRemove, "reset": DockReset}
	for name, flow := range flows {
		for _, dry := range []bool{false, true} {
			state, fake, _ := sharing(t, nil)
			on(t, state, "feat/api").DryRun = dry
			if err := flow.Run(t.Context(), state); err == nil || err.Error() != refusal {
				t.Errorf("%s (dry run %v): err = %v, want %q", name, dry, err, refusal)
			}
			if changes := mutations(fake.Calls); len(changes) > 0 {
				t.Errorf("%s (dry run %v) changed %v", name, dry, changes)
			}
		}
	}
}

// Every consumer is named, and a dock the chain only passed through is no source.
func TestSourceNamesEachConsumer(t *testing.T) {
	state, _, _ := sharing(t, nil)
	docked(t, state, "feat/far", 5, `{"branch": "feat/far", "dock": 5, "offset": 50, "modes": {"db": "share"},
		"sources": {"db": {"from": "feat/api", "via": ["feat/mid"]}}}`)
	want := "feat/far shares db from this dock\nfeat/mid shares db from this dock. Undock or reset them first, or pass --force"
	if err := runStep(t.Context(), worktree.CheckConsumers, on(t, state, "feat/api")); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if err := runStep(t.Context(), worktree.CheckConsumers, on(t, state, "feat/mid")); err != nil {
		t.Errorf("feat/mid, only passed through: %v", err)
	}
}

// bay reset --keep-volumes of a source refuses only a move of the item out of fresh, since the containers stay.
func TestSourceResetKeepVolumes(t *testing.T) {
	state, _, _ := sharing(t, nil)
	on(t, state, "feat/api")
	state.Items.KeepVolumes = true
	state.Items.Modes = bay.Modes{{ID: "db", Mode: "fresh"}}
	if err := runStep(t.Context(), worktree.CheckConsumers, state); err != nil {
		t.Errorf("db stays fresh: %v", err)
	}
	state.Items.Modes = bay.Modes{{ID: "db", Mode: "share"}}
	if err := runStep(t.Context(), worktree.CheckConsumers, state); err == nil || err.Error() != refusal {
		t.Errorf("db to share: err = %v, want %q", err, refusal)
	}
	// Of two items, only the one that leaves fresh is named.
	docked(t, state, "feat/two", 5, `{"branch": "feat/two", "dock": 5, "offset": 50, "modes": {"db": "share", "cache": "share"},
		"sources": {"cache": {"from": "feat/api"}, "db": {"from": "feat/api"}}}`)
	state.Items.Modes = bay.Modes{{ID: "cache", Mode: "fresh"}, {ID: "db", Mode: "share"}}
	want := "feat/mid shares db from this dock\nfeat/two shares db from this dock. Undock or reset them first, or pass --force"
	if err := runStep(t.Context(), worktree.CheckConsumers, on(t, state, "feat/api")); err == nil || err.Error() != want {
		t.Errorf("cache stays fresh, db to share: err = %v, want %q", err, want)
	}
}

// With --force, bay undock of a source warns with the names and takes the stack down.
func TestSourceUndockWithForce(t *testing.T) {
	state, fake, lines := sharing(t, nil)
	on(t, state, "feat/api").Force = true
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if !lines.has("warn: feat/mid loses db. Run bay link feat/mid once this dock runs it again, or bay reset feat/mid") {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
	if changes := mutations(fake.Calls); !slices.ContainsFunc(changes, func(call string) bool { return strings.HasPrefix(call, "ComposeDown shop-feat-api ") }) {
		t.Errorf("calls = %v, want the stack of feat/api down", changes)
	}
}

// bay stop of a source warns and stops it, and under --dry-run warns too.
func TestSourceStopWarns(t *testing.T) {
	state, fake, lines := sharing(t, nil)
	if err := planStep(t.Context(), container.Stop, on(t, state, "feat/api")); err != nil {
		t.Fatal(err)
	}
	if !lines.has("warn: feat/mid loses db until bay start feat/api") {
		t.Errorf("dry run log:\n%s", strings.Join(lines.lines, "\n"))
	}
	lines.lines = nil
	if err := runStep(t.Context(), container.Stop, state); err != nil {
		t.Fatal(err)
	}
	if !lines.has("warn: feat/mid loses db until bay start feat/api") {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
	if !slices.ContainsFunc(fake.Calls, func(call string) bool { return strings.HasPrefix(call, "ComposeStop shop-feat-api ") }) {
		t.Errorf("calls = %v, want feat/api stopped", fake.Calls)
	}
}

// bay undock of a consumer disconnects the container of the source from its network and leaves the source up.
func TestConsumerUndockLeavesTheSourceUp(t *testing.T) {
	state, fake, _ := sharing(t, nil)
	fake.Attached = map[string][]string{"shop-feat-mid_bay": {"a91"}}
	if err := DockRemove.Run(t.Context(), on(t, state, "feat/mid")); err != nil {
		t.Fatal(err)
	}
	changes := mutations(fake.Calls)
	if !slices.Contains(changes, "Disconnect shop-feat-mid_bay a91") {
		t.Errorf("calls = %v, want a91 disconnected", changes)
	}
	if slices.ContainsFunc(changes, func(call string) bool { return strings.Contains(call, "shop-feat-api ") }) {
		t.Errorf("calls = %v touch feat/api", changes)
	}
}

// bay prune keeps a merged source while a dock that stays shares from it, and removes it with its consumer.
func TestPruneKeepsASource(t *testing.T) {
	state, _, lines := sharing(t, nil)
	main := state.Hangar.Repo.MainPath
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	// A squash merge: the upstream is gone and main has every change.
	merge := func(branch string) {
		t.Helper()
		path := filepath.Join(main, ".worktrees", "shop-"+strings.ReplaceAll(branch, "/", "-"))
		if err := os.WriteFile(filepath.Join(path, branch[5:]+".txt"), []byte("x\n"), 0o666); err != nil {
			t.Fatal(err)
		}
		git(path, "add", ".")
		git(path, "commit", "-q", "-m", branch)
		git(path, "push", "-q", "-u", "origin", branch)
		git(main, "merge", "-q", "--squash", branch)
		git(main, "commit", "-q", "-m", branch)
		git(main, "push", "-q", "origin", "main")
		git(main, "push", "-q", "origin", "--delete", branch)
	}
	merge("feat/api")
	list := &run.State{Hangar: state.Hangar, Console: state.Console}
	out := &state.Console.(*log).out
	if err := DockPrune.Run(t.Context(), list); err != nil || out.String() != "nothing to prune\n" {
		t.Errorf("prune = %q, %v: want feat/api kept", out, err)
	}
	if !lines.has("warn: bay prune keeps feat/api: feat/mid shares db from it") {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
	merge("feat/mid")
	out.Reset()
	list.Prune.Yes = true
	if err := DockPrune.Run(t.Context(), list); err != nil || len(list.Prune.Failed) != 0 {
		t.Fatalf("prune --yes = %v, failed %v", err, list.Prune.Failed)
	}
	// The consumer goes first, so one that fails keeps its source.
	if out.String() != "feat/mid\nfeat/api\n" {
		t.Errorf("prune = %q, want feat/mid then feat/api", out)
	}
}
