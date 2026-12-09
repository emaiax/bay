package cli

import (
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/cargo"
)

// The mode question offers share from main, then each dock that runs db fresh or shares it from a dock that does, by
// dock, with the end of its chain. bay reset starts on the recorded mode and source and never offers a chain through
// the worktree it makes again.
func TestModeChoices(t *testing.T) {
	// db: {name: db, ask: [share, fresh], mode: share}
	dbItem := cargo.Item{Kind: cargo.ServiceCargo, ID: "db", Names: []string{"db"}, Sources: []string{"db"},
		Ask: []string{"share", "fresh"}, Mode: "share"}
	state := func(dock int, branch, mode, from string, via ...string) bay.Dock {
		docked := bay.Dock{Path: "/shop/" + branch, Branch: branch, Slot: dock, Modes: bay.Modes{{ID: "db", Mode: mode}}}
		if from != "" || len(via) > 0 {
			docked.Sources = bay.Sources{"db": {From: from, Via: via}}
		}
		return docked
	}
	api, mega, plain, web := state(1, "feat/api", "fresh", ""), state(4, "feat/megazord", "share", "feat/api"),
		state(2, "feat/plain", "share", ""), state(3, "feat/web", "fresh", "")
	stale := state(5, "feat/stale", "share", "feat/plain")
	through := state(6, "feat/through", "share", "feat/api", "feat/megazord")
	labels := func(list []choice) string {
		var choices []string
		for _, choice := range list {
			choices = append(choices, choice.Label+"="+choice.Value)
		}
		return strings.Join(choices, ", ")
	}
	cases := []struct {
		name        string
		docks       []bay.Dock
		self        *bay.Dock
		want, start string
	}{
		{"no source", []bay.Dock{plain}, nil, "share from main=share@, fresh=fresh", "share@"},
		{"one source", []bay.Dock{plain, api}, nil,
			"share from main=share@, share from dock 1 · feat/api=share@1, fresh=fresh", "share@"},
		{"two sources and a chain", []bay.Dock{mega, web, api}, nil, "share from main=share@, " +
			"share from dock 1 · feat/api=share@1, share from dock 3 · feat/web=share@3, " +
			"share from dock 4 · feat/megazord → dock 1=share@4, fresh=fresh", "share@"},
		{"a chain whose end no longer runs it fresh", []bay.Dock{plain, stale}, nil,
			"share from main=share@, fresh=fresh", "share@"},
		{"reset starts on the recorded source", []bay.Dock{api, mega}, &mega,
			"share from main=share@, share from dock 1 · feat/api=share@1, fresh=fresh", "share@1"},
		{"reset starts on the dock the chain went through", []bay.Dock{api, mega, through}, &through,
			"share from main=share@, share from dock 1 · feat/api=share@1, share from dock 4 · feat/megazord → dock 1=share@4, " +
				"fresh=fresh", "share@4"},
		{"reset of a recorded source no longer docked starts on main", []bay.Dock{mega}, &mega,
			"share from main=share@, fresh=fresh", "share@"},
		{"reset never offers a chain through itself", []bay.Dock{api, mega, through}, &mega,
			"share from main=share@, share from dock 1 · feat/api=share@1, fresh=fresh", "share@1"},
		{"reset of a share from main starts on main", []bay.Dock{api, plain}, &plain,
			"share from main=share@, share from dock 1 · feat/api=share@1, fresh=fresh", "share@"},
		{"reset never offers a chain back to itself", []bay.Dock{api, mega}, &api,
			"share from main=share@, fresh=fresh", "fresh"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			list, start := modeChoices(dbItem, test.docks, test.self)
			if got := labels(list); got != test.want || start != test.start {
				t.Errorf("choices = %s, start %s\nwant %s, start %s", got, start, test.want, test.start)
			}
		})
	}
}

// Without a terminal the question never runs: the mode of the config comes back and no dock is read, so the nil
// hangar is never touched.
func TestPickWithoutATerminal(t *testing.T) {
	runner := &runner{deps: Deps{In: strings.NewReader("")}}
	for _, yes := range []bool{false, true} {
		pick := runner.pick(t.Context(), &options{bools: map[string]bool{"yes": yes}}, nil, nil)
		if mode, err := pick(cargo.Item{ID: "db", Mode: "share", Ask: []string{"share", "fresh"}}); err != nil || mode != "share" {
			t.Errorf("--yes %v: %q, %v", yes, mode, err)
		}
	}
}
