package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/worktree"
)

const answersConfig = `version: 1
project: shop
cargo:
  files:
    env: {name: .env, mode: copy}
  volumes:
    data: {name: db_data, ask: [copy, fresh], mode: copy}
    cache: {name: cache, mode: fresh}
  services:
    db: {name: db, ask: [share, fresh], mode: share}
`

func manifest(t *testing.T) config.Manifest {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".bay.yaml")
	if err := os.WriteFile(path, []byte(answersConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Cargo
}

func modesText(m worktree.Modes) string {
	s := ""
	for _, x := range m {
		s += x.ID + "=" + x.Mode + " "
	}
	return s
}

func TestAnswers(t *testing.T) {
	users := map[string][]string{"db_data": {"db"}, "cache": {"web"}}
	var asked []string
	pick := func(item cargo.Item) (string, error) {
		asked = append(asked, item.ID)
		return item.Mode, nil
	}
	cases := []struct {
		name     string
		inherit  []string
		inherits []string
		kept     map[string]string
		want     string
		asked    string
		err      string
	}{
		{"asks the services first, then skips a volume only main uses", nil, nil, nil, "env=copy data=skip cache=fresh db=share ", "db ", ""},
		{"asks the volume once its service starts here", []string{"db=fresh"}, nil, nil, "env=copy data=copy cache=fresh db=fresh ", "data ", ""},
		{"takes a kept mode over the question", nil, nil, map[string]string{"db": "fresh", "data": "copy"}, "env=copy data=copy cache=fresh db=fresh ", "", ""},
		{"ignores a kept mode the item cannot take", nil, nil, map[string]string{"db": "skip"}, "env=copy data=skip cache=fresh db=share ", "db ", ""},
		{"refuses --inherit with no mode", []string{"db"}, nil, nil, "", "", "--inherit db: use <id>=<mode>"},
		{"refuses an unknown id", []string{"nope=x"}, nil, nil, "", "", "--inherit nope=x: no item has the id nope"},
		{"refuses a mode the item cannot take", []string{"db=skip"}, nil, nil, "", "", "--inherit db=skip: use one of share, fresh"},
		{"splits --inherits at commas", nil, []string{"db=fresh,data=fresh"}, nil, "env=copy data=fresh cache=fresh db=fresh ", "", ""},
		{"merges --inherit and --inherits", []string{"db=fresh"}, []string{"data=fresh", "cache=fresh"}, nil, "env=copy data=fresh cache=fresh db=fresh ", "", ""},
		{"refuses an item set twice in --inherit", []string{"db=fresh", "db=share"}, nil, nil, "", "", "db is set twice: fresh in --inherit and share in --inherit"},
		{"refuses an item set in both flags", []string{"db=fresh"}, []string{"data=copy,db=fresh"}, nil, "", "", "db is set twice: fresh in --inherit and fresh in --inherits"},
		{"refuses an empty item of --inherits", nil, []string{"db=fresh,,data=copy"}, nil, "", "", "--inherits db=fresh,,data=copy: an empty item, use <id>=<mode>[,<id>=<mode>...]"},
		{"refuses an item of --inherits with no mode", nil, []string{"db=fresh,data"}, nil, "", "", "--inherits data: use <id>=<mode>"},
		{"trims the space after a comma", nil, []string{"db=fresh, data=fresh"}, nil, "env=copy data=fresh cache=fresh db=fresh ", "", ""},
		{"names --inherits in the error of a mode", nil, []string{"db=skip"}, nil, "", "", "--inherits db=skip: use one of share, fresh"},
		{"refuses a mode for a volume bay skips", []string{"data=fresh"}, nil, nil, "", "", "--inherit data: only services in mode share or skip use db_data, so bay skips it"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			asked = nil
			a, err := NewAnswers(manifest(t), tc.inherit, tc.inherits, pick, tc.kept)
			var modes worktree.Modes
			if err == nil {
				modes, err = a.Modes(users)
			}
			if tc.err != "" {
				if err == nil || err.Error() != tc.err {
					t.Errorf("err = %v, want %q", err, tc.err)
				}
				return
			}
			if err != nil || modesText(modes) != tc.want || joined(asked) != tc.asked {
				t.Errorf("= %q (asked %v), %v; want %q (asked %q)", modesText(modes), asked, err, tc.want, tc.asked)
			}
		})
	}
}

func joined(list []string) string {
	s := ""
	for _, x := range list {
		s += x + " "
	}
	return s
}

// share@<dock> sets the mode share and names the dock, only on a service item.
func TestAnswersShareFromADock(t *testing.T) {
	pick := func(item cargo.Item) (string, error) { return item.Mode, nil }
	a, err := NewAnswers(manifest(t), []string{"db=share@feat/api"}, nil, pick, nil)
	if err != nil {
		t.Fatal(err)
	}
	modes, err := a.Modes(nil)
	if err != nil {
		t.Fatal(err)
	}
	if mode, _ := modes.Get("db"); mode != "share" || a.Named()["db"] != "feat/api" {
		t.Errorf("db = %s from %q, want share from feat/api", mode, a.Named()["db"])
	}
	if a, _ := NewAnswers(manifest(t), nil, []string{"db=share@2"}, pick, nil); a.Named()["db"] != "2" {
		t.Errorf("--inherits db=share@2 names %q", a.Named()["db"])
	}
	refused := map[string]string{
		"db=share@":        "--inherit db=share@: use db=share@<branch> or db=share@<dock>",
		"data=share@x":     "--inherit data=share@x: share@ takes a service item: volumes and files share from main",
		"env=share@feat/a": "--inherit env=share@feat/a: share@ takes a service item: volumes and files share from main",
	}
	if _, err := NewAnswers(manifest(t), []string{"db=share@feat/api"}, []string{"db=share@feat/api"}, pick, nil); err == nil ||
		err.Error() != "db is set twice: share@feat/api in --inherit and share@feat/api in --inherits" {
		t.Errorf("set twice: err = %v", err)
	}
	for value, want := range refused {
		if _, err := NewAnswers(manifest(t), []string{value}, nil, pick, nil); err == nil || err.Error() != want {
			t.Errorf("%s: err = %v, want %q", value, err, want)
		}
	}
}

// The mode question offers share from main, then each dock that runs db fresh or shares it from a dock that does, by
// dock, with the end of its chain. bay reset starts on the recorded mode and source and never offers a chain through
// the worktree it makes again.
func TestModeChoices(t *testing.T) {
	var db cargo.Item
	for _, item := range manifest(t) {
		if item.ID == "db" {
			db = item
		}
	}
	state := func(dock int, branch, mode, from string, via ...string) worktree.Checkout {
		c := worktree.Checkout{Path: "/shop/" + branch, Branch: branch, Dock: dock, Modes: worktree.Modes{{ID: "db", Mode: mode}}}
		if from != "" || len(via) > 0 {
			c.Sources = worktree.Sources{"db": {From: from, Via: via}}
		}
		return c
	}
	api, mega, plain, web := state(1, "feat/api", "fresh", ""), state(4, "feat/megazord", "share", "feat/api"),
		state(2, "feat/plain", "share", ""), state(3, "feat/web", "fresh", "")
	stale := state(5, "feat/stale", "share", "feat/plain")
	through := state(6, "feat/through", "share", "feat/api", "feat/megazord")
	labels := func(list []Choice) string {
		var s []string
		for _, c := range list {
			s = append(s, c.Label+"="+c.Value)
		}
		return strings.Join(s, ", ")
	}
	cases := []struct {
		name        string
		docks       []worktree.Checkout
		self        *worktree.Checkout
		want, start string
	}{
		{"no source", []worktree.Checkout{plain}, nil, "share from main=share@, fresh=fresh", "share@"},
		{"one source", []worktree.Checkout{plain, api}, nil,
			"share from main=share@, share from dock 1 · feat/api=share@1, fresh=fresh", "share@"},
		{"two sources and a chain", []worktree.Checkout{mega, web, api}, nil, "share from main=share@, " +
			"share from dock 1 · feat/api=share@1, share from dock 3 · feat/web=share@3, " +
			"share from dock 4 · feat/megazord → dock 1=share@4, fresh=fresh", "share@"},
		{"a chain whose end no longer runs it fresh", []worktree.Checkout{plain, stale}, nil,
			"share from main=share@, fresh=fresh", "share@"},
		{"reset starts on the recorded source", []worktree.Checkout{api, mega}, &mega,
			"share from main=share@, share from dock 1 · feat/api=share@1, fresh=fresh", "share@1"},
		{"reset starts on the dock the chain went through", []worktree.Checkout{api, mega, through}, &through,
			"share from main=share@, share from dock 1 · feat/api=share@1, share from dock 4 · feat/megazord → dock 1=share@4, " +
				"fresh=fresh", "share@4"},
		{"reset of a recorded source no longer docked starts on main", []worktree.Checkout{mega}, &mega,
			"share from main=share@, fresh=fresh", "share@"},
		{"reset never offers a chain through itself", []worktree.Checkout{api, mega, through}, &mega,
			"share from main=share@, share from dock 1 · feat/api=share@1, fresh=fresh", "share@1"},
		{"reset of a share from main starts on main", []worktree.Checkout{api, plain}, &plain,
			"share from main=share@, share from dock 1 · feat/api=share@1, fresh=fresh", "share@"},
		{"reset never offers a chain back to itself", []worktree.Checkout{api, mega}, &api,
			"share from main=share@, fresh=fresh", "fresh"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list, start := ModeChoices(db, tc.docks, tc.self)
			if got := labels(list); got != tc.want || start != tc.start {
				t.Errorf("choices = %s, start %s\nwant %s, start %s", got, start, tc.want, tc.start)
			}
		})
	}
}

// A dock picked in the question becomes the named source of share, as --inherit db=share@<dock>, share from main names
// main, and a plain share from --yes or no terminal names nothing, so bay reset keeps the recorded source.
func TestAnswersSharePickedFromADock(t *testing.T) {
	cases := []struct {
		picked, dock string
		named        bool
	}{{"share@4", "4", true}, {"share@", "", true}, {"share", "", false}}
	for _, tc := range cases {
		a, err := NewAnswers(manifest(t), nil, nil, func(item cargo.Item) (string, error) {
			if item.ID == "db" {
				return tc.picked, nil
			}
			return item.Mode, nil
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		modes, err := a.Modes(nil)
		if mode, _ := modes.Get("db"); err != nil || mode != "share" {
			t.Fatalf("%s: db = %q, %v", tc.picked, mode, err)
		}
		if dock, named := a.Named()["db"]; named != tc.named || dock != tc.dock {
			t.Errorf("%s: named %q, %v, want %q, %v", tc.picked, dock, named, tc.dock, tc.named)
		}
	}
}

// Without a terminal the question never runs: the mode of the config comes back and no dock is read, so the nil
// workspace is never touched.
func TestPickWithoutATerminal(t *testing.T) {
	r := &runner{deps: Deps{In: strings.NewReader("")}}
	for _, yes := range []bool{false, true} {
		pick := r.pick(t.Context(), &options{bools: map[string]bool{"yes": yes}}, nil, nil)
		if mode, err := pick(cargo.Item{ID: "db", Mode: "share", Ask: []string{"share", "fresh"}}); err != nil || mode != "share" {
			t.Errorf("--yes %v: %q, %v", yes, mode, err)
		}
	}
}
