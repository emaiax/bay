package workflow

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/cargo"
)

func TestDockResetKeepVolumes(t *testing.T) {
	state, fake, lines := built(t)
	state.Hooks.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	fake.Configs[""] = `{"name": "shop-feat-x", "services": {
		"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}]},
		"db": {"ports": [{"target": 5432, "published": "15442", "protocol": "tcp"}]}}}`
	if err := DockResetKeepVolumes.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if !lines.has("[cargo keep modes] db share to fresh") || !lines.has("[dock write state] feat/x docked at slot 1") {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
	stateFile, err := bay.StateFileOf(t.Context(), state.Cargo.Dock.Worktree)
	if err != nil {
		t.Fatal(err)
	}
	data, err := stateFile.Read()
	if err != nil || data == nil || data.Branch != "feat/x" || data.Slot != 1 {
		t.Fatalf("state = %+v, %v", data, err)
	}
	if mode, _ := data.Modes.Get("db"); mode != "fresh" {
		t.Errorf("db = %s", mode)
	}
	if slices.Contains(mutations(fake.Calls), "CreateNetwork shop-feat-x_bay") {
		t.Errorf("an isolated stack got a network: %v", fake.Calls)
	}
}

func TestDockResetKeepVolumesRefusesAMoveOfData(t *testing.T) {
	state, _, _ := built(t)
	state.Hooks.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "db", Mode: "share"}, {ID: "data", Mode: "copy"}}
	state.Hangar.Config.Cargo = append(state.Hangar.Config.Cargo, volumeItem("data"))
	err := DockResetKeepVolumes.Run(t.Context(), state)
	if err == nil || err.Error() != "data goes from nothing to copy, which moves data. Run bay reset feat-x without --keep-volumes" {
		t.Errorf("err = %v", err)
	}
}

func TestDockReset(t *testing.T) {
	state, fake, lines := built(t)
	path, before := state.Cargo.Dock.Path, stateOf(t, state.Cargo.Dock.Path)
	asked := resetting(t, state, fake, true)
	if err := DockReset.Run(t.Context(), state); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(lines.lines, "\n"))
	}
	if *asked != "bay reset removes the containers of feat/x and its volumes shop-feat-x_cache, renamed, then makes them"+
		" again. Go on?" {
		t.Errorf("question = %q", *asked)
	}
	changes := mutations(fake.Calls)
	for _, want := range []string{"ComposeDown shop-feat-x " + path, "RemoveVolume shop-feat-x_cache", "RemoveNetwork shop-feat-x_bay"} {
		if !slices.Contains(changes, want) {
			t.Errorf("no %s in %v", want, changes)
		}
	}
	if !lines.has("[dock release] state file and override of " + filepath.Base(path)) {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
	data := stateOf(t, path)
	if data == nil || data.Branch != "feat/x" || data.Slot != 1 || data.Base != before.Base {
		t.Fatalf("state = %+v, before %+v", data, before)
	}
	// bay reset docks the same worktree again, which bay dock created: the state file still says so.
	if data.Owns == nil || *data.Owns != (bay.Owns{Worktree: true, Branch: true}) {
		t.Errorf("owns = %+v, want what bay dock created", data.Owns)
	}
	if mode, _ := data.Modes.Get("db"); mode != "fresh" {
		t.Errorf("db = %s", mode)
	}
	if _, err := os.Stat(filepath.Join(path, "docker-compose.override.yml")); err != nil {
		t.Errorf("no override after bay reset: %v", err)
	}
}

func TestDockResetDryRunChangesNothing(t *testing.T) {
	state, fake, lines := built(t)
	state.DryRun = true
	asked := resetting(t, state, fake, true)
	if err := DockReset.Run(t.Context(), state); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(lines.lines, "\n"))
	}
	if changes := mutations(fake.Calls); len(changes) != 0 {
		t.Errorf("mutating calls under --dry-run: %v", changes)
	}
	if *asked != "" {
		t.Errorf("asked under --dry-run: %q", *asked)
	}
	if !lines.has("would remove volume shop-feat-x_cache") || !lines.has("would adopt worktree "+state.Cargo.Dock.Path) {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
	if data := stateOf(t, state.Cargo.Dock.Path); data == nil {
		t.Error("no state after --dry-run")
	}
}

func TestDockResetChecks(t *testing.T) {
	state, fake, _ := built(t)
	path := state.Cargo.Dock.Path
	resetting(t, state, fake, false)
	err := DockReset.Run(t.Context(), state)
	if err == nil || err.Error() != "nothing removed. Run bay reset feat/x --yes to reset without a question" {
		t.Errorf("err = %v", err)
	}
	if changes := mutations(fake.Calls); len(changes) != 0 {
		t.Errorf("calls after a no: %v", changes)
	}
	if data := stateOf(t, path); data == nil {
		t.Error("a no removed the state file")
	}
	main, err := state.Hangar.Repo.MainDock(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	state.Cargo = state.Hangar.Load(main)
	if err := DockReset.Run(t.Context(), state); err == nil || err.Error() != "main has no state file: bay reset works on a worktree" {
		t.Errorf("err = %v", err)
	}
}

// A check that fails stops bay reset before it removes anything: here a pair whose target git does not ignore.
func TestDockResetChecksBeforeItRemoves(t *testing.T) {
	state, fake, _ := built(t)
	resetting(t, state, fake, true)
	state.Hangar.Config.Cargo = append(state.Hangar.Config.Cargo, cargo.Item{Kind: cargo.FileCargo, ID: "pair",
		Names: []string{"tracked.txt"}, Sources: []string{".env"}, Mode: "copy"})
	state.Hooks.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "pair", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	if err := DockReset.Run(t.Context(), state); err == nil || !strings.Contains(err.Error(), "tracked.txt") {
		t.Fatalf("err = %v", err)
	}
	if changes := mutations(fake.Calls); len(changes) != 0 {
		t.Errorf("calls after a failed check: %v", changes)
	}
	if data := stateOf(t, state.Cargo.Dock.Path); data == nil {
		t.Error("a failed check removed the state file")
	}
}

// A file of an item new in the config stays as it is: bay never placed it.
func TestDockResetKeepsTheFileOfANewItem(t *testing.T) {
	shopSt, shopFake, _ := shopWith(t, shopConfig, nil, map[string]string{"notes.local": "main\n"})
	state, fake, lines := builtFrom(t, shopSt, shopFake)
	notes := filepath.Join(state.Cargo.Dock.Path, "notes.local")
	if err := os.WriteFile(notes, []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	resetting(t, state, fake, true)
	state.Hangar.Config.Cargo = append(state.Hangar.Config.Cargo, cargo.Item{Kind: cargo.FileCargo, ID: "notes",
		Names: []string{"notes.local"}, Mode: "copy"})
	state.Hooks.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "notes", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	if err := DockReset.Run(t.Context(), state); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(lines.lines, "\n"))
	}
	if body, err := os.ReadFile(notes); err != nil || string(body) != "edited\n" {
		t.Errorf("notes.local = %q, %v", body, err)
	}
}

// A renamed branch keeps its project, and the state file keeps the name the worktree was made with.
func TestDockResetKeepsTheProjectOfARenamedBranch(t *testing.T) {
	state, fake, lines := built(t)
	path := state.Cargo.Dock.Path
	if out, err := exec.Command("git", "-C", path, "branch", "-m", "feat/y").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	dock, err := state.Hangar.Dock(t.Context(), "feat/y", state.Hangar.Repo.MainPath)
	if err != nil {
		t.Fatal(err)
	}
	state.Cargo = state.Hangar.Load(dock)
	resetting(t, state, fake, true)
	if err := DockReset.Run(t.Context(), state); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(lines.lines, "\n"))
	}
	if changes := mutations(fake.Calls); !slices.Contains(changes, "ComposeDown shop-feat-x "+path) {
		t.Errorf("calls = %v", changes)
	}
	if data := stateOf(t, path); data == nil || data.Branch != "feat/x" {
		t.Errorf("state = %+v", data)
	}
	if state.Cargo.Project() != "shop-feat-x" {
		t.Errorf("project = %s", state.Cargo.Project())
	}
}

// A file whose item goes from share to copy becomes a copy: bay reset removes the link, and bay dock copies it.
func TestDockResetReplacesAFileThatChangesMode(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "    users: {name: users.local, ask: [share, copy], mode: share}\n  services:", 1)
	shopSt, shopFake, _ := shopWith(t, cfg, nil, map[string]string{"users.local": "alice\n"})
	state, fake, lines := builtFrom(t, shopSt, shopFake)
	path := filepath.Join(state.Cargo.Dock.Path, "users.local")
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("users.local after bay dock = %v, %v", info, err)
	}
	resetting(t, state, fake, true)
	state.Hooks.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "users", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	if err := DockReset.Run(t.Context(), state); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(lines.lines, "\n"))
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		t.Errorf("users.local after bay reset = %v, %v\n%s", info, err, strings.Join(lines.lines, "\n"))
	}
	if !lines.has("[cargo drop files] users.local: users goes from share to copy") {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
}

// The branch makes conf a link out of the worktree: bay reset refuses to remove users.local through it
func TestDockResetRefusesToDropAFileUnderALinkOut(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "    users: {name: conf/users.local, ask: [share, copy], mode: share}\n  services:", 1)
	shopSt, shopFake, _ := shopWith(t, cfg, nil, map[string]string{"conf/users.local": "alice\n"})
	state, fake, lines := builtFrom(t, shopSt, shopFake)
	leak := filepath.Join(filepath.Dir(state.Hangar.Repo.MainPath), "leak")
	if err := os.MkdirAll(leak, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(leak, "users.local"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(state.Cargo.Dock.Path, "conf")
	if err := os.RemoveAll(conf); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(leak, conf); err != nil {
		t.Fatal(err)
	}
	resetting(t, state, fake, true)
	state.Hooks.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "users", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	err := DockReset.Run(t.Context(), state)
	if err == nil || !strings.Contains(err.Error(), "files: cannot write conf/users.local in the worktree") {
		t.Errorf("err = %v\n%s", err, strings.Join(lines.lines, "\n"))
	}
	if got, err := os.ReadFile(filepath.Join(leak, "users.local")); err != nil || string(got) != "mine\n" {
		t.Errorf("the file out of the worktree = %q, %v, want it kept", got, err)
	}
}
