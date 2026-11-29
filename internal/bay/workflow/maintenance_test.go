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
		"would delete branch feat/x with git branch -d"}
	if !slices.Equal(l.lines, want) {
		t.Errorf("plan:\n%s\nwant\n%s", strings.Join(l.lines, "\n"), strings.Join(want, "\n"))
	}
	if _, err := os.Stat(filepath.Join(path, "docker-compose.override.yml")); err != nil {
		t.Error(err)
	}
}

func TestBaysUndock(t *testing.T) {
	st, fake, l := built(t)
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
		t.Errorf("bay undock without --worktree removed the checkout: %v", err)
	}
	checkouts, err := st.Workspace.Checkouts().All(t.Context())
	if err != nil || len(checkouts) != 0 {
		t.Errorf("checkouts = %v, %v", checkouts, err)
	}
	if !l.has("[worktree release] " + path + ": removed the state file and docker-compose.override.yml") {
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
	if err == nil || err.Error() != "feat/x has uncommitted changes:\n?? dirty.txt\n" {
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
	if !l.has("[worktree release] " + path + ": removed the state file and docker-compose.override.yml") {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	data := stateOf(t, path)
	if data == nil || data.Branch != "feat/x" || data.Dock != 1 || data.Base != before.Base {
		t.Fatalf("state = %+v, before %+v", data, before)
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

// A directory of the worktree that became a link out of it: bay reset must not remove the file on the other side.
func TestBaysResetRefusesToDropAFileUnderALinkOut(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "    users: {name: conf/users.local, ask: [share, copy], mode: share}\n  services:", 1)
	shopSt, shopFake, _ := shopWith(t, cfg, nil, map[string]string{"conf/users.local": "alice\n"})
	st, fake, l := builtFrom(t, shopSt, shopFake)
	leak := filepath.Join(filepath.Dir(st.Workspace.Repo.Main), "leak")
	if err := os.MkdirAll(leak, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(leak, "users.local"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(st.Stack.Path(), "conf")
	if err := os.RemoveAll(conf); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(leak, conf); err != nil {
		t.Fatal(err)
	}
	resetting(t, st, fake, true)
	st.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "users", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	err := BaysReset().Run(t.Context(), st)
	if err == nil || !strings.Contains(err.Error(), "files: cannot write conf/users.local in the worktree") {
		t.Errorf("err = %v\n%s", err, strings.Join(l.lines, "\n"))
	}
	if _, err := os.Stat(filepath.Join(leak, "users.local")); err != nil {
		t.Errorf("bay removed the file out of the worktree: %v", err)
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

// Stop and remove print their line before Compose runs, so on a terminal the project heads the screen of Compose.
func TestContainersSayTheProjectBeforeCompose(t *testing.T) {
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
			if !ok || compose < 0 || at > compose {
				t.Errorf("first line after %d calls, %s is call %d: %v", at, tc.call, compose, fake.Calls)
			}
		})
	}
}
