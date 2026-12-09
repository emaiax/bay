package workflow

import (
	"cmp"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/step"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/worktree"
)

// log records every line, as "step label: line" or "plan: line". With calls set, it also records how many engine
// calls each step had made at its first line.
type log struct {
	lines []string
	calls *[]string
	at    map[string]int
}

func (l *log) Error(m string) { l.lines = append(l.lines, "error: "+m) }
func (l *log) Warn(m string)  { l.lines = append(l.lines, "warn: "+m) }
func (l *log) Info(m string)  { l.lines = append(l.lines, "info: "+m) }
func (l *log) Debug(string)   {}
func (l *log) Step(label, m string) {
	if _, ok := l.at[label]; !ok && l.calls != nil {
		l.at[label] = len(*l.calls)
	}
	l.lines = append(l.lines, "["+label+"] "+bay.Plain(m))
}
func (l *log) List(label, summary, _ string, items []string) {
	if summary == "" {
		for _, item := range items {
			l.Step(label, item)
		}
		return
	}
	l.Step(label, summary+": "+strings.Join(items, ", "))
}
func (l *log) Close()                                {}
func (l *log) Nest(string) (io.Writer, func())       { return nil, func() {} }
func (l *log) Command(string, string, string) func() { return func() {} }
func (l *log) Plan(lines ...string)                  { l.lines = append(l.lines, lines...) }
func (l *log) has(line string) bool                  { return slices.Contains(l.lines, line) }

const shopConfig = `version: 1
project: shop
base: main
ports: {offset: step, step: 10}
cargo:
  files:
    dotenv: {name: .env, mode: copy, dotenv: true, vars: {API: "http://$BAY_HOST:$BAY_PORT_WEB_3000"}}
  services:
    db: {name: db, mode: share}
`

const mainCompose = `{"name": "shop", "services": {
	"web": {"ports": [{"target": 3000, "published": "13000", "protocol": "tcp"}]},
	"db": {"ports": [{"target": 5432, "published": "15432", "protocol": "tcp"}]}}}`

// shop is a repo with an origin, a config and a compose file, the state of bay dock feat/x over it, and the fake
// engine, whose plain config is what Compose reads once the override is there.
func shop(t *testing.T) (*bay.State, *enginetest.Fake, *log) {
	t.Helper()
	return shopWith(t, shopConfig, nil, nil)
}

// shopWith is shop with another config, plus files that main commits and files that only main has.
func shopWith(t *testing.T, cfgText string, tracked, local map[string]string) (*bay.State, *enginetest.Fake, *log) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	main, origin := filepath.Join(root, "shop"), filepath.Join(root, "origin.git")
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.MkdirAll(main, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(files map[string]string) {
		t.Helper()
		for name, body := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(main, name)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(main, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write(map[string]string{".bay.yaml": cfgText, "docker-compose.yml": "services: {}\n", ".gitignore": ".env\n*.local\n",
		".env": "WEB=http://localhost:13000\n"})
	write(tracked)
	git(root, "init", "-q", "--bare", origin)
	git(main, "init", "-q", "-b", "main")
	git(main, "add", ".")
	git(main, "commit", "-q", "-m", "first")
	write(local)
	git(main, "remote", "add", "origin", origin)
	git(main, "push", "-q", "origin", "main")
	cfg, err := config.Load(filepath.Join(main, ".bay.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	repo, err := worktree.FindRepo(t.Context(), main)
	if err != nil {
		t.Fatal(err)
	}
	fake := &enginetest.Fake{
		Configs: map[string]string{"shop": mainCompose, "shop-feat-x": mainCompose,
			"": `{"name": "shop-feat-x", "services": {"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}],
				"networks": {"default": null, "bay": null}}, "db": {"scale": 0}}}`},
		RunningIDs: map[string][]string{"shop/db": {"c0ffee"}},
	}
	l := &log{}
	ws := &bay.Workspace{Repo: repo, Config: cfg, Engine: fake, Env: map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"}, Log: l,
		Out: &strings.Builder{}, Err: &strings.Builder{}}
	st := &bay.State{Workspace: ws, Branch: "feat/x", Answers: modes{cargo: cfg.Cargo}, Free: func(int) bool { return true }}
	return st, fake, l
}

// modes gives each item the mode of the config, or of over, and the docks of named.
type modes struct {
	cargo config.Manifest
	over  map[string]string
	named map[string]string
}

func (m modes) Named() map[string]string { return m.named }

func (m modes) Modes(map[string][]string) (worktree.Modes, error) {
	var list worktree.Modes
	for _, i := range m.cargo {
		list = append(list, worktree.Mode{ID: i.ID, Mode: cmp.Or(m.over[i.ID], i.Mode)})
	}
	return list, nil
}

// mutations are the calls of the fake that change something.
func mutations(calls []string) []string {
	var found []string
	for _, c := range calls {
		name, _, _ := strings.Cut(c, " ")
		if !slices.Contains([]string{"ComposeConfig", "PlainComposeConfig", "Running", "ContainerStates", "ContainerCount", "Containers",
			"Volumes", "VolumeSizes", "ProjectContainers", "ProjectVolumes", "NetworkContainers"}, name) {
			found = append(found, c)
		}
	}
	return found
}

func TestBaysDockDryRunChangesNothing(t *testing.T) {
	st, fake, l := shop(t)
	st.DryRun = true
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if m := mutations(fake.Calls); len(m) != 0 {
		t.Errorf("mutating calls under --dry-run: %v", m)
	}
	path := filepath.Join(st.Workspace.Repo.Main, ".worktrees", "shop-feat-x")
	if _, err := os.Stat(path); err == nil {
		t.Errorf("--dry-run made %s", path)
	}
	if _, err := os.Stat(st.Export); err == nil {
		t.Errorf("the export %s is left", st.Export)
	}
	for _, line := range []string{"dry run: nothing created", "would add worktree " + path + " from origin/main",
		"modes dotenv=copy db=share", "would write .env: bay block, 1 port moved, 1 var set", "  localhost:13000 -> localhost:13010",
		"would create network shop-feat-x_bay", "would connect db of main to shop-feat-x_bay"} {
		if !l.has(line) {
			t.Errorf("plan lacks %q:\n%s", line, strings.Join(l.lines, "\n"))
		}
	}
	if len(st.Done) != 0 {
		t.Errorf("Done = %v", st.Done)
	}
}

func TestBaysDock(t *testing.T) {
	st, fake, l := shop(t)
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	path := st.Stack.Path()
	state, err := os.ReadFile(filepath.Join(st.Workspace.Repo.Main, ".git", "worktrees", "shop-feat-x", "bay"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(state), "{\n  \"branch\": \"feat/x\",\n  \"dock\": 1,\n  \"offset\": 10,\n  \"modes\": {\n"+
		"    \"dotenv\": \"copy\",\n    \"db\": \"share\"\n  },\n  \"base\": ") {
		t.Errorf("state file:\n%s", state)
	}
	env, err := os.ReadFile(filepath.Join(path, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	want := "WEB=http://localhost:13010\nAPI=http://feat-x.shop.localhost:13010\n# bay:begin\nCOMPOSE_PROJECT_NAME=shop-feat-x\n" +
		"BAY_HOST=feat-x.shop.localhost\nBAY_PORT_WEB_3000=13010\n# bay:end\n"
	if string(env) != want {
		t.Errorf(".env =\n%s\nwant\n%s", env, want)
	}
	if _, err := os.Stat(filepath.Join(path, "docker-compose.override.yml")); err != nil {
		t.Error(err)
	}
	wantCalls := []string{"CreateNetwork shop-feat-x_bay", "Connect shop-feat-x_bay c0ffee db"}
	if m := mutations(fake.Calls); !slices.Equal(m, wantCalls) {
		t.Errorf("mutating calls = %v, want %v", m, wantCalls)
	}
	if !l.has("[cargo connect services] dock shop-feat-x_bay to 1 service of main") {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	wantDone := []string{"worktree create", "cargo run before", "cargo bring files", "cargo rewrite files",
		"worktree write override", "worktree check override", "network create", "cargo connect services",
		"cargo copy volumes", "cargo run after"}
	if !slices.Equal(st.Done, wantDone) {
		t.Errorf("Done = %v", st.Done)
	}
}

// A pair reads its source, from the branch first, and never the target that main has.
func TestBaysDockBringsAPairOfSourceAndTarget(t *testing.T) {
	pairConfig := `version: 1
project: shop
base: main
ports: {offset: step, step: 10}
cargo:
  files:
    web-env: {name: {source: web/.env.development, target: web/.env.development.local}, mode: copy, dotenv: true}
    seed: {names: [{source: seed.example, target: seed.local}], mode: copy}
    tools: {name: {source: tools.example, target: tools.local}, mode: share}
  services:
    db: {name: db, mode: share}
`
	st, _, l := shopWith(t, pairConfig, map[string]string{"web/.env.development": "API=http://localhost:13000/api\n",
		"seed.example": "branch\n", "tools.example": "tools\n"},
		map[string]string{"web/.env.development.local": "API=http://personal\n", "seed.example": "main\n"})
	// The summary names the branch of the main checkout.
	if out, err := exec.Command("git", "-C", st.Workspace.Repo.Main, "switch", "-q", "-c", "develop").CombinedOutput(); err != nil {
		t.Fatalf("git switch: %v\n%s", err, out)
	}
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	main, path := st.Workspace.Repo.Main, st.Stack.Path()
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(path, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if got, want := read("web/.env.development.local"), "API=http://localhost:13010/api\n# bay:begin\n"; !strings.HasPrefix(got, want) {
		t.Errorf("web/.env.development.local =\n%s\nwant the prefix\n%s", got, want)
	}
	if got := read("seed.local"); got != "branch\n" {
		t.Errorf("seed.local = %q, want the source of the branch", got)
	}
	if link, err := os.Readlink(filepath.Join(path, "tools.local")); err != nil || link != filepath.Join(main, "tools.example") {
		t.Errorf("tools.local links to %q (%v), want the source of main", link, err)
	}
	for _, line := range []string{"[cargo bring files] from develop to dock feat-x: [copied] seed.local (from seed.example) " +
		"from the worktree, [linked] tools.local (from tools.example)",
		"[cargo rewrite files] bay block in 1 file: web/.env.development.local  :13000 -> :13010"} {
		if !l.has(line) {
			t.Errorf("log lacks %q:\n%s", line, strings.Join(l.lines, "\n"))
		}
	}
}

// A pair writes a new file, so git must ignore it even without dotenv: bay undock would refuse the worktree.
func TestBaysDockRefusesAPairTargetThatGitTracks(t *testing.T) {
	pairConfig := strings.Replace(shopConfig, "  services:", "    seed: {name: {source: seed.example, target: seed.copy}, mode: copy}\n  services:", 1)
	st, _, _ := shopWith(t, pairConfig, map[string]string{"seed.example": "seed\n"}, nil)
	err := BaysDock().Run(t.Context(), st)
	if err == nil || !strings.HasPrefix(err.Error(), "files: git does not ignore seed.copy, and bay writes only files that git ignores") {
		t.Errorf("err = %v", err)
	}
}

func TestBaysDockKeepsAFailedWorktreeWithTheHint(t *testing.T) {
	st, fake, _ := shop(t)
	fake.Configs[""] = mainCompose
	err := BaysRun().Run(t.Context(), st)
	if err == nil {
		t.Fatal("no error")
	}
	want := "Compose does not read docker-compose.override.yml:\nthe project is shop, not shop-feat-x: a COMPOSE_PROJECT_NAME " +
		"in .env, or a Compose that ignores name: in an override\n"
	if !strings.HasPrefix(err.Error(), want) {
		t.Errorf("err = %v", err)
	}
	suffix := "\nDone: worktree create, cargo run before, cargo bring files, cargo rewrite files, worktree write override\n" +
		"The worktree stays for diagnosis. Run bay undock feat/x --remove-worktree --force"
	if !strings.HasSuffix(err.Error(), suffix) || strings.Count(err.Error(), "The worktree stays") != 1 {
		t.Errorf("err = %v", err)
	}
}

func TestBaysDockStartsAStoppedSharedService(t *testing.T) {
	st, fake, _ := shop(t)
	fake.RunningIDs = nil
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(fake.Calls, "ComposeUp shop "+st.Workspace.Repo.Main+" db") {
		t.Errorf("calls = %v", fake.Calls)
	}
	st, fake, _ = shop(t)
	fake.RunningIDs = nil
	st.DryRun = true
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(fake.Calls, "ComposeUp shop "+st.Workspace.Repo.Main+" db") {
		t.Errorf("dry run started db: %v", fake.Calls)
	}
}

// A shared service of main stopped while a dock was undocked still names the network of that dock, which is gone: bay
// takes it off before it starts the service, or Docker refuses to start it.
func TestBaysDockDisconnectsAMissingNetworkBeforeItStartsMain(t *testing.T) {
	st, fake, _ := shop(t)
	fake.RunningIDs = nil
	fake.Missing = map[string]map[string][]string{"shop": {"shop-feat-old_bay": {"shop-db-1"}}}
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	disconnect := slices.Index(fake.Calls, "Disconnect shop-feat-old_bay shop-db-1")
	up := slices.Index(fake.Calls, "ComposeUp shop "+st.Workspace.Repo.Main+" db")
	if disconnect < 0 || up < disconnect {
		t.Errorf("calls = %v", fake.Calls)
	}
}

// A shared container of main that Compose recreates comes back on the networks of main only, so bay start of main puts
// it back on the network of each dock that shares it. Under --dry-run nothing starts, so nothing is connected.
func TestBaysStartOfMainReconnectsTheDocks(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		st, fake, l := shop(t)
		if err := BaysDock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		fake.Connected = nil
		main, err := st.Workspace.Checkouts().Main(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		start := &bay.State{Workspace: st.Workspace, Stack: st.Workspace.StackFor(main, "")}
		start.DryRun = dryRun
		fake.Calls, l.lines = nil, nil
		if err := BaysStart().Run(t.Context(), start); err != nil {
			t.Fatal(err)
		}
		connect := slices.Contains(fake.Calls, "Connect shop-feat-x_bay c0ffee db")
		reconnected := l.has("[containers start] reconnect dock shop-feat-x_bay to main")
		if connect == dryRun || reconnected == dryRun {
			t.Errorf("dry run %v: calls = %v\nlog = %v", dryRun, fake.Calls, l.lines)
		}
	}
}

// The stack is up once Compose returns, so a dock bay cannot reconnect warns and bay start of main still succeeds.
func TestBaysStartOfMainWarnsWhenADockCannotBeReconnected(t *testing.T) {
	st, fake, l := shop(t)
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	main, err := st.Workspace.Checkouts().Main(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	fake.Fail = map[string]error{"Running": errors.New("daemon hiccup")}
	start := &bay.State{Workspace: st.Workspace, Stack: st.Workspace.StackFor(main, "")}
	if err := BaysStart().Run(t.Context(), start); err != nil {
		t.Fatalf("err = %v", err)
	}
	if !l.has("warn: cannot reconnect the shared services of feat/x: daemon hiccup") {
		t.Errorf("log = %v", l.lines)
	}
}

// A worktree port Compose reads from a var of the worktree .env, written from BAY_PORT_*, is moved already: bay moves
// the port of main, so the override, the links and BAY_PORT_* move it once. A port the branch changed stays its own.
func TestBaysDockMovesAPortOnce(t *testing.T) {
	st, fake, _ := shop(t)
	fake.Configs["shop-feat-x"] = strings.Replace(strings.Replace(mainCompose, `"13000"`, `"13010"`, 1),
		`"15432"`, `"16000"`, 1)
	fake.Configs[""] = `{"name": "shop-feat-x", "services": {
		"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}]},
		"db": {"ports": [{"target": 5432, "published": "16010", "protocol": "tcp"}]}}}`
	st.Answers = modes{cargo: config.Manifest{{ID: "dotenv", Mode: "copy"}, {ID: "db", Mode: "fresh"}}}
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	override, err := os.ReadFile(filepath.Join(st.Stack.Path(), "docker-compose.override.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(override), `"published":"13010"`) || !strings.Contains(string(override), `"published":"16010"`) {
		t.Errorf("override:\n%s", override)
	}
	links, err := st.Stack.Links(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 || links[0].URL != "http://feat-x.shop.localhost:13010" {
		t.Errorf("links = %v", links)
	}
	vars, err := st.Stack.Vars(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(vars, worktree.Var{Name: "BAY_PORT_WEB_3000", Value: "13010"}) {
		t.Errorf("vars = %v", vars)
	}
}

// A volume in mode copy that main does not have is not copied, so Docker never makes it empty in main, and db, which
// uses it, keeps running in main.
func TestBaysDockSkipsACopyVolumeMissingInMain(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    cache: {mode: copy}\n    data: {mode: copy}\n  services:", 1)
	volumes := func(project string) string {
		return `{"name": "` + project + `", "services": {"web": {}, "db": {"volumes": [{"type": "volume", "source": "data"}]}},
			"volumes": {"cache": {"name": "` + project +
			`_cache"}, "data": {"name": "` + project + `_data"}}}`
	}
	for _, dryRun := range []bool{false, true} {
		st, fake, l := shopWith(t, cfg, nil, nil)
		fake.Configs["shop"], fake.Configs["shop-feat-x"] = volumes("shop"), volumes("shop-feat-x")
		fake.VolumeList = []string{"shop_cache"}
		st.DryRun = dryRun
		if err := BaysDock().Run(t.Context(), st); err != nil {
			t.Fatal(err)
		}
		line := "[cargo copy volumes] [fresh] data: not in main"
		var copies []string
		for _, c := range mutations(fake.Calls) {
			if strings.Contains(c, "Volume") || strings.HasPrefix(c, "Stop") || strings.HasPrefix(c, "Start") {
				copies = append(copies, c)
			}
		}
		want := []string{"CreateVolume shop-feat-x_cache shop-feat-x cache", "CopyVolume shop_cache shop-feat-x_cache"}
		if dryRun {
			line, want = "would leave data fresh: not in main", nil
		}
		if !slices.Equal(copies, want) || !l.has(line) {
			t.Errorf("dry run %v: volume calls %v, want %v; log lacks %q:\n%s", dryRun, copies, want, line,
				strings.Join(l.lines, "\n"))
		}
	}
}

// shareCache is shop with the volume cache in mode share, which web mounts, and db too when dbMounts says so.
func shareCache(t *testing.T, dbMounts bool) (*bay.State, *enginetest.Fake, *log) {
	t.Helper()
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    cache: {mode: share}\n  services:", 1)
	st, fake, l := shopWith(t, cfg, nil, nil)
	db := "{}"
	if dbMounts {
		db = `{"volumes": [{"type": "volume", "source": "cache"}]}`
	}
	compose := func(project string) string {
		return `{"name": "` + project + `", "services": {"web": {"volumes": [{"type": "volume", "source": "cache"}]},
			"db": ` + db + `}, "volumes": {"cache": {"name": "` + project + `_cache"}}}`
	}
	fake.Configs["shop"], fake.Configs["shop-feat-x"] = compose("shop"), compose("shop-feat-x")
	return st, fake, l
}

// A volume in mode share that main does not have stops bay dock before it changes anything, also under --dry-run, and
// before db, a service in mode share that is down, starts in main: Compose would fail on the external volume only at
// the up, after bay made the worktree.
func TestBaysDockRefusesAShareVolumeMissingInMain(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		st, fake, _ := shareCache(t, false)
		fake.RunningIDs = nil
		st.DryRun = dryRun
		err := BaysRun().Run(t.Context(), st)
		want := "volume shop_cache of main does not exist, so cache cannot share it. Start main once (docker compose up in " +
			"main), or give cache the mode fresh"
		if err == nil || err.Error() != want {
			t.Errorf("dry run %v: err = %v", dryRun, err)
		}
		if m := mutations(fake.Calls); len(m) != 0 {
			t.Errorf("dry run %v: mutating calls: %v", dryRun, m)
		}
		if _, err := os.Stat(filepath.Join(st.Workspace.Repo.Main, ".worktrees", "shop-feat-x")); err == nil {
			t.Errorf("dry run %v: the worktree exists", dryRun)
		}
	}
	st, fake, _ := shareCache(t, false)
	fake.VolumeList = []string{"shop_cache"}
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
}

// A volume that db, in mode share, mounts in main counts as there: bay starts db in main, and its up makes the volume.
// An external volume does not: Compose never creates it.
func TestBaysDockTakesTheVolumeOfASharedService(t *testing.T) {
	st, fake, _ := shareCache(t, true)
	fake.RunningIDs = nil
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(fake.Calls, "ComposeUp shop "+st.Workspace.Repo.Main+" db") {
		t.Errorf("calls = %v", fake.Calls)
	}
	st, fake, _ = shareCache(t, true)
	fake.Configs["shop"] = strings.Replace(fake.Configs["shop"], `"name": "shop_cache"`, `"name": "shop_cache", "external": true`, 1)
	if err := BaysDock().Run(t.Context(), st); err == nil || !strings.HasPrefix(err.Error(), "volume shop_cache of main does not exist") {
		t.Errorf("external: err = %v", err)
	}
}

// bay start, bay reset and bay reset --keep-volumes check the volumes in mode share before they change anything.
func TestShareVolumeChecksOfAWorktree(t *testing.T) {
	flows := map[string]func() workflow{"start": BaysStart, "reset": BaysReset, "keep volumes": BaysResetKeepVolumes}
	for name, flow := range flows {
		st, fake, _ := shareCache(t, false)
		fake.VolumeList = []string{"shop_cache"}
		st, fake, _ = builtFrom(t, st, fake)
		fake.RunningIDs = nil
		if name != "start" {
			resetting(t, st, fake, true)
			st.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "cache", Mode: "share"}, {ID: "db", Mode: "share"}}
		}
		err := flow().Run(t.Context(), st)
		if err == nil || !strings.HasPrefix(err.Error(), "volume shop_cache of main does not exist") {
			t.Errorf("%s: err = %v", name, err)
		}
		if m := mutations(fake.Calls); len(m) != 0 {
			t.Errorf("%s: mutating calls: %v", name, m)
		}
		// db mounts the volume in main, so bay takes it as there, with the modes each command reads.
		st, fake, _ = shareCache(t, true)
		fake.VolumeList = []string{"shop_cache"}
		st, fake, _ = builtFrom(t, st, fake)
		fake.VolumeList = nil
		if name != "start" {
			st.Modes = worktree.Modes{{ID: "dotenv", Mode: "copy"}, {ID: "cache", Mode: "share"}, {ID: "db", Mode: "share"}}
		}
		if err := (step.CargoCheckSharedVolumes{}).Run(t.Context(), st); err != nil {
			t.Errorf("%s, db mounts it: err = %v", name, err)
		}
	}
}

// The up of a worktree runs without the names its .env sets, so the .env that bay wrote wins over the shell of main.
func TestBaysRunUpLeavesTheDotenvToCompose(t *testing.T) {
	st, fake, _ := shop(t)
	if err := BaysRun().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	got := fake.Unset["shop-feat-x"]
	for _, name := range []string{"WEB", "API", "COMPOSE_PROJECT_NAME", "BAY_HOST"} {
		if !slices.Contains(got, name) {
			t.Errorf("unset = %q, want %s in it", got, name)
		}
	}
}

// The stop of the containers of main that use a volume in mode copy, and their start after it, get lines of their
// own, so their calls are not taken for part of the copy of one volume.
func TestBaysDockSaysTheStopAroundACopy(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    data: {mode: copy}\n  services:", 1)
	volumes := func(project string) string {
		return `{"name": "` + project + `", "services": {"web": {}, "db": {"volumes": [{"type": "volume", "source": "data"}]}},
			"volumes": {"data": {"name": "` + project + `_data"}}}`
	}
	st, fake, l := shopWith(t, cfg, nil, nil)
	fake.Configs["shop"], fake.Configs["shop-feat-x"] = volumes("shop"), volumes("shop-feat-x")
	fake.VolumeList = []string{"shop_data"}
	fake.RunningIDs = map[string][]string{"shop/db": {"c0ffee"}}
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	want := []string{"[cargo copy volumes] 1 copied from main",
		"[cargo copy volumes] stop 1 container of main during the copy", "[cargo copy volumes] [copied] data",
		"[cargo copy volumes] start 1 container of main again"}
	var got []string
	for _, line := range l.lines {
		if strings.HasPrefix(line, "[cargo copy volumes]") {
			got = append(got, line)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("copy volumes logged %q, want %q", got, want)
	}
}

// cargo copy volumes says how many volumes it copied from main and how many fresh ones compose up creates, then names
// each one on its own line. A volume in mode share is external, and one that Docker has already is not created.
func TestCargoCopyVolumesNamesCopiedAndFresh(t *testing.T) {
	cases := []struct {
		name, modes string
		have        []string
		want        []string
	}{
		{"copied and fresh", "    data: {mode: copy}\n", []string{"shop_data"}, []string{"1 copied from main, 2 fresh that compose up creates",
			"stop 1 container of main during the copy", "[copied] data", "start 1 container of main again", "[fresh] cache",
			"[fresh] logs"}},
		{"copied alone", "    data: {mode: copy}\n", []string{"shop_data", "shop-feat-x_cache", "shop-feat-x_logs"},
			[]string{"1 copied from main", "stop 1 container of main during the copy", "[copied] data",
				"start 1 container of main again"}},
		{"fresh alone", "    data: {mode: share}\n", nil, []string{"2 fresh that compose up creates", "[fresh] cache",
			"[fresh] logs"}},
		{"none", "    data: {mode: share}\n", []string{"shop-feat-x_cache", "shop-feat-x_logs"}, []string{"skip: no volume"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n"+tc.modes+"  services:", 1)
			volumes := func(project, data string) string {
				return `{"name": "` + project + `", "services": {"web": {}, "db": {"volumes": [{"type": "volume", "source": "data"}]}},
					"volumes": {"cache": {"name": "` + project + `_cache"}, "logs": {"name": "` + project + `_logs"}, ` + data + `}}`
			}
			// As Stack.Compose reads it, with no override: a volume in mode share is not external there.
			worktreeData := `"data": {"name": "shop-feat-x_data"}`
			st, fake, l := shopWith(t, cfg, nil, nil)
			fake.Configs["shop"] = volumes("shop", `"data": {"name": "shop_data"}`)
			fake.Configs["shop-feat-x"] = volumes("shop-feat-x", worktreeData)
			fake.VolumeList = append([]string{"shop_data"}, tc.have...)
			if err := BaysDock().Run(t.Context(), st); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, line := range l.lines {
				if after, ok := strings.CutPrefix(line, "[cargo copy volumes] "); ok {
					got = append(got, after)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("copy volumes logged %q, want %q", got, tc.want)
			}
		})
	}
}

// The fresh volumes only inform: when bay cannot list them, the dock goes on and the step skips.
func TestCargoCopyVolumesGoesOnWithoutTheFreshOnes(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    data: {mode: fresh}\n  services:", 1)
	st, fake, l := shopWith(t, cfg, nil, nil)
	fake.Configs["shop"] = `{"name": "shop", "services": {"web": {}}, "volumes": {"data": {"name": "shop_data"}}}`
	fake.Configs["shop-feat-x"] = `{"name": "shop-feat-x", "services": {"web": {}}, "volumes": {"data": {"name": "shop-feat-x_data"}}}`
	fake.Fail = map[string]error{"Volumes": errors.New("docker volume ls: boom")}
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !l.has("[cargo copy volumes] skip: no volume") {
		t.Errorf("log lacks the skip:\n%s", strings.Join(l.lines, "\n"))
	}
}

// A volume list that cannot be read stops the dock when a volume is in mode copy: bay cannot tell whether main has it.
func TestCargoCopyVolumesStopsWhenItCannotListTheCopies(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    data: {mode: copy}\n  services:", 1)
	st, fake, _ := shopWith(t, cfg, nil, nil)
	fake.Configs["shop"] = `{"name": "shop", "services": {"web": {}}, "volumes": {"data": {"name": "shop_data"}}}`
	fake.Configs["shop-feat-x"] = `{"name": "shop-feat-x", "services": {"web": {}}, "volumes": {"data": {"name": "shop-feat-x_data"}}}`
	boom := errors.New("docker volume ls: boom")
	fake.Fail = map[string]error{"Volumes": boom}
	err := BaysDock().Run(t.Context(), st)
	// CleanupHint adds the cleanup command to the message.
	if err == nil || !strings.Contains(err.Error(), boom.Error()) {
		t.Fatalf("dock = %v, want %v", err, boom)
	}
	for _, c := range mutations(fake.Calls) {
		if strings.HasPrefix(c, "Stop") || strings.HasPrefix(c, "CopyVolume") {
			t.Errorf("dock ran %s after the volume list failed", c)
		}
	}
}
