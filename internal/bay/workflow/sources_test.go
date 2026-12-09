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
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/worktree"
)

const sharedConfig = `version: 1
project: shop
base: main
ports: {offset: step, step: 10}
cargo:
  services:
    db: {name: db, ask: [share, fresh, skip], mode: share}
`

// docked adds a worktree of branch on dock with a state file, as bay dock leaves one, and gives its checkout.
func docked(t *testing.T, st *bay.State, branch string, dock int, state string) worktree.Checkout {
	t.Helper()
	main := st.Workspace.Repo.Main
	name := worktree.Name(branch)
	path := filepath.Join(main, ".worktrees", "shop-"+name)
	if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", path, "-b", branch).CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(main, ".git", "worktrees", "shop-"+name, "bay"), []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := st.Workspace.Checkouts().Find(t.Context(), branch, "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// sharing is the shop of sharedConfig, with feat/api on dock 2 running db fresh, and feat/mid on dock 3 sharing db
// from it.
func sharing(t *testing.T, named map[string]string) (*bay.State, *enginetest.Fake, *log) {
	t.Helper()
	st, fake, l := shopWith(t, sharedConfig, nil, nil)
	st.Answers = modes{cargo: st.Workspace.Config.Cargo, named: named}
	docked(t, st, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {"db": "fresh"}}`)
	docked(t, st, "feat/mid", 3, `{"branch": "feat/mid", "dock": 3, "offset": 30, "modes": {"db": "share"},
		"sources": {"db": {"from": "feat/api"}}}`)
	docked(t, st, "feat/off", 4, `{"branch": "feat/off", "dock": 4, "offset": 40, "modes": {"db": "skip"}}`)
	fake.RunningIDs = map[string][]string{"shop/db": {"c0ffee"}, "shop-feat-api/db": {"a91"}}
	return st, fake, l
}

func TestBaysDockSharesFromADock(t *testing.T) {
	cases := []struct {
		name, dock string
		want       worktree.Source
		line       string
	}{
		{"a dock that runs it fresh", "feat/api", worktree.Source{From: "feat/api"}, "db from feat/api"},
		{"by its dock number", "2", worktree.Source{From: "feat/api"}, "db from feat/api"},
		{"through a dock that shares it", "feat/mid", worktree.Source{From: "feat/api", Via: []string{"feat/mid"}},
			"db from feat/api through feat/mid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, fake, l := sharing(t, map[string]string{"db": tc.dock})
			if err := BaysDock().Run(t.Context(), st); err != nil {
				t.Fatal(err)
			}
			if got := st.Stack.Checkout.Sources["db"]; !slices.Equal(got.Via, tc.want.Via) || got.From != tc.want.From {
				t.Errorf("source = %+v, want %+v", got, tc.want)
			}
			if !l.has("[cargo resolve sources] 1 share not from main: " + tc.line) {
				t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
			}
			if m := mutations(fake.Calls); !slices.Contains(m, "Connect shop-feat-x_bay a91 db") {
				t.Errorf("mutating calls = %v, want db of feat/api connected", m)
			}
			state, err := os.ReadFile(filepath.Join(st.Workspace.Repo.Main, ".git", "worktrees", "shop-feat-x", "bay"))
			if err != nil || !strings.Contains(string(state), `"from": "feat/api"`) {
				t.Errorf("state file %v:\n%s", err, state)
			}
		})
	}
}

func TestBaysDockRefusesASourceThatCannotServe(t *testing.T) {
	cases := map[string]string{
		"main":     "db=share@main: main is main. Use db=share",
		"0":        "db=share@0: 0 is main. Use db=share",
		"feat/off": "db=share@feat/off: feat/off does not run db. Share it from a dock that runs it fresh",
		"feat/no":  `db=share@feat/no: no worktree for "feat/no". Run bay ls`,
	}
	for dock, want := range cases {
		st, fake, _ := sharing(t, map[string]string{"db": dock})
		if err := BaysDock().Run(t.Context(), st); err == nil || err.Error() != want {
			t.Errorf("share@%s: err = %v, want %q", dock, err, want)
		}
		if m := mutations(fake.Calls); len(m) > 0 {
			t.Errorf("share@%s changed %v", dock, m)
		}
	}
}

// A chain that ends at a dock no longer there, or no longer running the item, fails and names the dock to reset.
func TestBaysDockRefusesAChainToAGoneSource(t *testing.T) {
	st, _, _ := sharing(t, map[string]string{"db": "feat/stale"})
	docked(t, st, "feat/stale", 5, `{"branch": "feat/stale", "dock": 5, "offset": 50, "modes": {"db": "share"},
		"sources": {"db": {"from": "feat/gone"}}}`)
	want := "db=share@feat/stale: feat/stale shares db from feat/gone, which is no longer docked. Run bay reset feat/stale " +
		"to give it another source"
	if err := BaysDock().Run(t.Context(), st); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

// bay reset of a dock that the chain goes through refuses, and a reset that keeps share keeps the recorded source.
func TestResetSources(t *testing.T) {
	st, _, _ := sharing(t, map[string]string{"db": "feat/mid"})
	api, err := st.Workspace.Checkouts().Find(t.Context(), "feat/api", "")
	if err != nil {
		t.Fatal(err)
	}
	st.Reset, st.Modes = &api, worktree.Modes{{ID: "db", Mode: "share"}}
	want := "db=share@feat/mid: the chain feat/mid → feat/api comes back to feat/api"
	if err := (step.CargoResolveSources{}).Run(t.Context(), st); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	st, _, _ = sharing(t, nil)
	mid, err := st.Workspace.Checkouts().Find(t.Context(), "feat/mid", "")
	if err != nil {
		t.Fatal(err)
	}
	st.Reset, st.Modes = &mid, worktree.Modes{{ID: "db", Mode: "share"}}
	if err := (step.CargoResolveSources{}).Run(t.Context(), st); err != nil || st.Sources["db"].From != "feat/api" {
		t.Errorf("kept source = %v, %v: want feat/api", st.Sources, err)
	}
	st.Modes = worktree.Modes{{ID: "db", Mode: "fresh"}}
	if err := (step.CargoResolveSources{}).Run(t.Context(), st); err != nil || st.Sources != nil {
		t.Errorf("fresh kept %v, %v: want no source", st.Sources, err)
	}
}

// A plain --inherit db=share on bay reset goes back to main, and the kept source is logged.
func TestResetBackToMain(t *testing.T) {
	st, _, l := sharing(t, nil)
	mid, err := st.Workspace.Checkouts().Find(t.Context(), "feat/mid", "")
	if err != nil {
		t.Fatal(err)
	}
	st.Reset, st.Modes = &mid, worktree.Modes{{ID: "db", Mode: "share"}}
	if err := (step.CargoResolveSources{}).Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !l.has("[cargo resolve sources] 1 share not from main: db from feat/api, kept") {
		t.Errorf("log:\n%s", strings.Join(l.lines, "\n"))
	}
	st.Answers = modes{cargo: st.Workspace.Config.Cargo, named: map[string]string{"db": ""}}
	if err := (step.CargoResolveSources{}).Run(t.Context(), st); err != nil || st.Sources != nil {
		t.Errorf("--inherit db=share kept %v, %v: want main", st.Sources, err)
	}
}

// bay start of a dock whose source no longer runs the item fails, and connects nothing.
func TestBaysStartRefusesASourceThatStoppedRunningIt(t *testing.T) {
	st, fake, _ := sharing(t, nil)
	front := docked(t, st, "feat/front", 5, `{"branch": "feat/front", "dock": 5, "offset": 50, "modes": {"db": "share"},
		"sources": {"db": {"from": "feat/off"}}}`)
	st.Stack = st.Workspace.StackFor(front, "")
	want := "db shares from feat/off, which no longer runs it fresh. Run bay reset with another source for db"
	if err := (step.CargoConnectServices{}).Run(t.Context(), st); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if m := mutations(fake.Calls); len(m) > 0 {
		t.Errorf("changed %v", m)
	}
}

// bay link of a dock connects the container its source made again, and the one already there is no error.
func TestBaysLinkReconnectsARecreatedSource(t *testing.T) {
	st, fake, l := sharing(t, nil)
	mid, err := st.Workspace.Checkouts().Find(t.Context(), "feat/mid", "")
	if err != nil {
		t.Fatal(err)
	}
	st.Stack = st.Workspace.StackFor(mid, "")
	if err := BaysLink().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if !l.has("[cargo connect services] dock shop-feat-mid_bay to 1 service of feat/api") {
		t.Errorf("first link:\n%s", strings.Join(l.lines, "\n"))
	}
	l.lines = nil
	if err := BaysLink().Run(t.Context(), st); err != nil || !l.has(
		"[cargo connect services] dock shop-feat-mid_bay to 1 service of feat/api") {
		t.Errorf("second link = %v:\n%s", err, strings.Join(l.lines, "\n"))
	}
	// docker compose up --force-recreate in feat/api gives db a new container, on none of the networks of the docks.
	fake.RunningIDs["shop-feat-api/db"] = []string{"b72"}
	fake.Calls = nil
	if err := BaysLink().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	if m := mutations(fake.Calls); !slices.Contains(m, "Connect shop-feat-mid_bay b72 db") {
		t.Errorf("calls = %v, want the new container of feat/api connected", m)
	}
}

// bay link and bay start of a dock whose source no longer serves the item fail before they change anything, and say
// how to give it another one.
func TestBaysLinkRefusesAGoneSource(t *testing.T) {
	cases := map[string]string{
		"feat/gone": "db shares from feat/gone, which is no longer docked. Run bay reset with another source for db",
		"feat/off":  "db shares from feat/off, which no longer runs it fresh. Run bay reset with another source for db",
	}
	for from, want := range cases {
		st, fake, _ := sharing(t, nil)
		front := docked(t, st, "feat/front", 5, `{"branch": "feat/front", "dock": 5, "offset": 50, "modes": {"db": "share"},
			"sources": {"db": {"from": "`+from+`"}}}`)
		for name, flow := range map[string]func() workflow{"link": BaysLink, "start": BaysStart} {
			st.Stack = st.Workspace.StackFor(front, "")
			fake.Calls = nil
			if err := flow().Run(t.Context(), st); err == nil || err.Error() != want {
				t.Errorf("%s from %s: err = %v, want %q", name, from, err, want)
			}
			if m := mutations(fake.Calls); len(m) > 0 {
				t.Errorf("%s from %s changed %v", name, from, m)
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
func TestBaysDockReachesTheSourcePorts(t *testing.T) {
	st, fake, _ := shopWith(t, portsConfig, nil, map[string]string{
		".env": "WEB=http://localhost:13000\nDB=postgres://localhost:15432/shop\nCACHE=redis://localhost:16379\n"})
	st.Answers = modes{cargo: st.Workspace.Config.Cargo, named: map[string]string{"db": "feat/api"}}
	docked(t, st, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {"db": "fresh", "cache": "share"}}`)
	fake.Configs = map[string]string{"shop": portsCompose, "shop-feat-x": portsCompose, "shop-feat-api": portsCompose,
		"": `{"name": "shop-feat-x", "services": {"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}],
			"networks": {"default": null, "bay": null}}, "db": {"scale": 0}, "cache": {"scale": 0}}}`}
	fake.RunningIDs = map[string][]string{"shop/cache": {"c0ffee"}, "shop-feat-api/db": {"a91"}}
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	env, err := os.ReadFile(filepath.Join(st.Stack.Path(), ".env"))
	if err != nil {
		t.Fatal(err)
	}
	want := "WEB=http://localhost:13010\nDB=postgres://localhost:15452/shop\nCACHE=redis://localhost:16379\n# bay:begin\n" +
		"COMPOSE_PROJECT_NAME=shop-feat-x\nBAY_HOST=feat-x.shop.localhost\nBAY_PORT_WEB_3000=13010\nBAY_PORT_DB_5432=15452\n" +
		"# bay:end\n"
	if string(env) != want {
		t.Errorf(".env =\n%s\nwant\n%s", env, want)
	}
	links, err := st.Stack.Links(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	urls := make([]string, len(links))
	for i, l := range links {
		urls[i] = l.Service + " " + l.URL
	}
	if want := []string{"web http://feat-x.shop.localhost:13010", "db http://feat-api.shop.localhost:15452"}; !slices.Equal(urls, want) {
		t.Errorf("links = %v, want %v", urls, want)
	}
}

// With host: true, an http URL takes the host bay print-urls gives its port: the one of the worktree for web, of
// feat/api for db. A database URL and a port shared from main keep localhost.
func TestBaysDockMovesTheHostOfEachWebURL(t *testing.T) {
	config := strings.Replace(portsConfig, "dotenv: true}", "dotenv: true, host: true}", 1)
	st, fake, _ := shopWith(t, config, nil, map[string]string{".env": "WEB=http://localhost:13000\n" +
		"ADMIN=http://localhost:15432\nDB=postgres://localhost:15432/shop\nCACHE=http://localhost:16379\n"})
	st.Answers = modes{cargo: st.Workspace.Config.Cargo, named: map[string]string{"db": "feat/api"}}
	docked(t, st, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {"db": "fresh", "cache": "share"}}`)
	fake.Configs = map[string]string{"shop": portsCompose, "shop-feat-x": portsCompose, "shop-feat-api": portsCompose,
		"": `{"name": "shop-feat-x", "services": {"web": {"ports": [{"target": 3000, "published": "13010", "protocol": "tcp"}],
			"networks": {"default": null, "bay": null}}, "db": {"scale": 0}, "cache": {"scale": 0}}}`}
	fake.RunningIDs = map[string][]string{"shop/cache": {"c0ffee"}, "shop-feat-api/db": {"a91"}}
	if err := BaysDock().Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	env, err := os.ReadFile(filepath.Join(st.Stack.Path(), ".env"))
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
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, fake, _ := shopWith(t, portsConfig, nil, map[string]string{".env": "DB=postgres://localhost:15432/shop\n"})
			api := docked(t, st, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {`+tc.apiState+`}}`)
			x := docked(t, st, "feat/x", 1, `{"branch": "feat/x", "dock": 1, "offset": 10, "modes": {"db": "share", "cache": "share"},
				"sources": {"db": {"from": "feat/api"}}}`)
			fake.Configs = map[string]string{"shop": portsCompose, "shop-feat-x": portsCompose, "shop-feat-api": tc.apiCompose}
			if err := os.WriteFile(filepath.Join(x.Path, ".env"), []byte("DB=postgres://localhost:15432/shop\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			st.Stack = st.Workspace.StackFor(x, "")
			if err := (step.CargoRewriteFiles{}).Run(t.Context(), st); err != nil {
				t.Fatal(err)
			}
			env, err := os.ReadFile(filepath.Join(x.Path, ".env"))
			if err != nil || !strings.HasPrefix(string(env), tc.want+"\n") {
				t.Errorf(".env of feat/x = %v\n%s\nwant first line %s (feat/api at %s)", err, env, tc.want, api.Path)
			}
		})
	}
}

// A dock that shares from main and from a dock says a line for each, after the network connect lines of that source.
func TestCargoConnectServicesNamesEverySource(t *testing.T) {
	st, fake, l := shopWith(t, `version: 1
project: shop
base: main
ports: {offset: step, step: 10}
cargo:
  services:
    db: {name: db, mode: share}
    s3: {name: s3, mode: share}
`, nil, nil)
	docked(t, st, "feat/api", 2, `{"branch": "feat/api", "dock": 2, "offset": 20, "modes": {"db": "fresh", "s3": "fresh"}}`)
	mid := docked(t, st, "feat/mid", 3, `{"branch": "feat/mid", "dock": 3, "offset": 30, "modes": {"db": "share", "s3": "share"},
		"sources": {"db": {"from": "feat/api"}}}`)
	st.Stack = st.Workspace.StackFor(mid, "")
	fake.RunningIDs = map[string][]string{"shop/s3": {"5e3"}, "shop-feat-api/db": {"a91"}}
	if err := (step.CargoConnectServices{}).Run(t.Context(), st); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[cargo connect services] dock shop-feat-mid_bay to 1 service of main",
		"[cargo connect services] dock shop-feat-mid_bay to 1 service of feat/api"} {
		if !l.has(want) {
			t.Errorf("log:\n%s\nwant %s", strings.Join(l.lines, "\n"), want)
		}
	}
}
