package workflow

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/cargo"
	"github.com/emaiax/bay/internal/workflow/step/dock"
	"github.com/emaiax/bay/internal/workflow/step/worktree"
)

func TestDockCreateDryRunChangesNothing(t *testing.T) {
	state, fake, lines := shop(t)
	state.DryRun = true
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if changes := mutations(fake.Calls); len(changes) != 0 {
		t.Errorf("mutating calls under --dry-run: %v", changes)
	}
	path := filepath.Join(state.Hangar.Repo.MainPath, ".worktrees", "shop-feat-x")
	if _, err := os.Stat(path); err == nil {
		t.Errorf("--dry-run made %s", path)
	}
	if _, err := os.Stat(state.Worktree.Preview); err == nil {
		t.Errorf("the preview %s is left", state.Worktree.Preview)
	}
	for _, line := range []string{"dry run: nothing created", "would add worktree " + path + " from origin/main",
		"[cargo resolve modes] 2 items: [copy] dotenv, [share] db", "would write .env: bay block, 1 port moved, 1 var set", "  localhost:13000 -> localhost:13010",
		"would create network shop-feat-x_bay", "would connect db of main to shop-feat-x_bay"} {
		if !lines.has(line) {
			t.Errorf("plan lacks %q:\n%s", line, strings.Join(lines.lines, "\n"))
		}
	}
	if len(state.Done) != 0 {
		t.Errorf("Done = %v", state.Done)
	}
}

func TestDockCreate(t *testing.T) {
	state, fake, lines := shop(t)
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	path := state.Cargo.Dock.Path
	recorded, err := os.ReadFile(filepath.Join(state.Hangar.Repo.MainPath, ".git", "worktrees", "shop-feat-x", "bay"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(recorded), "{\n  \"branch\": \"feat/x\",\n  \"dock\": 1,\n  \"offset\": 10,\n  \"modes\": {\n"+
		"    \"dotenv\": \"copy\",\n    \"db\": \"share\"\n  },\n  \"base\": ") {
		t.Errorf("state file:\n%s", recorded)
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
	wantCalls := []string{"CreateNetwork shop-feat-x_bay", "Connect shop-feat-x_bay shop-db-1 db"}
	if changes := mutations(fake.Calls); !slices.Equal(changes, wantCalls) {
		t.Errorf("mutating calls = %v, want %v", changes, wantCalls)
	}
	if !lines.has("[cargo connect services] dock shop-feat-x_bay to 1 service of main") {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
	wantDone := []string{"worktree create", "dock write state", "cargo run before", "cargo bring files", "cargo rewrite files",
		"dock write override", "dock check override", "network create", "cargo connect services",
		"cargo copy volumes", "cargo run after"}
	if !slices.Equal(state.Done, wantDone) {
		t.Errorf("Done = %v", state.Done)
	}
}

// The modes are the cargo's: resolve modes lists one line per mode, and no line of the worktree or the state repeats
// them. A config with no cargo has no mode to list
func TestDockCreateListsTheModesUnderTheCargo(t *testing.T) {
	for _, test := range []struct{ name, config, modes string }{
		{"cargo", shopConfig, "[cargo resolve modes] 2 items: [copy] dotenv, [share] db"},
		{"grouped", strings.Replace(shopConfig, "  services:\n", "    tools: {name: .tool-versions, mode: copy}\n  services:\n", 1),
			"[cargo resolve modes] 3 items: [copy] dotenv, tools, [share] db"},
		{"no cargo", "version: 1\nproject: shop\nbase: main\nports: {offset: step, step: 10}\n",
			"[cargo resolve modes] idle: no cargo"},
	} {
		t.Run(test.name, func(t *testing.T) {
			state, _, lines := shopWith(t, test.config, nil, nil)
			if err := WorktreePrepare.Run(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			create := run.Workflow{Name: "create", Steps: []run.Step{worktree.Create, dock.WriteState}}
			if err := create.Run(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{test.modes, "[dock write state] feat/x docked at slot 1"} {
				if !lines.has(want) {
					t.Errorf("want %q in the log:\n%s", want, strings.Join(lines.lines, "\n"))
				}
			}
			for _, line := range lines.lines {
				if !strings.HasPrefix(line, "[cargo resolve modes]") && strings.Contains(line, "=copy") {
					t.Errorf("%q repeats the modes", line)
				}
			}
		})
	}
}

// A pair reads its source, from the branch first, and never the target that main has.
func TestDockCreateBringsAPairOfSourceAndTarget(t *testing.T) {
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
	state, _, lines := shopWith(t, pairConfig, map[string]string{"web/.env.development": "API=http://localhost:13000/api\n",
		"seed.example": "branch\n", "tools.example": "tools\n"},
		map[string]string{"web/.env.development.local": "API=http://personal\n", "seed.example": "main\n"})
	// The summary names the branch of the main worktree.
	if out, err := exec.Command("git", "-C", state.Hangar.Repo.MainPath, "switch", "-q", "-c", "develop").CombinedOutput(); err != nil {
		t.Fatalf("git switch: %v\n%s", err, out)
	}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	main, path := state.Hangar.Repo.MainPath, state.Cargo.Dock.Path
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
		if !lines.has(line) {
			t.Errorf("log lacks %q:\n%s", line, strings.Join(lines.lines, "\n"))
		}
	}
}

// A pair writes a new file, so git must ignore it even without dotenv: bay undock would refuse the worktree.
func TestDockCreateRefusesAPairTargetThatGitTracks(t *testing.T) {
	pairConfig := strings.Replace(shopConfig, "  services:", "    seed: {name: {source: seed.example, target: seed.copy}, mode: copy}\n  services:", 1)
	state, _, _ := shopWith(t, pairConfig, map[string]string{"seed.example": "seed\n"}, nil)
	err := DockCreate.Run(t.Context(), state)
	if err == nil || !strings.HasPrefix(err.Error(), "files: git does not ignore seed.copy, and bay writes only files that git ignores") {
		t.Errorf("err = %v", err)
	}
}

// origin/main versions config as a link out of the worktree, and main has a real config/master.key: bay refuses to
// copy the key through the link
func TestDockCreateRefusesAFilesEntryUnderALinkOut(t *testing.T) {
	cfgText := strings.Replace(shopConfig, "  services:", "    key: {name: config/master.key, mode: copy}\n  services:", 1)
	state, _, _ := shopWith(t, cfgText, map[string]string{".gitignore": ".env\n*.local\n*.key\n"}, nil)
	main := state.Hangar.Repo.MainPath
	leak := filepath.Join(filepath.Dir(main), "leak")
	if err := os.Mkdir(leak, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", main, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.Symlink(leak, filepath.Join(main, "config")); err != nil {
		t.Fatal(err)
	}
	runGit("add", "config")
	runGit("commit", "-q", "-m", "link")
	runGit("push", "-q", "origin", "main")
	if err := os.Remove(filepath.Join(main, "config")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(main, "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(main, "config", "master.key"), []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := DockCreate.Run(t.Context(), state)
	if err == nil || !strings.Contains(err.Error(), "files: cannot write config/master.key in the worktree") {
		t.Errorf("err = %v, want one that names config/master.key", err)
	}
	if _, err := os.Lstat(filepath.Join(leak, "master.key")); err == nil {
		t.Error("bay wrote master.key out of the worktree")
	}
}

// The dotenv of the worktree keeps the mode of the file it comes from, so a 0600 .env with a password stays 0600
func TestDockCreateKeepsTheModeOfADotenv(t *testing.T) {
	state, _, _ := shop(t)
	if err := os.Chmod(filepath.Join(state.Hangar.Repo.MainPath, ".env"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(state.Cargo.Dock.Path, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf(".env of the worktree is %v, want 0600", info.Mode().Perm())
	}
}

func TestDockCreateKeepsAFailedWorktreeWithTheHint(t *testing.T) {
	state, fake, _ := shop(t)
	fake.Configs[""] = mainCompose
	err := DockRun.Run(t.Context(), state)
	if err == nil {
		t.Fatal("no error")
	}
	want := "Compose does not read docker-compose.override.yml:\nthe project is shop, not shop-feat-x: a COMPOSE_PROJECT_NAME " +
		"in .env, or a Compose that ignores name: in an override\n"
	if !strings.HasPrefix(err.Error(), want) {
		t.Errorf("err = %v", err)
	}
	suffix := "\nDone: worktree create, dock write state, cargo run before, cargo bring files, cargo rewrite files, dock write override\n" +
		"The worktree stays for diagnosis. Run bay undock feat/x --remove-worktree --force"
	if !strings.HasSuffix(err.Error(), suffix) || strings.Count(err.Error(), "The worktree stays") != 1 {
		t.Errorf("err = %v", err)
	}
}

func TestDockCreateStartsAStoppedSharedService(t *testing.T) {
	state, fake, _ := shop(t)
	delete(fake.Projects, "shop")
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(fake.Calls, "ComposeUp shop "+state.Hangar.Repo.MainPath+" db") {
		t.Errorf("calls = %v", fake.Calls)
	}
	state, fake, _ = shop(t)
	delete(fake.Projects, "shop")
	state.DryRun = true
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(fake.Calls, "ComposeUp shop "+state.Hangar.Repo.MainPath+" db") {
		t.Errorf("dry run started db: %v", fake.Calls)
	}
}

// A shared service of main stopped while a dock was undocked still names the network of that dock, which is gone: bay
// takes it off before it starts the service, or Docker refuses to start it.
func TestDockCreateDisconnectsAMissingNetworkBeforeItStartsMain(t *testing.T) {
	state, fake, _ := shop(t)
	delete(fake.Projects, "shop")
	fake.Missing = map[string]map[string][]string{"shop": {"shop-feat-old_bay": {"shop-db-1"}}}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	disconnect := slices.Index(fake.Calls, "Disconnect shop-feat-old_bay shop-db-1")
	upAt := slices.Index(fake.Calls, "ComposeUp shop "+state.Hangar.Repo.MainPath+" db")
	if disconnect < 0 || upAt < disconnect {
		t.Errorf("calls = %v", fake.Calls)
	}
}

// A worktree port Compose reads from a var of the worktree .env, written from BAY_PORT_*, is moved already: bay moves
// the port of main, so the override, the links and BAY_PORT_* move it once. A port the branch changed stays its own.
func TestDockCreateMovesAPortOnce(t *testing.T) {
	state, fake, _ := shop(t)
	fake.Configs["shop-feat-x"] = strings.Replace(strings.Replace(mainCompose, `"13000"`, `"13010"`, 1),
		`"15432"`, `"16000"`, 1)
	fake.Configs[""] = `{"name": "shop-feat-x", "services": {
		"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}]},
		"db": {"ports": [{"target": 5432, "published": "16010", "protocol": "tcp"}]}}}`
	state.Hooks.Answers = modes{cargo: config.CargoManifest{{ID: "dotenv", Mode: "copy"}, {ID: "db", Mode: "fresh"}}}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	override, err := os.ReadFile(filepath.Join(state.Cargo.Dock.Path, "docker-compose.override.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(override), `"published":"13010"`) || !strings.Contains(string(override), `"published":"16010"`) {
		t.Errorf("override:\n%s", override)
	}
	links, err := state.Cargo.Links(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 || links[0].URL != "http://feat-x.shop.localhost:13010" {
		t.Errorf("links = %v", links)
	}
	vars, err := state.Cargo.Vars(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(vars, bay.Var{Name: "BAY_PORT_WEB_3000", Value: "13010"}) {
		t.Errorf("vars = %v", vars)
	}
}

// A volume in mode copy that main does not have is not copied, so Docker never makes it empty in main, and db, which
// uses it, keeps running in main.
func TestDockCreateSkipsACopyVolumeMissingInMain(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    cache: {mode: copy}\n    data: {mode: copy}\n  services:", 1)
	volumes := func(project string) string {
		return `{"name": "` + project + `", "services": {"web": {}, "db": {"volumes": [{"type": "volume", "source": "data"}]}},
			"volumes": {"cache": {"name": "` + project +
			`_cache"}, "data": {"name": "` + project + `_data"}}}`
	}
	for _, dryRun := range []bool{false, true} {
		state, fake, lines := shopWith(t, cfg, nil, nil)
		fake.Configs["shop"], fake.Configs["shop-feat-x"] = volumes("shop"), volumes("shop-feat-x")
		fake.VolumeList = []string{"shop_cache"}
		state.DryRun = dryRun
		if err := DockCreate.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		line := "[cargo copy volumes] [fresh] data: not in main"
		var copies []string
		for _, call := range mutations(fake.Calls) {
			if strings.Contains(call, "Volume") || strings.HasPrefix(call, "Stop") || strings.HasPrefix(call, "Start") {
				copies = append(copies, call)
			}
		}
		want := []string{"CreateVolume shop-feat-x_cache shop-feat-x cache", "CopyVolume shop_cache shop-feat-x_cache"}
		if dryRun {
			line, want = "would leave data fresh: not in main", nil
		}
		if !slices.Equal(copies, want) || !lines.has(line) {
			t.Errorf("dry run %v: volume calls %v, want %v; log lacks %q:\n%s", dryRun, copies, want, line,
				strings.Join(lines.lines, "\n"))
		}
	}
}

// A volume in mode share that main does not have stops bay dock before it changes anything, also under --dry-run, and
// before db, a service in mode share that is down, starts in main: Compose would fail on the external volume only at
// the up, after bay made the worktree.
func TestDockCreateRefusesAShareVolumeMissingInMain(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		state, fake, _ := shareCache(t, false)
		delete(fake.Projects, "shop")
		state.DryRun = dryRun
		err := DockRun.Run(t.Context(), state)
		want := "volume shop_cache of main does not exist, so cache cannot share it. Start main once (docker compose up in " +
			"main), or give cache the mode fresh"
		if err == nil || err.Error() != want {
			t.Errorf("dry run %v: err = %v", dryRun, err)
		}
		if changes := mutations(fake.Calls); len(changes) != 0 {
			t.Errorf("dry run %v: mutating calls: %v", dryRun, changes)
		}
		if _, err := os.Stat(filepath.Join(state.Hangar.Repo.MainPath, ".worktrees", "shop-feat-x")); err == nil {
			t.Errorf("dry run %v: the worktree exists", dryRun)
		}
	}
	state, fake, _ := shareCache(t, false)
	fake.VolumeList = []string{"shop_cache"}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
}

// A volume that db, in mode share, mounts in main counts as there: bay starts db in main, and its up makes the volume.
// An external volume does not: Compose never creates it.
func TestDockCreateTakesTheVolumeOfASharedService(t *testing.T) {
	state, fake, _ := shareCache(t, true)
	delete(fake.Projects, "shop")
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(fake.Calls, "ComposeUp shop "+state.Hangar.Repo.MainPath+" db") {
		t.Errorf("calls = %v", fake.Calls)
	}
	state, fake, _ = shareCache(t, true)
	fake.Configs["shop"] = strings.Replace(fake.Configs["shop"], `"name": "shop_cache"`, `"name": "shop_cache", "external": true`, 1)
	if err := DockCreate.Run(t.Context(), state); err == nil || !strings.HasPrefix(err.Error(), "volume shop_cache of main does not exist") {
		t.Errorf("external: err = %v", err)
	}
}

// bay start, bay reset and bay reset --keep-volumes check the volumes in mode share before they change anything.
func TestShareVolumeChecksOfAWorktree(t *testing.T) {
	flows := map[string]run.Workflow{"start": DockStart, "reset": DockReset, "keep volumes": DockResetKeepVolumes}
	for name, flow := range flows {
		state, fake, _ := shareCache(t, false)
		fake.VolumeList = []string{"shop_cache"}
		state, fake, _ = builtFrom(t, state, fake)
		delete(fake.Projects, "shop")
		if name != "start" {
			resetting(t, state, fake, true)
			state.Hooks.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "cache", Mode: "share"}, {ID: "db", Mode: "share"}}
		}
		err := flow.Run(t.Context(), state)
		if err == nil || !strings.HasPrefix(err.Error(), "volume shop_cache of main does not exist") {
			t.Errorf("%s: err = %v", name, err)
		}
		if changes := mutations(fake.Calls); len(changes) != 0 {
			t.Errorf("%s: mutating calls: %v", name, changes)
		}
		// db mounts the volume in main, so bay takes it as there, with the modes each command reads.
		state, fake, _ = shareCache(t, true)
		fake.VolumeList = []string{"shop_cache"}
		state, fake, _ = builtFrom(t, state, fake)
		fake.VolumeList = nil
		if name != "start" {
			state.Items.Modes = bay.Modes{{ID: "dotenv", Mode: "copy"}, {ID: "cache", Mode: "share"}, {ID: "db", Mode: "share"}}
		}
		if err := runStep(t.Context(), cargo.CheckSharedVolumes, state); err != nil {
			t.Errorf("%s, db mounts it: err = %v", name, err)
		}
	}
}

// The stop of the containers of main that use a volume in mode copy, and their start after it, get lines of their
// own, so their calls are not taken for part of the copy of one volume.
func TestDockCreateSaysTheStopAroundACopy(t *testing.T) {
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    data: {mode: copy}\n  services:", 1)
	volumes := func(project string) string {
		return `{"name": "` + project + `", "services": {"web": {}, "db": {"volumes": [{"type": "volume", "source": "data"}]}},
			"volumes": {"data": {"name": "` + project + `_data"}}}`
	}
	state, fake, lines := shopWith(t, cfg, nil, nil)
	fake.Configs["shop"], fake.Configs["shop-feat-x"] = volumes("shop"), volumes("shop-feat-x")
	fake.VolumeList = []string{"shop_data"}
	fake.Projects = map[string][]enginetest.Container{"shop": {enginetest.Running("shop-db-1", "db")}}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	want := []string{"[cargo copy volumes] 1 copied from main",
		"[cargo copy volumes] stop 1 container of main during the copy", "[cargo copy volumes] [stopped] shop-db-1",
		"[cargo copy volumes] [copied] data",
		"[cargo copy volumes] start 1 container of main again", "[cargo copy volumes] [running] shop-db-1"}
	var got []string
	for _, line := range lines.lines {
		if strings.HasPrefix(line, "[cargo copy volumes]") {
			got = append(got, line)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("copy volumes logged %q, want %q", got, want)
	}
}
