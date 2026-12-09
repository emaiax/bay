package workflow

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/step"
	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/worktree"
)

// built is shop after a real bay dock feat/x, with a fresh state of the same workspace over the new stack.
func built(t *testing.T) (*bay.State, *enginetest.Fake, *log) {
	t.Helper()
	st, fake, _ := shop(t)
	return builtFrom(t, st, fake)
}

// builtFrom is built over another shop.
func builtFrom(t *testing.T, st *bay.State, fake *enginetest.Fake) (*bay.State, *enginetest.Fake, *log) {
	t.Helper()
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	stack, err := st.Workspace.Stack(t.Context(), "feat/x", st.Workspace.Repo.Main)
	if err != nil {
		t.Fatal(err)
	}
	l := &log{}
	st.Workspace.Log = l
	fake.Calls = nil
	fake.Names = map[string][]string{"shop-feat-x": {"shop-feat-x-web-1"}}
	fake.Attached = map[string][]string{"shop-feat-x_bay": {"shop-db-1", "shop-feat-x-web-1"}}
	fake.VolumeList = []string{"shop_db", "shop-feat-x_cache", "shop-feat-x-2_cache"}
	fake.Labeled = map[string][]string{"shop-feat-x": {"renamed", "shop-feat-x_cache"}}
	return &bay.State{Workspace: st.Workspace, Stack: stack}, fake, l
}

func TestBaysUndockDryRunChangesNothing(t *testing.T) {
	st, fake, l := built(t)
	st.DryRun, st.Worktree = true, true
	if err := BaysUndock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if m := mutations(fake.Calls); len(m) != 0 {
		t.Errorf("mutating calls under --dry-run: %v", m)
	}
	path := st.Stack.Path()
	want := []string{"dry run: nothing removed", "[cargo run before undock] skip: no before command",
		"would run docker compose -p shop-feat-x down --remove-orphans",
		"would remove volume shop-feat-x_cache", "would remove volume renamed",
		"would disconnect shop-db-1 from shop-feat-x_bay", "would remove network shop-feat-x_bay if it exists",
		"[cargo run after undock] skip: no after command", "would remove the state file and docker-compose.override.yml of " + path, "would remove worktree " + path,
		"would delete branch feat/x with git branch -D"}
	if !slices.Equal(l.lines, want) {
		t.Errorf("plan:\n%s\nwant\n%s", strings.Join(l.lines, "\n"), strings.Join(want, "\n"))
	}
	if _, err := os.Stat(filepath.Join(path, "docker-compose.override.yml")); err != nil {
		t.Error(err)
	}
}

func TestBaysUndock(t *testing.T) {
	st, fake, l := built(t)
	st.Keep = true
	path := st.Stack.Path()
	if err := BaysUndock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	want := []string{"ComposeDown shop-feat-x " + path, "RemoveVolume shop-feat-x_cache", "RemoveVolume renamed",
		"Disconnect shop-feat-x_bay shop-db-1", "Disconnect shop-feat-x_bay shop-feat-x-web-1", "RemoveNetwork shop-feat-x_bay"}
	if m := mutations(fake.Calls); !slices.Equal(m, want) {
		t.Errorf("calls = %v\nwant %v", m, want)
	}
	if _, err := os.Stat(filepath.Join(path, "docker-compose.override.yml")); !os.IsNotExist(err) {
		t.Errorf("the override stays: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("bay undock --keep-worktree removed the checkout: %v", err)
	}
	checkouts, err := st.Workspace.Checkouts().All(t.Context())
	if err != nil || len(checkouts) != 0 {
		t.Errorf("checkouts = %v, %v", checkouts, err)
	}
	if !l.has("[worktree release] state file and override of " + filepath.Base(path)) {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}

	released, found, err := st.Workspace.Checkouts().Released(t.Context(), "feat-x")
	if err != nil || !found {
		t.Fatalf("Released = %v, %v", found, err)
	}
	again := &bay.State{Workspace: st.Workspace, Stack: st.Workspace.StackFor(released, ""), Worktree: true}
	if err := BaysUndockReleased().Run(t.Context(), again); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the worktree stays: %v", err)
	}
	if out, _ := exec.Command("git", "-C", st.Workspace.Repo.Main, "branch", "--list", "feat/x").Output(); len(out) != 0 {
		t.Errorf("the branch stays: %s", out)
	}
}

func TestBaysUndockChecks(t *testing.T) {
	st, fake, _ := built(t)
	if err := os.WriteFile(filepath.Join(st.Stack.Path(), "dirty.txt"), nil, 0o666); err != nil {
		t.Fatal(err)
	}
	st.Worktree = true
	err := BaysUndock().Run(t.Context(), st)
	if err == nil || err.Error() != "feat/x has uncommitted changes:\ndirty.txt" {
		t.Errorf("err = %q", err)
	}
	if len(fake.Calls) != 0 {
		t.Errorf("calls after a refused check: %v", fake.Calls)
	}
	main, err := st.Workspace.Checkouts().Main(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	st.Stack = st.Workspace.StackFor(main, "")
	if err := BaysUndock().Run(t.Context(), st); err == nil || err.Error() != "bay undock never removes main" {
		t.Errorf("err = %v", err)
	}
}

func TestBaysResetKeepVolumes(t *testing.T) {
	st, fake, l := built(t)
	st.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	fake.Configs[""] = `{"name": "shop-feat-x", "services": {
		"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}]},
		"db": {"ports": [{"target": 5432, "published": "15442", "protocol": "tcp"}]}}}`
	if err := BaysResetKeepVolumes().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !l.has("[cargo keep modes] db share to fresh") || !l.has("[worktree write state] modes dotenv=copy db=fresh") {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	state, err := worktree.StateOf(t.Context(), st.Stack.Path())
	if err != nil {
		t.Fatal(err)
	}
	data, err := state.Read()
	if err != nil || data == nil || data.Branch != "feat/x" || data.Dock != 1 {
		t.Fatalf("state = %+v, %v", data, err)
	}
	if mode, _ := data.Modes.Get("db"); mode != "fresh" {
		t.Errorf("db = %s", mode)
	}
	if slices.Contains(mutations(fake.Calls), "CreateNetwork shop-feat-x_bay") {
		t.Errorf("an isolated stack got a network: %v", fake.Calls)
	}
}

func TestBaysResetKeepVolumesRefusesAMoveOfData(t *testing.T) {
	st, _, _ := built(t)
	st.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "db", Mode: "share"}, {ID: "data", Mode: "copy"}}
	st.Workspace.Config.Cargo = append(st.Workspace.Config.Cargo, volumeItem("data"))
	err := BaysResetKeepVolumes().Run(t.Context(), st)
	if err == nil || err.Error() != "data goes from nothing to copy, which moves data. Run bay reset feat-x without --keep-volumes" {
		t.Errorf("err = %v", err)
	}
}

// fixed answers with the same modes whatever the volumes.
type fixed worktree.Modes

func (r fixed) Modes(map[string][]string) (worktree.Modes, error) { return worktree.Modes(r), nil }
func (fixed) Named() map[string]string                            { return nil }

// resetting is built with the modes and the answer that bay reset gets, and the config Compose reads once the override
// gives db its own port.
func resetting(t *testing.T, st *bay.State, fake *enginetest.Fake, answer bool) *string {
	t.Helper()
	st.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	fake.Configs[""] = `{"name": "shop-feat-x", "services": {
		"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}]},
		"db": {"ports": [{"target": 5432, "published": "15442", "protocol": "tcp"}]}}}`
	asked := new(string)
	st.Confirm = func(q string) (bool, error) { *asked = q; return answer, nil }
	return asked
}

func stateOf(t *testing.T, path string) *worktree.StateData {
	t.Helper()
	state, err := worktree.StateOf(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	data, err := state.Read()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestBaysReset(t *testing.T) {
	st, fake, l := built(t)
	path, before := st.Stack.Path(), stateOf(t, st.Stack.Path())
	asked := resetting(t, st, fake, true)
	if err := BaysReset().Run(t.Context(), st); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(l.lines, "\n"))
	}
	if *asked != "bay reset removes the containers of feat/x and its volumes shop-feat-x_cache, renamed, then makes them"+
		" again. Go on?" {
		t.Errorf("question = %q", *asked)
	}
	m := mutations(fake.Calls)
	for _, want := range []string{"ComposeDown shop-feat-x " + path, "RemoveVolume shop-feat-x_cache", "RemoveNetwork shop-feat-x_bay"} {
		if !slices.Contains(m, want) {
			t.Errorf("no %s in %v", want, m)
		}
	}
	if !l.has("[worktree release] state file and override of " + filepath.Base(path)) {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	data := stateOf(t, path)
	if data == nil || data.Branch != "feat/x" || data.Dock != 1 || data.Base != before.Base {
		t.Fatalf("state = %+v, before %+v", data, before)
	}
	// bay reset docks the same checkout again, which bay dock created: the state file still says so.
	if data.Owns == nil || *data.Owns != (worktree.Owns{Worktree: true, Branch: true}) {
		t.Errorf("owns = %+v, want what bay dock created", data.Owns)
	}
	if mode, _ := data.Modes.Get("db"); mode != "fresh" {
		t.Errorf("db = %s", mode)
	}
	if _, err := os.Stat(filepath.Join(path, "docker-compose.override.yml")); err != nil {
		t.Errorf("no override after bay reset: %v", err)
	}
}

func TestBaysResetDryRunChangesNothing(t *testing.T) {
	st, fake, l := built(t)
	st.DryRun = true
	asked := resetting(t, st, fake, true)
	if err := BaysReset().Run(t.Context(), st); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(l.lines, "\n"))
	}
	if m := mutations(fake.Calls); len(m) != 0 {
		t.Errorf("mutating calls under --dry-run: %v", m)
	}
	if *asked != "" {
		t.Errorf("asked under --dry-run: %q", *asked)
	}
	if !l.has("would remove volume shop-feat-x_cache") || !l.has("would adopt worktree "+st.Stack.Path()) {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	if data := stateOf(t, st.Stack.Path()); data == nil {
		t.Error("no state after --dry-run")
	}
}

func TestBaysResetChecks(t *testing.T) {
	st, fake, _ := built(t)
	path := st.Stack.Path()
	resetting(t, st, fake, false)
	err := BaysReset().Run(t.Context(), st)
	if err == nil || err.Error() != "nothing removed. Run bay reset feat/x --yes to reset without a question" {
		t.Errorf("err = %v", err)
	}
	if m := mutations(fake.Calls); len(m) != 0 {
		t.Errorf("calls after a no: %v", m)
	}
	if data := stateOf(t, path); data == nil {
		t.Error("a no removed the state file")
	}
	main, err := st.Workspace.Checkouts().Main(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	st.Stack = st.Workspace.StackFor(main, "")
	if err := BaysReset().Run(t.Context(), st); err == nil || err.Error() != "main has no state file: bay reset works on a worktree" {
		t.Errorf("err = %v", err)
	}
}

// A check that fails stops bay reset before it removes anything: here a pair whose target git does not ignore.
func TestBaysResetChecksBeforeItRemoves(t *testing.T) {
	st, fake, _ := built(t)
	resetting(t, st, fake, true)
	st.Workspace.Config.Cargo = append(st.Workspace.Config.Cargo, cargo.Item{Kind: cargo.FileCargo, ID: "pair",
		Names: []string{"tracked.txt"}, Sources: []string{".env"}, Mode: "copy"})
	st.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "pair", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	if err := BaysReset().Run(t.Context(), st); err == nil || !strings.Contains(err.Error(), "tracked.txt") {
		t.Fatalf("err = %v", err)
	}
	if m := mutations(fake.Calls); len(m) != 0 {
		t.Errorf("calls after a failed check: %v", m)
	}
	if data := stateOf(t, st.Stack.Path()); data == nil {
		t.Error("a failed check removed the state file")
	}
}

// A file of an item new in the config stays as it is: bay never placed it.
func TestBaysResetKeepsTheFileOfANewItem(t *testing.T) {
	shopSt, shopFake, _ := shopWith(t, shopConfig, nil, map[string]string{"notes.local": "main\n"})
	st, fake, l := builtFrom(t, shopSt, shopFake)
	notes := filepath.Join(st.Stack.Path(), "notes.local")
	if err := os.WriteFile(notes, []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	resetting(t, st, fake, true)
	st.Workspace.Config.Cargo = append(st.Workspace.Config.Cargo, cargo.Item{Kind: cargo.FileCargo, ID: "notes",
		Names: []string{"notes.local"}, Mode: "copy"})
	st.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "notes", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	if err := BaysReset().Run(t.Context(), st); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(l.lines, "\n"))
	}
	if body, err := os.ReadFile(notes); err != nil || string(body) != "edited\n" {
		t.Errorf("notes.local = %q, %v", body, err)
	}
}

// A renamed branch keeps its project, and the state file keeps the name the worktree was made with.
func TestBaysResetKeepsTheProjectOfARenamedBranch(t *testing.T) {
	st, fake, l := built(t)
	path := st.Stack.Path()
	if out, err := exec.Command("git", "-C", path, "branch", "-m", "feat/y").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	stack, err := st.Workspace.Stack(t.Context(), "feat/y", st.Workspace.Repo.Main)
	if err != nil {
		t.Fatal(err)
	}
	st.Stack = stack
	resetting(t, st, fake, true)
	if err := BaysReset().Run(t.Context(), st); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(l.lines, "\n"))
	}
	if m := mutations(fake.Calls); !slices.Contains(m, "ComposeDown shop-feat-x "+path) {
		t.Errorf("calls = %v", m)
	}
	if data := stateOf(t, path); data == nil || data.Branch != "feat/x" {
		t.Errorf("state = %+v", data)
	}
	if st.Stack.Project() != "shop-feat-x" {
		t.Errorf("project = %s", st.Stack.Project())
	}
}

// A file whose item goes from share to copy becomes a copy: bay reset removes the link, and bay dock copies it.
func TestBaysResetReplacesAFileThatChangesMode(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "    users: {name: users.local, ask: [share, copy], mode: share}\n  services:", 1)
	shopSt, shopFake, _ := shopWith(t, cfg, nil, map[string]string{"users.local": "alice\n"})
	st, fake, l := builtFrom(t, shopSt, shopFake)
	path := filepath.Join(st.Stack.Path(), "users.local")
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("users.local after bay dock = %v, %v", info, err)
	}
	resetting(t, st, fake, true)
	st.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "users", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	if err := BaysReset().Run(t.Context(), st); err != nil {
		t.Fatalf("%v\n%s", err, strings.Join(l.lines, "\n"))
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		t.Errorf("users.local after bay reset = %v, %v\n%s", info, err, strings.Join(l.lines, "\n"))
	}
	if !l.has("[cargo drop files] users.local: users goes from share to copy") {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
}

func volumeItem(id string) cargo.Item {
	return cargo.Item{Kind: cargo.VolumeCargo, ID: id, Names: []string{id}, Mode: "copy"}
}

func TestBaysPrune(t *testing.T) {
	st, _, _ := built(t)
	main, path := st.Workspace.Repo.Main, st.Stack.Path()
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

	list := &bay.State{Workspace: st.Workspace}
	out := st.Workspace.Out.(*strings.Builder)
	if err := BaysPrune().Run(t.Context(), list); err != nil || out.String() != "nothing to prune\n" {
		t.Fatalf("prune before the merge = %q, %v", out, err)
	}
	git(main, "merge", "-q", "--no-ff", "-m", "merge", "feat/x")
	git(main, "push", "-q", "origin", "main")
	out.Reset()
	if err := BaysPrune().Run(t.Context(), list); err != nil || out.String() != "feat/x\n" {
		t.Fatalf("prune = %q, %v", out, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("prune without --yes removed the worktree: %v", err)
	}
	list.Yes = true
	var traced *bay.State
	list.Traced = func(s *bay.State) { traced = s }
	if err := BaysPrune().Run(t.Context(), list); err != nil || len(list.Failed) != 0 {
		t.Fatalf("prune --yes = %v, failed %v", err, list.Failed)
	}
	// .bay.env gets the state of the last removal.
	if traced == nil || traced.Stack.Checkout.Branch != "feat/x" || !traced.Merged || traced.Traced == nil {
		t.Errorf("traced = %+v", traced)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the worktree stays: %v", err)
	}
}

// Stop and remove print their line once Compose ends, with the count of containers: the log fills the bare line it
// printed for Compose to go under.
func TestContainersSayTheirResultAfterCompose(t *testing.T) {
	cases := []struct {
		label, call string
		run         func(*bay.State) error
	}{
		{"containers stop", "ComposeStop", func(st *bay.State) error { return step.ContainersStop{}.Run(t.Context(), st) }},
		{"containers remove", "ComposeDown", func(st *bay.State) error { return BaysUndock().Run(t.Context(), st) }},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			st, fake, l := built(t)
			l.calls, l.at = &fake.Calls, map[string]int{}
			if err := tc.run(st); err != nil {
				t.Fatal(err)
			}
			at, ok := l.at[tc.label]
			compose := slices.IndexFunc(fake.Calls, func(c string) bool { return strings.HasPrefix(c, tc.call+" ") })
			if !ok || compose < 0 || at <= compose {
				t.Errorf("first line after %d calls, %s is call %d: %v", at, tc.call, compose, fake.Calls)
			}
			if want := "[" + tc.label + "] 0 containers of shop-feat-x"; !l.has(want) {
				t.Errorf("log lacks %q:\n%s", want, strings.Join(l.lines, "\n"))
			}
		})
	}
	// A docker that cannot count still stops and removes: the line names the project alone.
	for _, tc := range cases {
		t.Run(tc.label+" without a count", func(t *testing.T) {
			st, fake, l := built(t)
			fake.Fail = map[string]error{"ContainerCount": errors.New("no such object")}
			if err := tc.run(st); err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(fake.Calls, func(c string) bool { return strings.HasPrefix(c, tc.call+" ") }) {
				t.Errorf("no %s: %v", tc.call, fake.Calls)
			}
			if want := "[" + tc.label + "] shop-feat-x"; !l.has(want) {
				t.Errorf("log lacks %q:\n%s", want, strings.Join(l.lines, "\n"))
			}
		})
	}
}

// bay undock removes the worktree that bay dock created and the branch it created, and keeps what was there before.
func TestBaysUndockRemovesWhatDockCreated(t *testing.T) {
	git := func(t *testing.T, dir string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	cases := []struct {
		name                     string
		before                   func(t *testing.T, main string)
		owns                     worktree.Owns
		keepWorktree, keepBranch bool
	}{
		{"a new branch", func(*testing.T, string) {}, worktree.Owns{Worktree: true, Branch: true}, false, false},
		{"a branch of origin", func(t *testing.T, main string) {
			git(t, main, "branch", "feat/x")
			git(t, main, "push", "-q", "origin", "feat/x")
			git(t, main, "branch", "-D", "feat/x")
		}, worktree.Owns{Worktree: true, Branch: true}, false, false},
		{"a local branch", func(t *testing.T, main string) { git(t, main, "branch", "feat/x") },
			worktree.Owns{Worktree: true}, false, true},
		{"a worktree", func(t *testing.T, main string) {
			git(t, main, "worktree", "add", "-q", "-b", "feat/x", filepath.Join(main, ".worktrees", "mine"))
		}, worktree.Owns{}, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, fake, _ := shop(t)
			main := st.Workspace.Repo.Main
			tc.before(t, main)
			st, _, l := builtFrom(t, st, fake)
			if got := st.Stack.Checkout.Owns; got == nil || *got != tc.owns {
				t.Fatalf("owns = %+v, want %+v", got, tc.owns)
			}
			path := st.Stack.Path()
			if err := BaysUndock().Run(t.Context(), st); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); os.IsNotExist(err) == tc.keepWorktree {
				t.Errorf("worktree kept = %v, want %v\n%s", !os.IsNotExist(err), tc.keepWorktree, strings.Join(l.lines, "\n"))
			}
			out, _ := exec.Command("git", "-C", main, "branch", "--list", "feat/x").Output()
			if kept := len(out) != 0; kept != tc.keepBranch {
				t.Errorf("branch kept = %v, want %v\n%s", kept, tc.keepBranch, strings.Join(l.lines, "\n"))
			}
		})
	}
}

// A worktree bay dock created stays when it holds work, with the command that removes it, and so does one whose state
// file does not say who created it.
func TestBaysUndockKeepsWork(t *testing.T) {
	st, _, l := built(t)
	path := st.Stack.Path()
	if err := os.WriteFile(filepath.Join(path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := BaysUndock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the worktree with work went: %v", err)
	}
	want := "warn: feat/x keeps its worktree, which has uncommitted changes. Once that work is safe, run " +
		"bay undock feat/x --remove-worktree"
	if !l.has(want) {
		t.Errorf("log lacks %q:\n%s", want, strings.Join(l.lines, "\n"))
	}

	st, _, _ = built(t)
	path = st.Stack.Path()
	state, err := worktree.StateOf(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	data, err := state.Read()
	if err != nil {
		t.Fatal(err)
	}
	data.Owns = nil
	if err := state.Write(*data); err != nil {
		t.Fatal(err)
	}
	st.Stack.Checkout.Owns = nil
	if err := BaysUndock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("a worktree of a state file from before owns went: %v", err)
	}
}

// With neither flag, bay undock keeps what is not bay's: a branch the user switched to, which it never deletes. It takes
// the files the cargo brought and the commits main had before the dock as no work, and --force takes the worktree with
// its work.
func TestBaysUndockOwnedEdges(t *testing.T) {
	branches := func(t *testing.T, main string) string {
		out, _ := exec.Command("git", "-C", main, "branch", "--list", "feat/x", "feat/y").Output()
		return strings.Join(strings.Fields(string(out)), " ")
	}
	t.Run("a branch switched to", func(t *testing.T) {
		st, _, l := built(t)
		path, main := st.Stack.Path(), st.Workspace.Repo.Main
		if out, err := exec.Command("git", "-C", path, "switch", "-q", "-c", "feat/y").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		st.Stack.Checkout.Branch = "feat/y"
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v", err)
		}
		if got := branches(t, main); got != "feat/x feat/y" {
			t.Errorf("branches = %q, want both kept", got)
		}
		if !l.has("warn: kept branch feat/x, which bay dock created: the worktree was on feat/y. Delete it with git branch -d feat/x") {
			t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
		}
		if !l.has("[worktree remove] [kept] branch feat/y: bay dock created feat/x, not it") {
			t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
		}
	})
	t.Run("a detached HEAD", func(t *testing.T) {
		st, _, l := built(t)
		path, main := st.Stack.Path(), st.Workspace.Repo.Main
		if out, err := exec.Command("git", "-C", path, "checkout", "-q", "--detach").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		st.Stack.Checkout.DetachedAt = "abc1234"
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v", err)
		}
		if got := branches(t, main); got != "feat/x" {
			t.Errorf("branches = %q, want feat/x kept", got)
		}
		if !l.has("warn: kept branch feat/x, which bay dock created: the worktree was on a detached HEAD. Delete it with " +
			"git branch -d feat/x") {
			t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
		}
	})
	t.Run("kept for its work on a branch switched to", func(t *testing.T) {
		st, _, l := built(t)
		path := st.Stack.Path()
		if out, err := exec.Command("git", "-C", path, "switch", "-q", "-c", "feat/y").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		st.Stack.Checkout.Branch = "feat/y"
		if err := os.WriteFile(filepath.Join(path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if !l.has("warn: kept branch feat/x, which bay dock created: the worktree was on feat/y. Delete it with " +
			"git branch -d feat/x") {
			t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
		}
	})
	t.Run("commits of main before the dock", func(t *testing.T) {
		st, fake, _ := shop(t)
		main := st.Workspace.Repo.Main
		if out, err := exec.Command("git", "-C", main, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q",
			"--allow-empty", "-m", "local").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		st, _, l := builtFrom(t, st, fake)
		path := st.Stack.Path()
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v\n%s", err, strings.Join(l.lines, "\n"))
		}
	})
	t.Run("a file the cargo brought", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		st, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "tools\n"})
		st, _, l := builtFrom(t, st, fake)
		path := st.Stack.Path()
		if _, err := os.Stat(filepath.Join(path, "tools.txt")); err != nil {
			t.Fatalf("the cargo brought no tools.txt: %v", err)
		}
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v\n%s", err, strings.Join(l.lines, "\n"))
		}
	})
	t.Run("a file the cargo brought, whose source in main changed after", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		st, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "node 20\n"})
		st, _, l := builtFrom(t, st, fake)
		path := st.Stack.Path()
		if err := os.WriteFile(filepath.Join(st.Workspace.Repo.Main, "tools.txt"), []byte("node 22\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v\n%s", err, strings.Join(l.lines, "\n"))
		}
	})
	t.Run("a file the cargo brought, kept by bay reset --keep-volumes, whose source in main changed after", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		st, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "node 20\n"})
		st, _, _ = builtFrom(t, st, fake)
		path := st.Stack.Path()
		st.Answers = fixed(st.Stack.Checkout.Modes)
		if err := BaysResetKeepVolumes().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(st.Workspace.Repo.Main, "tools.txt"), []byte("node 22\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		stack, err := st.Workspace.Stack(t.Context(), "feat/x", st.Workspace.Repo.Main)
		if err != nil {
			t.Fatal(err)
		}
		if stack.Checkout.Brought["tools.txt"] == "" {
			t.Fatalf("the reset dropped the hash: %v", stack.Checkout.Brought)
		}
		l := &log{}
		st.Workspace.Log = l
		if err := BaysUndock().Run(t.Context(), &bay.State{Workspace: st.Workspace, Stack: stack}); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v\n%s", err, strings.Join(l.lines, "\n"))
		}
	})
	t.Run("a tracked file the cargo lists, edited", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		st, fake, _ := shopWith(t, cfg, map[string]string{"tools.txt": "tools\n"}, nil)
		st, _, l := builtFrom(t, st, fake)
		path := st.Stack.Path()
		if err := os.WriteFile(filepath.Join(path, "tools.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(filepath.Join(path, "tools.txt")); err != nil || string(data) != "mine\n" {
			t.Errorf("the edit went: %q, %v\n%s", data, err, strings.Join(l.lines, "\n"))
		}
	})
	t.Run("a file of the cargo that the user made or edited", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n    notes: {name: notes.txt, mode: copy}\n  services:", 1)
		for name, body := range map[string]string{"tools.txt": "edited\n", "notes.txt": "mine\n"} {
			st, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "tools\n"})
			st, _, l := builtFrom(t, st, fake)
			path := st.Stack.Path()
			if err := os.WriteFile(filepath.Join(path, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := BaysUndock().Run(t.Context(), st); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(path, name)); err != nil || string(data) != body {
				t.Errorf("%s went: %q, %v\n%s", name, data, err, strings.Join(l.lines, "\n"))
			}
		}
	})
	t.Run("kept for its work, then removed as the warning says", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		st, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "tools\n"})
		st, _, l := builtFrom(t, st, fake)
		path := st.Stack.Path()
		notes := filepath.Join(path, "notes.txt")
		if err := os.WriteFile(notes, []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if !l.has("warn: feat/x keeps its worktree, which has uncommitted changes. Once that work is safe, run " +
			"bay undock feat/x --remove-worktree") {
			t.Fatalf("log:\n%s", strings.Join(l.lines, "\n"))
		}
		if err := os.Remove(notes); err != nil {
			t.Fatal(err)
		}
		// main moves on while the worktree waits: the hash of the dock still tells the copy from work.
		if err := os.WriteFile(filepath.Join(st.Workspace.Repo.Main, "tools.txt"), []byte("tools 2\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		released, found, err := st.Workspace.Checkouts().Released(t.Context(), "feat-x")
		if err != nil || !found {
			t.Fatalf("Released = %v, %v", found, err)
		}
		again := &bay.State{Workspace: st.Workspace, Stack: st.Workspace.StackFor(released, ""), Worktree: true}
		if err := BaysUndockReleased().Run(t.Context(), again); err != nil {
			t.Fatalf("the files of the cargo block the removal: %v", err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v", err)
		}
	})
	t.Run("kept for its work on a branch that was there before", func(t *testing.T) {
		st, _, l := built(t)
		st.Stack.Checkout.Owns = &worktree.Owns{Worktree: true}
		if err := os.WriteFile(filepath.Join(st.Stack.Path(), "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		want := "Once that work is safe, run git worktree remove --force "
		if !slices.ContainsFunc(l.lines, func(line string) bool { return strings.Contains(line, want) }) {
			t.Errorf("log lacks %q:\n%s", want, strings.Join(l.lines, "\n"))
		}
	})
	t.Run("--force alone keeps work, with --remove-worktree it goes", func(t *testing.T) {
		st, _, _ := built(t)
		path := st.Stack.Path()
		if err := os.WriteFile(filepath.Join(path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		st.Force = true
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(path, "notes.txt")); err != nil {
			t.Errorf("--force alone took the work: %v", err)
		}
		st, _, _ = built(t)
		path = st.Stack.Path()
		if err := os.WriteFile(filepath.Join(path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		st.Force, st.Worktree = true, true
		if err := BaysUndock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays under --remove-worktree --force: %v", err)
		}
	})
	t.Run("a branch that was there before, under --remove-worktree and prune", func(t *testing.T) {
		for _, merged := range []bool{false, true} {
			st, _, l := built(t)
			main := st.Workspace.Repo.Main
			st.Stack.Checkout.Owns = &worktree.Owns{Worktree: true}
			st.Worktree, st.Merged = true, merged
			if err := BaysUndock().Run(t.Context(), st); err != nil {
				t.Fatal(err)
			}
			if got := branches(t, main); got != "feat/x" {
				t.Errorf("merged %v: branches = %q, want feat/x kept\n%s", merged, got, strings.Join(l.lines, "\n"))
			}
		}
	})
}
