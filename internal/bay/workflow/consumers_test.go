package workflow

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/step"
	"github.com/emaiax/bay/internal/worktree"
)

// on points st at the dock of branch.
func on(t *testing.T, st *bay.State, branch string) *bay.State {
	t.Helper()
	c, err := st.Workspace.Checkouts().Find(t.Context(), branch, "")
	if err != nil {
		t.Fatal(err)
	}
	st.Stack = st.Workspace.StackFor(c, "")
	return st
}

const refusal = "feat/mid shares db from this dock. Undock or reset it first, or pass --force"

// bay undock and bay reset of a source refuse before they change anything, under --dry-run too.
func TestSourceRefusesUndockAndReset(t *testing.T) {
	flows := map[string]func() workflow{"undock": BaysUndock, "reset": BaysReset}
	for name, flow := range flows {
		for _, dry := range []bool{false, true} {
			st, fake, _ := sharing(t, nil)
			on(t, st, "feat/api").DryRun = dry
			if err := flow().Run(t.Context(), st); err == nil || err.Error() != refusal {
				t.Errorf("%s (dry run %v): err = %v, want %q", name, dry, err, refusal)
			}
			if m := mutations(fake.Calls); len(m) > 0 {
				t.Errorf("%s (dry run %v) changed %v", name, dry, m)
			}
		}
	}
}

// Every consumer is named, and a dock the chain only passed through is no source.
func TestSourceNamesEachConsumer(t *testing.T) {
	st, _, _ := sharing(t, nil)
	docked(t, st, "feat/far", 5, `{"branch": "feat/far", "dock": 5, "offset": 50, "modes": {"db": "share"},
		"sources": {"db": {"from": "feat/api", "via": ["feat/mid"]}}}`)
	want := "feat/far shares db from this dock\nfeat/mid shares db from this dock. Undock or reset them first, or pass --force"
	if err := (step.WorktreeCheckConsumers{}).Run(t.Context(), on(t, st, "feat/api")); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if err := (step.WorktreeCheckConsumers{}).Run(t.Context(), on(t, st, "feat/mid")); err != nil {
		t.Errorf("feat/mid, only passed through: %v", err)
	}
}

// bay reset --keep-volumes of a source refuses only a move of the item out of fresh, since the containers stay.
func TestSourceResetKeepVolumes(t *testing.T) {
	st, _, _ := sharing(t, nil)
	on(t, st, "feat/api")
	check := step.WorktreeCheckConsumers{Kept: true}
	st.Modes = worktree.Modes{{ID: "db", Mode: "fresh"}}
	if err := check.Run(t.Context(), st); err != nil {
		t.Errorf("db stays fresh: %v", err)
	}
	st.Modes = worktree.Modes{{ID: "db", Mode: "share"}}
	if err := check.Run(t.Context(), st); err == nil || err.Error() != refusal {
		t.Errorf("db to share: err = %v, want %q", err, refusal)
	}
	// Of two items, only the one that leaves fresh is named.
	docked(t, st, "feat/two", 5, `{"branch": "feat/two", "dock": 5, "offset": 50, "modes": {"db": "share", "cache": "share"},
		"sources": {"cache": {"from": "feat/api"}, "db": {"from": "feat/api"}}}`)
	st.Modes = worktree.Modes{{ID: "cache", Mode: "fresh"}, {ID: "db", Mode: "share"}}
	want := "feat/mid shares db from this dock\nfeat/two shares db from this dock. Undock or reset them first, or pass --force"
	if err := check.Run(t.Context(), on(t, st, "feat/api")); err == nil || err.Error() != want {
		t.Errorf("cache stays fresh, db to share: err = %v, want %q", err, want)
	}
}

// With --force, bay undock of a source warns with the names and takes the stack down.
func TestSourceUndockWithForce(t *testing.T) {
	st, fake, l := sharing(t, nil)
	on(t, st, "feat/api").Force = true
	if err := BaysUndock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !l.has("warn: feat/mid loses db. Run bay link feat/mid once this dock runs it again, or bay reset feat/mid") {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	if m := mutations(fake.Calls); !slices.ContainsFunc(m, func(c string) bool { return strings.HasPrefix(c, "ComposeDown shop-feat-api ") }) {
		t.Errorf("calls = %v, want the stack of feat/api down", m)
	}
}

// bay stop of a source warns and stops it, and under --dry-run warns too.
func TestSourceStopWarns(t *testing.T) {
	st, fake, l := sharing(t, nil)
	if err := (step.ContainersStop{}).DryRun(t.Context(), on(t, st, "feat/api")); err != nil {
		t.Fatal(err)
	}
	if !l.has("warn: feat/mid loses db until bay start feat/api") {
		t.Errorf("dry run log:\n%s", strings.Join(l.lines, "\n"))
	}
	l.lines = nil
	if err := (step.ContainersStop{}).Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !l.has("warn: feat/mid loses db until bay start feat/api") {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	if !slices.ContainsFunc(fake.Calls, func(c string) bool { return strings.HasPrefix(c, "ComposeStop shop-feat-api ") }) {
		t.Errorf("calls = %v, want feat/api stopped", fake.Calls)
	}
}

// bay undock of a consumer disconnects the container of the source from its network and leaves the source up.
func TestConsumerUndockLeavesTheSourceUp(t *testing.T) {
	st, fake, _ := sharing(t, nil)
	fake.Attached = map[string][]string{"shop-feat-mid_bay": {"a91"}}
	if err := BaysUndock().Run(t.Context(), on(t, st, "feat/mid")); err != nil {
		t.Fatal(err)
	}
	m := mutations(fake.Calls)
	if !slices.Contains(m, "Disconnect shop-feat-mid_bay a91") {
		t.Errorf("calls = %v, want a91 disconnected", m)
	}
	if slices.ContainsFunc(m, func(c string) bool { return strings.Contains(c, "shop-feat-api ") }) {
		t.Errorf("calls = %v touch feat/api", m)
	}
}

// bay prune keeps a merged source while a dock that stays shares from it, and removes it with its consumer.
func TestPruneKeepsASource(t *testing.T) {
	st, _, l := sharing(t, nil)
	main := st.Workspace.Repo.Main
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
	list := &bay.State{Workspace: st.Workspace}
	out := st.Workspace.Out.(*strings.Builder)
	if err := BaysPrune().Run(t.Context(), list); err != nil || out.String() != "nothing to prune\n" {
		t.Errorf("prune = %q, %v: want feat/api kept", out, err)
	}
	if !l.has("warn: bay prune keeps feat/api: feat/mid shares db from it") {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	merge("feat/mid")
	out.Reset()
	list.Yes = true
	if err := BaysPrune().Run(t.Context(), list); err != nil || len(list.Failed) != 0 {
		t.Fatalf("prune --yes = %v, failed %v", err, list.Failed)
	}
	// The consumer goes first, so one that fails keeps its source.
	if out.String() != "feat/mid\nfeat/api\n" {
		t.Errorf("prune = %q, want feat/mid then feat/api", out)
	}
}
