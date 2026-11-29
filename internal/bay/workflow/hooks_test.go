package workflow

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/worktree"
)

// hooked is shop with db, in mode share or fresh, whose commands of every key write their name to a log, and the
// lines of that log. undock and afterUndock replace the commands of before.undock and after.undock when set.
func hooked(t *testing.T, undock, afterUndock string) (*bay.State, *enginetest.Fake, func() []string) {
	t.Helper()
	logFile := filepath.Join(t.TempDir(), "hooks.log")
	write := func(name string) string { return "echo " + name + " >> " + logFile }
	if undock == "" {
		undock = write("before-undock-$BAY_INHERIT_DB")
	}
	if afterUndock == "" {
		afterUndock = write("after-undock")
	}
	cfg := strings.Replace(shopConfig, "    db: {name: db, mode: share}\n", `    db:
      name: db
      mode: share
      ask: [share, fresh]
      before: {dock: "`+write("before-dock-$BAY_INHERIT_DB")+`", share: "`+write("before-share")+`", undock: "`+undock+`"}
      after: {share: "`+write("after-share")+`", fresh: "`+write("after-fresh")+`", dock: "`+write("after-dock")+`", undock: "`+afterUndock+`"}
`, 1)
	st, fake, _ := shopWith(t, cfg, nil, nil)
	lines := func() []string {
		data, _ := os.ReadFile(logFile)
		return strings.Fields(string(data))
	}
	return st, fake, lines
}

// On dock, dock wraps the commands of the mode: before.dock, before.<mode>, then after.<mode>, after.dock.
func TestDockRunsTheCommandsOfDockAroundThoseOfTheMode(t *testing.T) {
	st, _, lines := hooked(t, "", "")
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if want := []string{"before-dock-share", "before-share", "after-share", "after-dock"}; !slices.Equal(lines(), want) {
		t.Errorf("hooks = %v, want %v", lines(), want)
	}
}

// bay undock runs before.undock while the stack is up and after.undock once it is gone, and the worktree goes last.
func TestUndockRunsTheCommandsOfUndock(t *testing.T) {
	st, fake, lines := hooked(t, "", "")
	st, _, _ = builtFrom(t, st, fake)
	st.Worktree = true
	if err := BaysUndock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	want := []string{"before-dock-share", "before-share", "after-share", "after-dock", "before-undock-share", "after-undock"}
	if !slices.Equal(lines(), want) {
		t.Errorf("hooks = %v, want %v", lines(), want)
	}
	if _, err := os.Stat(st.Stack.Path()); err == nil {
		t.Error("the worktree is left")
	}
}

// A failed before.undock removes nothing. Under --force it is a warning and the stack goes down.
func TestUndockStopsOnAFailedBeforeUndock(t *testing.T) {
	for _, force := range []bool{false, true} {
		st, fake, _ := hooked(t, "exit 3", "")
		st, fake, l := builtFrom(t, st, fake)
		st.Force = force
		err := BaysUndock().Run(t.Context(), st)
		down := slices.ContainsFunc(fake.Calls, func(c string) bool { return strings.HasPrefix(c, "ComposeDown") })
		switch {
		case !force && (err == nil || down):
			t.Errorf("without --force: err %v, compose down %v", err, down)
		case force && (err != nil || !down || !slices.ContainsFunc(l.lines, func(s string) bool {
			return strings.HasPrefix(s, "warn: ") && strings.Contains(s, "bay goes on")
		})):
			t.Errorf("--force: err %v, compose down %v, log:\n%s", err, down, strings.Join(l.lines, "\n"))
		}
	}
}

// bay reset runs undock in the mode the worktree had, then dock in the new one. With --skip-hooks it runs none.
func TestResetRunsUndockThenDock(t *testing.T) {
	for _, skip := range []bool{false, true} {
		st, fake, lines := hooked(t, "", "")
		st, fake, _ = builtFrom(t, st, fake)
		resetting(t, st, fake, true)
		st.SkipHooks = skip
		if err := BaysReset().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		want := []string{"before-dock-share", "before-share", "after-share", "after-dock"}
		if !skip {
			want = append(want, "before-undock-share", "after-undock", "before-dock-fresh", "after-fresh", "after-dock")
		}
		if !slices.Equal(lines(), want) {
			t.Errorf("--skip-hooks %v: hooks = %v, want %v", skip, lines(), want)
		}
	}
}

// Under --dry-run, bay reset --skip-hooks says it skips every hook step.
func TestResetDryRunSaysItSkipsTheHooks(t *testing.T) {
	st, fake, lines := hooked(t, "", "")
	st, fake, l := builtFrom(t, st, fake)
	resetting(t, st, fake, true)
	st.SkipHooks, st.DryRun = true, true
	if err := BaysReset().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"cargo run before undock", "cargo run after undock", "cargo run before", "cargo run after"} {
		if !l.has("[" + label + "] skip: --skip-hooks") {
			t.Errorf("no skip of %s in:\n%s", label, strings.Join(l.lines, "\n"))
		}
	}
	if len(lines()) != 4 {
		t.Errorf("hooks = %v, want only those of bay dock", lines())
	}
}

// A failed after.undock is a warning: the stack is gone, so bay undock still removes the worktree.
func TestUndockGoesOnAfterAFailedAfterUndock(t *testing.T) {
	st, fake, _ := hooked(t, "", "exit 3")
	st, _, l := builtFrom(t, st, fake)
	st.Worktree = true
	if err := BaysUndock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(l.lines, func(s string) bool { return strings.HasPrefix(s, "warn: ") }) {
		t.Errorf("no warning in:\n%s", strings.Join(l.lines, "\n"))
	}
	if _, err := os.Stat(st.Stack.Path()); err == nil {
		t.Error("the worktree is left")
	}
}

// An item the state file lacks never docked, so bay undock runs none of its commands.
func TestUndockSkipsAnItemTheStateFileLacks(t *testing.T) {
	st, fake, lines := hooked(t, "", "")
	st, _, _ = builtFrom(t, st, fake)
	st.Stack.Checkout.Modes = slices.DeleteFunc(slices.Clone(st.Stack.Checkout.Modes),
		func(m worktree.Mode) bool { return m.ID == "db" })
	if err := BaysUndock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if want := []string{"before-dock-share", "before-share", "after-share", "after-dock"}; !slices.Equal(lines(), want) {
		t.Errorf("hooks = %v, want %v", lines(), want)
	}
}
