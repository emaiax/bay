package workflow

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine/enginetest"
)

// hooked is shop with db, in mode share or fresh, whose commands of every key write their name to a log, and the
// lines of that log. undock and afterUndock replace the commands of before.undock and after.undock when set.
func hooked(t *testing.T, undock, afterUndock string) (*run.State, *enginetest.Fake, func() []string) {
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
	state, fake, _ := shopWith(t, cfg, nil, nil)
	lines := func() []string {
		data, _ := os.ReadFile(logFile)
		return strings.Fields(string(data))
	}
	return state, fake, lines
}

// On dock, dock wraps the commands of the mode: before.dock, before.<mode>, then after.<mode>, after.dock.
func TestDockRunsTheCommandsOfDockAroundThoseOfTheMode(t *testing.T) {
	state, _, lines := hooked(t, "", "")
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if want := []string{"before-dock-share", "before-share", "after-share", "after-dock"}; !slices.Equal(lines(), want) {
		t.Errorf("hooks = %v, want %v", lines(), want)
	}
}

// bay undock runs before.undock while the stack is up and after.undock once it is gone, and the worktree goes last.
func TestUndockRunsTheCommandsOfUndock(t *testing.T) {
	state, fake, lines := hooked(t, "", "")
	state, _, _ = builtFrom(t, state, fake)
	state.Worktree.Remove = true
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	want := []string{"before-dock-share", "before-share", "after-share", "after-dock", "before-undock-share", "after-undock"}
	if !slices.Equal(lines(), want) {
		t.Errorf("hooks = %v, want %v", lines(), want)
	}
	if _, err := os.Stat(state.Cargo.Dock.Path); err == nil {
		t.Error("the worktree is left")
	}
}

// A failed before.undock removes nothing. Under --force it is a warning and the stack goes down.
func TestUndockStopsOnAFailedBeforeUndock(t *testing.T) {
	for _, force := range []bool{false, true} {
		state, fake, _ := hooked(t, "exit 3", "")
		state, fake, lines := builtFrom(t, state, fake)
		state.Force = force
		err := DockRemove.Run(t.Context(), state)
		down := slices.ContainsFunc(fake.Calls, func(call string) bool { return strings.HasPrefix(call, "ComposeDown") })
		switch {
		case !force && (err == nil || down):
			t.Errorf("without --force: err %v, compose down %v", err, down)
		case force && (err != nil || !down || !slices.ContainsFunc(lines.lines, func(line string) bool {
			return strings.HasPrefix(line, "warn: ") && strings.Contains(line, "bay goes on")
		})):
			t.Errorf("--force: err %v, compose down %v, log:\n%s", err, down, strings.Join(lines.lines, "\n"))
		}
	}
}

// bay reset runs undock in the mode the worktree had, then dock in the new one. With --skip-hooks it runs none.
func TestResetRunsUndockThenDock(t *testing.T) {
	for _, skip := range []bool{false, true} {
		state, fake, lines := hooked(t, "", "")
		state, fake, _ = builtFrom(t, state, fake)
		resetting(t, state, fake, true)
		state.Items.SkipHooks = skip
		if err := DockReset.Run(t.Context(), state); err != nil {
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
	state, fake, lines := hooked(t, "", "")
	state, fake, recorded := builtFrom(t, state, fake)
	resetting(t, state, fake, true)
	state.Items.SkipHooks, state.DryRun = true, true
	if err := DockReset.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"cargo run before undock", "cargo run after undock", "cargo run before", "cargo run after"} {
		if !recorded.has("[" + label + "] skip: --skip-hooks") {
			t.Errorf("no skip of %s in:\n%s", label, strings.Join(recorded.lines, "\n"))
		}
	}
	if len(lines()) != 4 {
		t.Errorf("hooks = %v, want only those of bay dock", lines())
	}
}

// A failed after.undock is a warning: the stack is gone, so bay undock still removes the worktree.
func TestUndockGoesOnAfterAFailedAfterUndock(t *testing.T) {
	state, fake, _ := hooked(t, "", "exit 3")
	state, _, lines := builtFrom(t, state, fake)
	state.Worktree.Remove = true
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(lines.lines, func(line string) bool { return strings.HasPrefix(line, "warn: ") }) {
		t.Errorf("no warning in:\n%s", strings.Join(lines.lines, "\n"))
	}
	if _, err := os.Stat(state.Cargo.Dock.Path); err == nil {
		t.Error("the worktree is left")
	}
}

// An item the state file lacks never docked, so bay undock runs none of its commands.
func TestUndockSkipsAnItemTheStateFileLacks(t *testing.T) {
	state, fake, lines := hooked(t, "", "")
	state, _, _ = builtFrom(t, state, fake)
	state.Cargo.Dock.Modes = slices.DeleteFunc(slices.Clone(state.Cargo.Dock.Modes),
		func(mode bay.Mode) bool { return mode.ID == "db" })
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if want := []string{"before-dock-share", "before-share", "after-share", "after-dock"}; !slices.Equal(lines(), want) {
		t.Errorf("hooks = %v, want %v", lines(), want)
	}
}

// The commands write to the two streams Console.Nest gives, which under --quiet are the output and the error stream
// of bay.
func TestCommandsWriteToTheStreamsOfTheConsole(t *testing.T) {
	state, fake, _ := hooked(t, "echo to-out; echo to-err >&2", "")
	state, _, lines := builtFrom(t, state, fake)
	state.Worktree.Remove = true
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if out, errs := lines.out.String(), lines.errs.String(); out != "to-out\n" || errs != "to-err\n" {
		t.Errorf("out %q, errs %q, want to-out on out and to-err on errs", out, errs)
	}
}
