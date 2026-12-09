package run

import (
	"errors"
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/bay"
)

type reconnectLog struct {
	listLog
}

func (lines *reconnectLog) Warn(message string) { lines.lines = append(lines.lines, "warn: "+message) }
func (lines *reconnectLog) Debug(message string) {
	lines.lines = append(lines.lines, "debug: "+message)
}

// Each problem of bay.Hangar.ReconnectDocks becomes the line it was before bay stopped writing them
func TestReconnectWritesEachProblem(t *testing.T) {
	log := &reconnectLog{}
	state := &State{Console: log}
	state.Label = "network reconnect docks"
	hear := state.Reconnect("shop", "reconnect ")
	failed := errors.New("daemon hiccup")
	hear.Problem(bay.ReconnectProblem{Err: failed})
	hear.Problem(bay.ReconnectProblem{Dock: "feat/x", Skipped: true, Err: failed})
	hear.Problem(bay.ReconnectProblem{Dock: "feat/x", Err: failed})
	hear.Problem(bay.ReconnectProblem{Dock: "feat/x", Service: "db", Network: "shop-feat-x_bay", Err: failed})
	hear.Reconnected(bay.Reconnected{Network: "shop-feat-x_bay", Sources: []string{"main", "feat/api"}})
	want := []string{
		"warn: cannot reconnect the docks to shop: daemon hiccup",
		"debug: reconnect skips feat/x: daemon hiccup",
		"warn: cannot reconnect the shared services of feat/x: daemon hiccup",
		"warn: cannot reconnect db to shop-feat-x_bay: daemon hiccup",
		"network reconnect docks: reconnect dock shop-feat-x_bay to main and feat/api",
	}
	if !slices.Equal(log.lines, want) {
		t.Errorf("got %q\nwant %q", log.lines, want)
	}
}
