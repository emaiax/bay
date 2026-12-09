package run

import (
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/pipeline"
)

type listLog struct {
	Console
	lines []string
}

func (lines *listLog) Step(label, message string) {
	lines.lines = append(lines.lines, label+": "+Plain(message))
}
func (lines *listLog) List(label, summary, prefix string, items []string) {
	lines.lines = append(lines.lines, label+": "+Plain(summary)+" | "+prefix+" | "+strings.Join(items, " "))
}

// One item stays on the line of the step. Several give the count, and lose the prefix of the project they all have.
func TestStateList(t *testing.T) {
	log := &listLog{}
	hangar := &bay.Hangar{Config: config.Config{Project: "shop"}}
	state := &State{Hangar: hangar, Console: log, Cargo: bay.Cargo{Hangar: hangar, Dock: bay.Dock{Branch: "feat/x", Created: "feat/x", Slot: 1}}}
	state.Label = "cargo drop volumes"
	state.List("volumes", []string{"shop-feat-x_db"}, func(what string) string { return what })
	state.List("volumes", []string{"shop-feat-x_db", "shop-feat-x_s3"}, func(what string) string { return what })
	state.List("services", []string{"terra%d", "sol"}, func(what string) string { return "started " + what + " in 100%" })
	want := []string{
		"cargo drop volumes: shop-feat-x_db",
		"cargo drop volumes: 2 volumes | shop-feat-x_ | shop-feat-x_db shop-feat-x_s3",
		"cargo drop volumes: started 2 services in 100% |  | terra%d sol",
	}
	if strings.Join(log.lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(log.lines, "\n"), strings.Join(want, "\n"))
	}
}

// .bay.env writes the fields of each group as fields of the state, so two of them with one name would
// write one key twice, and a shell that sources the file would keep the last
func TestStateContextKeysAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, key := range pipeline.ContextKeys(State{}) {
		if seen[key] {
			t.Errorf("two fields of run.State write BAY_CONTEXT_%s: give one a bay tag of its own", key)
		}
		seen[key] = true
	}
	if !seen["MODES"] || !seen["SIZES"] {
		t.Errorf("ContextKeys missed a field of the groups: %v", seen)
	}
}
