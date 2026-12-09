package bay

import (
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/worktree"
)

type listLog struct {
	Logger
	lines []string
}

func (l *listLog) Step(label, message string) { l.lines = append(l.lines, label+": "+Plain(message)) }
func (l *listLog) List(label, summary, prefix string, items []string) {
	l.lines = append(l.lines, label+": "+Plain(summary)+" | "+prefix+" | "+strings.Join(items, " "))
}

type dropVolumes struct{}

func (dropVolumes) Label() string { return "cargo drop volumes" }

// One item stays on the line of the step. Several give the count, and lose the prefix of the project they all have.
func TestStateList(t *testing.T) {
	log := &listLog{}
	ws := &Workspace{Config: config.Config{Project: "shop"}, Log: log}
	st := &State{Workspace: ws, Stack: Stack{Workspace: ws, Checkout: worktree.Checkout{Branch: "feat/x", Created: "feat/x", Dock: 1}}}
	st.List(dropVolumes{}, "volumes", []string{"shop-feat-x_db"}, func(what string) string { return what })
	st.List(dropVolumes{}, "volumes", []string{"shop-feat-x_db", "shop-feat-x_s3"}, func(what string) string { return what })
	st.List(dropVolumes{}, "services", []string{"terra%d", "sol"}, func(what string) string { return "started " + what + " in 100%" })
	want := []string{
		"cargo drop volumes: shop-feat-x_db",
		"cargo drop volumes: 2 volumes | shop-feat-x_ | shop-feat-x_db shop-feat-x_s3",
		"cargo drop volumes: started 2 services in 100% |  | terra%d sol",
	}
	if strings.Join(log.lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(log.lines, "\n"), strings.Join(want, "\n"))
	}
}
