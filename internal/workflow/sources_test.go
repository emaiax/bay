package workflow

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/cargo"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine/enginetest"
)

const sharedConfig = `version: 1
project: shop
base: main
ports: {offset: step, step: 10}
cargo:
  services:
    db: {name: db, ask: [share, fresh, skip], mode: share}
`

// docked adds a worktree of branch on dock with a state file, as bay dock leaves one, and gives its worktree.
func docked(t *testing.T, state *run.State, branch string, dock int, recorded string) bay.Dock {
	t.Helper()
	main := state.Hangar.Repo.MainPath
	project := state.Hangar.ProjectOf(branch)
	path := filepath.Join(main, ".worktrees", project)
	if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", path, "-b", branch).CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(main, ".git", "worktrees", project, "bay"), []byte(recorded), 0o644); err != nil {
		t.Fatal(err)
	}
	docked, err := state.Hangar.Repo.Find(t.Context(), branch, "")
	if err != nil {
		t.Fatal(err)
	}
	return docked
}

// sharing is the shop of sharedConfig, with feat/api on dock 2 running db fresh, and feat/mid on dock 3 sharing db
// from it.
func sharing(t *testing.T, named map[string]string) (*run.State, *enginetest.Fake, *log) {
	t.Helper()
	state, fake, lines := shopWith(t, sharedConfig, nil, nil)
	state.Hooks.Answers = modes{cargo: state.Hangar.Config.Cargo, named: named}
	docked(t, state, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {"db": "fresh"}}`)
	docked(t, state, "feat/mid", 3, `{"branch": "feat/mid", "dock": 3, "offset": 30, "modes": {"db": "share"},
		"sources": {"db": {"from": "feat/api"}}}`)
	docked(t, state, "feat/off", 4, `{"branch": "feat/off", "dock": 4, "offset": 40, "modes": {"db": "skip"}}`)
	fake.Projects = map[string][]enginetest.Container{"shop": {enginetest.Running("shop-db-1", "db")}, "shop-feat-api": {enginetest.Running("shop-feat-api-db-1", "db")}}
	return state, fake, lines
}

func TestDockCreateSharesFromADock(t *testing.T) {
	cases := []struct {
		name, dock string
		want       bay.Source
		line       string
	}{
		{"a dock that runs it fresh", "feat/api", bay.Source{From: "feat/api"}, "db from feat/api"},
		{"by its dock number", "2", bay.Source{From: "feat/api"}, "db from feat/api"},
		{"through a dock that shares it", "feat/mid", bay.Source{From: "feat/api", Via: []string{"feat/mid"}},
			"db from feat/api through feat/mid"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			state, fake, lines := sharing(t, map[string]string{"db": test.dock})
			if err := DockCreate.Run(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			if got := state.Cargo.Dock.Sources["db"]; !slices.Equal(got.Via, test.want.Via) || got.From != test.want.From {
				t.Errorf("source = %+v, want %+v", got, test.want)
			}
			if !lines.has("[cargo resolve sources] 1 share not from main: " + test.line) {
				t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
			}
			if changes := mutations(fake.Calls); !slices.Contains(changes, "Connect shop-feat-x_bay shop-feat-api-db-1 db") {
				t.Errorf("mutating calls = %v, want db of feat/api connected", changes)
			}
			recorded, err := os.ReadFile(filepath.Join(state.Hangar.Repo.MainPath, ".git", "worktrees", "shop-feat-x", "bay"))
			if err != nil || !strings.Contains(string(recorded), `"from": "feat/api"`) {
				t.Errorf("state file %v:\n%s", err, recorded)
			}
		})
	}
}

func TestDockCreateRefusesASourceThatCannotServe(t *testing.T) {
	cases := map[string]string{
		"main":     "db=share@main: main is main. Use db=share",
		"0":        "db=share@0: 0 is main. Use db=share",
		"feat/off": "db=share@feat/off: feat/off does not run db. Share it from a dock that runs it fresh",
		"feat/no":  `db=share@feat/no: no worktree for "feat/no". Run bay ls`,
	}
	for dock, want := range cases {
		state, fake, _ := sharing(t, map[string]string{"db": dock})
		if err := DockCreate.Run(t.Context(), state); err == nil || err.Error() != want {
			t.Errorf("share@%s: err = %v, want %q", dock, err, want)
		}
		if changes := mutations(fake.Calls); len(changes) > 0 {
			t.Errorf("share@%s changed %v", dock, changes)
		}
	}
}

// A chain that ends at a dock no longer there, or no longer running the item, fails and names the dock to reset.
func TestDockCreateRefusesAChainToAGoneSource(t *testing.T) {
	state, _, _ := sharing(t, map[string]string{"db": "feat/stale"})
	docked(t, state, "feat/stale", 5, `{"branch": "feat/stale", "dock": 5, "offset": 50, "modes": {"db": "share"},
		"sources": {"db": {"from": "feat/gone"}}}`)
	want := "db=share@feat/stale: feat/stale shares db from feat/gone, which is no longer docked. Run bay reset feat/stale " +
		"to give it another source"
	if err := DockCreate.Run(t.Context(), state); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

// bay reset of a dock that the chain goes through refuses, and a reset that keeps share keeps the recorded source.
func TestResetSources(t *testing.T) {
	state, _, _ := sharing(t, map[string]string{"db": "feat/mid"})
	api, err := state.Hangar.Repo.Find(t.Context(), "feat/api", "")
	if err != nil {
		t.Fatal(err)
	}
	state.Worktree.Reset, state.Items.Modes = &api, bay.Modes{{ID: "db", Mode: "share"}}
	want := "db=share@feat/mid: the chain feat/mid → feat/api comes back to feat/api"
	if err := runStep(t.Context(), cargo.ResolveSources, state); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	state, _, _ = sharing(t, nil)
	mid, err := state.Hangar.Repo.Find(t.Context(), "feat/mid", "")
	if err != nil {
		t.Fatal(err)
	}
	state.Worktree.Reset, state.Items.Modes = &mid, bay.Modes{{ID: "db", Mode: "share"}}
	if err := runStep(t.Context(), cargo.ResolveSources, state); err != nil || state.Items.Sources["db"].From != "feat/api" {
		t.Errorf("kept source = %v, %v: want feat/api", state.Items.Sources, err)
	}
	state.Items.Modes = bay.Modes{{ID: "db", Mode: "fresh"}}
	if err := runStep(t.Context(), cargo.ResolveSources, state); err != nil || state.Items.Sources != nil {
		t.Errorf("fresh kept %v, %v: want no source", state.Items.Sources, err)
	}
}

// A plain --inherit db=share on bay reset goes back to main, and the kept source is logged.
func TestResetBackToMain(t *testing.T) {
	state, _, lines := sharing(t, nil)
	mid, err := state.Hangar.Repo.Find(t.Context(), "feat/mid", "")
	if err != nil {
		t.Fatal(err)
	}
	state.Worktree.Reset, state.Items.Modes = &mid, bay.Modes{{ID: "db", Mode: "share"}}
	if err := runStep(t.Context(), cargo.ResolveSources, state); err != nil {
		t.Fatal(err)
	}
	if !lines.has("[cargo resolve sources] 1 share not from main: db from feat/api, kept") {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}
	state.Hooks.Answers = modes{cargo: state.Hangar.Config.Cargo, named: map[string]string{"db": ""}}
	if err := runStep(t.Context(), cargo.ResolveSources, state); err != nil || state.Items.Sources != nil {
		t.Errorf("--inherit db=share kept %v, %v: want main", state.Items.Sources, err)
	}
}

// bay start of a dock whose source no longer runs the item fails, and connects nothing.
func TestDockStartRefusesASourceThatStoppedRunningIt(t *testing.T) {
	state, fake, _ := sharing(t, nil)
	front := docked(t, state, "feat/front", 5, `{"branch": "feat/front", "dock": 5, "offset": 50, "modes": {"db": "share"},
		"sources": {"db": {"from": "feat/off"}}}`)
	state.Cargo = state.Hangar.Load(front)
	want := "db shares from feat/off, which no longer runs it fresh. Run bay reset with another source for db"
	if err := runStep(t.Context(), cargo.ConnectServices, state); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if changes := mutations(fake.Calls); len(changes) > 0 {
		t.Errorf("changed %v", changes)
	}
}

// bay link of a dock connects the container its source made again, and the one already there is no error.
func TestDockLinkReconnectsARecreatedSource(t *testing.T) {
	state, fake, lines := sharing(t, nil)
	mid, err := state.Hangar.Repo.Find(t.Context(), "feat/mid", "")
	if err != nil {
		t.Fatal(err)
	}
	state.Cargo = state.Hangar.Load(mid)
	if err := DockLink.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if !lines.has("[cargo connect services] dock shop-feat-mid_bay to 1 service of feat/api") {
		t.Errorf("first link:\n%s", strings.Join(lines.lines, "\n"))
	}
	lines.lines = nil
	if err := DockLink.Run(t.Context(), state); err != nil || !lines.has(
		"[cargo connect services] dock shop-feat-mid_bay to 1 service of feat/api") {
		t.Errorf("second link = %v:\n%s", err, strings.Join(lines.lines, "\n"))
	}
	// docker compose up --force-recreate in feat/api gives db a new container with the same name, on none of the
	// networks of the docks
	fake.Connected = slices.DeleteFunc(fake.Connected, func(key string) bool { return strings.HasSuffix(key, " shop-feat-api-db-1") })
	fake.Calls = nil
	if err := DockLink.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if changes := mutations(fake.Calls); !slices.Contains(changes, "Connect shop-feat-mid_bay shop-feat-api-db-1 db") {
		t.Errorf("calls = %v, want the new container of feat/api connected", changes)
	}
}

// bay link and bay start of a dock whose source no longer serves the item fail before they change anything, and say
// how to give it another one.
func TestDockLinkRefusesAGoneSource(t *testing.T) {
	cases := map[string]string{
		"feat/gone": "db shares from feat/gone, which is no longer docked. Run bay reset with another source for db",
		"feat/off":  "db shares from feat/off, which no longer runs it fresh. Run bay reset with another source for db",
	}
	for from, want := range cases {
		state, fake, _ := sharing(t, nil)
		front := docked(t, state, "feat/front", 5, `{"branch": "feat/front", "dock": 5, "offset": 50, "modes": {"db": "share"},
			"sources": {"db": {"from": "`+from+`"}}}`)
		for name, flow := range map[string]run.Workflow{"link": DockLink, "start": DockStart} {
			state.Cargo = state.Hangar.Load(front)
			fake.Calls = nil
			if err := flow.Run(t.Context(), state); err == nil || err.Error() != want {
				t.Errorf("%s from %s: err = %v, want %q", name, from, err, want)
			}
			if changes := mutations(fake.Calls); len(changes) > 0 {
				t.Errorf("%s from %s changed %v", name, from, changes)
			}
		}
	}
}

const portsConfig = `version: 1
project: shop
base: main
ports: {offset: step, step: 10}
cargo:
  files:
    dotenv: {name: .env, mode: copy, dotenv: true}
  services:
    db: {name: db, ask: [share, fresh, skip], mode: share}
    cache: {name: cache, mode: share}
`

const portsCompose = `{"name": "shop", "services": {
	"web": {"ports": [{"target": 3000, "published": "13000", "protocol": "tcp"}]},
	"db": {"ports": [{"target": 5432, "published": "15432", "protocol": "tcp"}]},
	"cache": {"ports": [{"target": 6379, "published": "16379", "protocol": "tcp"}]}}}`

// A dock that shares db from feat/api and cache from main reaches db on the ports and the host of feat/api, cache on
// those of main, and runs web on its own.
func TestDockCreateReachesTheSourcePorts(t *testing.T) {
	state, fake, _ := shopWith(t, portsConfig, nil, map[string]string{
		".env": "WEB=http://localhost:13000\nDB=postgres://localhost:15432/shop\nCACHE=redis://localhost:16379\n"})
	state.Hooks.Answers = modes{cargo: state.Hangar.Config.Cargo, named: map[string]string{"db": "feat/api"}}
	docked(t, state, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {"db": "fresh", "cache": "share"}}`)
	fake.Configs = map[string]string{"shop": portsCompose, "shop-feat-x": portsCompose, "shop-feat-api": portsCompose,
		"": `{"name": "shop-feat-x", "services": {"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}],
			"networks": {"default": null, "bay": null}}, "db": {"scale": 0}, "cache": {"scale": 0}}}`}
	fake.Projects = map[string][]enginetest.Container{"shop": {enginetest.Running("shop-cache-1", "cache")}, "shop-feat-api": {enginetest.Running("shop-feat-api-db-1", "db")}}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	env, err := os.ReadFile(filepath.Join(state.Cargo.Dock.Path, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	want := "WEB=http://localhost:13010\nDB=postgres://localhost:15452/shop\nCACHE=redis://localhost:16379\n# bay:begin\n" +
		"COMPOSE_PROJECT_NAME=shop-feat-x\nBAY_HOST=feat-x.shop.localhost\nBAY_PORT_WEB_3000=13010\nBAY_PORT_DB_5432=15452\n" +
		"# bay:end\n"
	if string(env) != want {
		t.Errorf(".env =\n%s\nwant\n%s", env, want)
	}
	links, err := state.Cargo.Links(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	urls := make([]string, len(links))
	for i, link := range links {
		urls[i] = link.Service + " " + link.URL
	}
	if want := []string{"web http://feat-x.shop.localhost:13010", "db http://feat-api.shop.localhost:15452"}; !slices.Equal(urls, want) {
		t.Errorf("links = %v, want %v", urls, want)
	}
}

// With host: true, an http URL takes the host bay print-urls gives its port: the one of the worktree for web, of
// feat/api for db. A database URL and a port shared from main keep localhost.
func TestDockCreateMovesTheHostOfEachWebURL(t *testing.T) {
	config := strings.Replace(portsConfig, "dotenv: true}", "dotenv: true, host: true}", 1)
	state, fake, _ := shopWith(t, config, nil, map[string]string{".env": "WEB=http://localhost:13000\n" +
		"ADMIN=http://localhost:15432\nDB=postgres://localhost:15432/shop\nCACHE=http://localhost:16379\n"})
	state.Hooks.Answers = modes{cargo: state.Hangar.Config.Cargo, named: map[string]string{"db": "feat/api"}}
	docked(t, state, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {"db": "fresh", "cache": "share"}}`)
	fake.Configs = map[string]string{"shop": portsCompose, "shop-feat-x": portsCompose, "shop-feat-api": portsCompose,
		"": `{"name": "shop-feat-x", "services": {"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}],
			"networks": {"default": null, "bay": null}}, "db": {"scale": 0}, "cache": {"scale": 0}}}`}
	fake.Projects = map[string][]enginetest.Container{"shop": {enginetest.Running("shop-cache-1", "cache")}, "shop-feat-api": {enginetest.Running("shop-feat-api-db-1", "db")}}
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	env, err := os.ReadFile(filepath.Join(state.Cargo.Dock.Path, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	want := "WEB=http://feat-x.shop.localhost:13010\nADMIN=http://feat-api.shop.localhost:15452\n" +
		"DB=postgres://localhost:15452/shop\nCACHE=http://localhost:16379\n# bay:begin\n"
	if !strings.HasPrefix(string(env), want) {
		t.Errorf(".env =\n%s\nwant prefix\n%s", env, want)
	}
}

// The port comes from what the source publishes: a source whose files move db reaches it there, and a source that no
// longer runs db fresh leaves main's port.
func TestSourcePortsFollowTheSource(t *testing.T) {
	cases := []struct {
		name, apiState, apiCompose, want string
	}{
		{"its files publish another port", `"db": "fresh", "cache": "share"`,
			strings.Replace(portsCompose, `"15432"`, `"15500"`, 1), "DB=postgres://localhost:15520/shop"},
		{"it no longer runs db fresh", `"db": "share", "cache": "share"`, portsCompose, "DB=postgres://localhost:15432/shop"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			state, fake, _ := shopWith(t, portsConfig, nil, map[string]string{".env": "DB=postgres://localhost:15432/shop\n"})
			api := docked(t, state, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {`+test.apiState+`}}`)
			featX := docked(t, state, "feat/x", 1, `{"branch": "feat/x", "dock": 1, "offset": 10, "modes": {"db": "share", "cache": "share"},
				"sources": {"db": {"from": "feat/api"}}}`)
			fake.Configs = map[string]string{"shop": portsCompose, "shop-feat-x": portsCompose, "shop-feat-api": test.apiCompose}
			if err := os.WriteFile(filepath.Join(featX.Path, ".env"), []byte("DB=postgres://localhost:15432/shop\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			state.Cargo = state.Hangar.Load(featX)
			if err := runStep(t.Context(), cargo.RewriteFiles, state); err != nil {
				t.Fatal(err)
			}
			env, err := os.ReadFile(filepath.Join(featX.Path, ".env"))
			if err != nil || !strings.HasPrefix(string(env), test.want+"\n") {
				t.Errorf(".env of feat/x = %v\n%s\nwant first line %s (feat/api at %s)", err, env, test.want, api.Path)
			}
		})
	}
}

// A dock that shares from main and from a dock says a line for each, after the network connect lines of that source.
func TestCargoConnectServicesNamesEverySource(t *testing.T) {
	state, fake, lines := shopWith(t, `version: 1
project: shop
base: main
ports: {offset: step, step: 10}
cargo:
  services:
    db: {name: db, mode: share}
    s3: {name: s3, mode: share}
`, nil, nil)
	docked(t, state, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {"db": "fresh", "s3": "fresh"}}`)
	mid := docked(t, state, "feat/mid", 3, `{"branch": "feat/mid", "dock": 3, "offset": 30, "modes": {"db": "share", "s3": "share"},
		"sources": {"db": {"from": "feat/api"}}}`)
	state.Cargo = state.Hangar.Load(mid)
	fake.Projects = map[string][]enginetest.Container{"shop": {enginetest.Running("shop-s3-1", "s3")}, "shop-feat-api": {enginetest.Running("shop-feat-api-db-1", "db")}}
	if err := runStep(t.Context(), cargo.ConnectServices, state); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[cargo connect services] dock shop-feat-mid_bay to 1 service of main",
		"[cargo connect services] dock shop-feat-mid_bay to 1 service of feat/api"} {
		if !lines.has(want) {
			t.Errorf("log:\n%s\nwant %s", strings.Join(lines.lines, "\n"), want)
		}
	}
}
