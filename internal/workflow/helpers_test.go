package workflow

import (
	"cmp"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/git"
	"github.com/emaiax/bay/internal/workflow/run"
)

// log records every line, as "step label: line" or "plan: line". With calls set, it also records how many engine
// calls each step had made at its first line. out and errs take the lines of data and the output of the hooks.
type log struct {
	lines     []string
	calls     *[]string
	at        map[string]int
	out, errs strings.Builder
}

func (lines *log) Error(message string) { lines.lines = append(lines.lines, "error: "+message) }

func (lines *log) Warn(message string) { lines.lines = append(lines.lines, "warn: "+message) }

func (lines *log) Info(message string) { lines.lines = append(lines.lines, "info: "+message) }

func (lines *log) Debug(string) {}

func (lines *log) Step(label, message string) {
	if _, ok := lines.at[label]; !ok && lines.calls != nil {
		lines.at[label] = len(*lines.calls)
	}
	lines.lines = append(lines.lines, "["+label+"] "+run.Plain(message))
}

func (lines *log) List(label, summary, _ string, items []string) {
	if summary == "" {
		for _, item := range items {
			lines.Step(label, item)
		}
		return
	}
	lines.Step(label, summary+": "+strings.Join(items, ", "))
}

func (lines *log) Close() {}

func (lines *log) Nest(string) (io.Writer, io.Writer, func()) {
	return &lines.out, &lines.errs, func() {}
}

func (lines *log) Print(line string) error { return run.Puts(&lines.out, line) }

func (lines *log) In() io.Reader { return nil }

func (lines *log) Tilde(path string) string { return path }

func (lines *log) Command(string, string, string) func() { return func() {} }

func (recorded *log) Plan(lines ...string) { recorded.lines = append(recorded.lines, lines...) }

func (lines *log) has(line string) bool { return slices.Contains(lines.lines, line) }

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
func shop(t *testing.T) (*run.State, *enginetest.Fake, *log) {
	t.Helper()
	return shopWith(t, shopConfig, nil, nil)
}

// shopWith is shop with another config, plus files that main commits and files that only main has.
func shopWith(t *testing.T, cfgText string, tracked, local map[string]string) (*run.State, *enginetest.Fake, *log) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	main, origin := filepath.Join(root, "shop"), filepath.Join(root, "origin.git")
	runGit := func(dir string, args ...string) {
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
	runGit(root, "init", "-q", "--bare", origin)
	runGit(main, "init", "-q", "-b", "main")
	runGit(main, "add", ".")
	runGit(main, "commit", "-q", "-m", "first")
	write(local)
	runGit(main, "remote", "add", "origin", origin)
	runGit(main, "push", "-q", "origin", "main")
	cfg, err := config.Load(filepath.Join(main, ".bay.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	repo, err := bay.FindRepo(t.Context(), main, nil)
	if err != nil {
		t.Fatal(err)
	}
	fake := &enginetest.Fake{
		Configs: map[string]string{"shop": mainCompose, "shop-feat-x": mainCompose,
			"": `{"name": "shop-feat-x", "services": {"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}],
				"networks": {"default": null, "bay": null}}, "db": {"scale": 0}}}`},
		Projects: map[string][]enginetest.Container{"shop": {enginetest.Running("shop-db-1", "db")}},
	}
	lines := &log{}
	hangar := &bay.Hangar{Repo: repo, Config: cfg, Engine: fake, Env: map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"}}
	state := &run.State{Hangar: hangar, Console: lines, Worktree: run.Worktree{Branch: "feat/x"}, Hooks: run.Hooks{Answers: modes{cargo: cfg.Cargo}, Free: func(int) bool { return true }}}
	return state, fake, lines
}

// modes gives each item the mode of the config, or of over, and the docks of named.
type modes struct {
	cargo config.CargoManifest
	over  map[string]string
	named map[string]string
}

func (fakeModes modes) Named() map[string]string { return fakeModes.named }

func (fakeModes modes) Modes(map[string][]string) (bay.Modes, error) {
	var list bay.Modes
	for _, item := range fakeModes.cargo {
		list = append(list, bay.Mode{ID: item.ID, Mode: cmp.Or(fakeModes.over[item.ID], item.Mode)})
	}
	return list, nil
}

// mutations are the calls of the fake that change something.
func mutations(calls []string) []string {
	var found []string
	for _, call := range calls {
		name, _, _ := strings.Cut(call, " ")
		if !slices.Contains([]string{"ComposeConfig", "PlainComposeConfig", "RunningServices", "ContainerStates", "ContainerCount", "Containers",
			"Volumes", "VolumeSizes", "ProjectContainers", "ProjectVolumes", "NetworkContainers"}, name) {
			found = append(found, call)
		}
	}
	return found
}

// shareCache is shop with the volume cache in mode share, which web mounts, and db too when dbMounts says so.
func shareCache(t *testing.T, dbMounts bool) (*run.State, *enginetest.Fake, *log) {
	t.Helper()
	cfg := strings.Replace(shopConfig, "  services:", "  volumes:\n    cache: {mode: share}\n  services:", 1)
	state, fake, lines := shopWith(t, cfg, nil, nil)
	cacheDB := "{}"
	if dbMounts {
		cacheDB = `{"volumes": [{"type": "volume", "source": "cache"}]}`
	}
	compose := func(project string) string {
		return `{"name": "` + project + `", "services": {"web": {"volumes": [{"type": "volume", "source": "cache"}]},
			"db": ` + cacheDB + `}, "volumes": {"cache": {"name": "` + project + `_cache"}}}`
	}
	fake.Configs["shop"], fake.Configs["shop-feat-x"] = compose("shop"), compose("shop-feat-x")
	return state, fake, lines
}

// The hangar gives main as the dock on slot 0, and each docked worktree as a dock of its own.
func TestHangarMainAndDocks(t *testing.T) {
	state, fake, _ := shop(t)
	state, _, _ = builtFrom(t, state, fake)
	hangar := state.Hangar
	main, err := hangar.Repo.MainDock(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if main.Path != hangar.Repo.MainPath || main.Slot != bay.MainSlot {
		t.Errorf("main = %+v", main)
	}
	docks, err := hangar.Repo.Docks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(docks) != 1 || docks[0].Branch != "feat/x" || docks[0].Slot != 1 {
		t.Errorf("docks = %+v", docks)
	}
}

// built is shop after a real bay dock feat/x, with a fresh state of the same hangar over the new dock.
func built(t *testing.T) (*run.State, *enginetest.Fake, *log) {
	t.Helper()
	state, fake, _ := shop(t)
	return builtFrom(t, state, fake)
}

// builtFrom is built over another shop.
func builtFrom(t *testing.T, state *run.State, fake *enginetest.Fake) (*run.State, *enginetest.Fake, *log) {
	t.Helper()
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	dock, err := state.Hangar.Dock(t.Context(), "feat/x", state.Hangar.Repo.MainPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := &log{}
	state.Console = lines
	fake.Calls = nil
	fake.Projects["shop-feat-x"] = []enginetest.Container{enginetest.Running("shop-feat-x-web-1", "web")}
	fake.Attached = map[string][]string{"shop-feat-x_bay": {"shop-db-1", "shop-feat-x-web-1"}}
	fake.VolumeList = []string{"shop_db", "shop-feat-x_cache", "shop-feat-x-2_cache"}
	fake.Labeled = map[string][]string{"shop-feat-x": {"renamed", "shop-feat-x_cache"}}
	return &run.State{Hangar: state.Hangar, Console: state.Console, Cargo: state.Hangar.Load(dock)}, fake, lines
}

// fixed answers with the same modes whatever the volumes.
type fixed bay.Modes

func (fixedModes fixed) Modes(map[string][]string) (bay.Modes, error) {
	return bay.Modes(fixedModes), nil
}

func (fixed) Named() map[string]string { return nil }

// resetting is built with the modes and the answer that bay reset gets, and the config Compose reads once the override
// gives db its own port.
func resetting(t *testing.T, state *run.State, fake *enginetest.Fake, answer bool) *string {
	t.Helper()
	state.Hooks.Answers = fixed{{ID: "dotenv", Mode: "copy"}, {ID: "db", Mode: "fresh"}}
	fake.Configs[""] = `{"name": "shop-feat-x", "services": {
		"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}]},
		"db": {"ports": [{"target": 5432, "published": "15442", "protocol": "tcp"}]}}}`
	asked := new(string)
	state.Confirm = func(question string) (bool, error) { *asked = question; return answer, nil }
	return asked
}

func stateOf(t *testing.T, path string) *bay.Record {
	t.Helper()
	state, err := bay.StateFileOf(t.Context(), git.In(path))
	if err != nil {
		t.Fatal(err)
	}
	data, err := state.Read()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func volumeItem(itemID string) cargo.Item {
	return cargo.Item{Kind: cargo.VolumeCargo, ID: itemID, Names: []string{itemID}, Mode: "copy"}
}

// runStep runs one step outside a workflow, under its label as the pipeline gives it
func runStep(ctx context.Context, workflowStep run.WorkflowStep, state *run.State) error {
	state.Label = workflowStep.Label
	return workflowStep.Run(ctx, state)
}

// planStep plans one step outside a workflow, under its label as the pipeline gives it
func planStep(ctx context.Context, workflowStep run.WorkflowStep, state *run.State) error {
	state.Label = workflowStep.Label
	return workflowStep.Plan(ctx, state)
}
