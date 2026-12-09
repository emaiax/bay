package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/emaiax/bay/internal/engine"
)

// The line of the Compose call heads its output with its time, the messages of Compose and each resource go under it,
// and the engine line of the same call does not print again.
func TestLogComposeCallHeadsItsOutput(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree = true
	at := l.start
	l.now = func() time.Time { at = at.Add(time.Second); return at }
	l.Begin("containers start")
	l.Step("containers start", "docker compose up -d --wait")
	l.Calling("docker", "compose up", "orbit-feat-x")
	event, done := l.Progress("orbit-feat-x")
	event(engine.ComposeLine{ID: "Container orbit-feat-x-bridge-1", Status: "Working", Text: "Waiting"})
	event(engine.ComposeLine{ID: "Container orbit-feat-x-probe-1", Status: "Working", Text: "Waiting"})
	event(engine.ComposeLine{Message: "container orbit-feat-x-probe-1 exited (0)", Level: "error"})
	event(engine.ComposeLine{Message: "container orbit-feat-x-other-1 exited (0)", Level: "error"})
	event(engine.ComposeLine{ID: "Container orbit-feat-x-bridge-1", Status: "Done", Text: "Healthy"})
	done()
	l.Engine("docker", "compose up", "orbit-feat-x", 3*time.Second)
	l.Step("containers start", "1 of 2 containers up in 3s")
	l.End("containers start", 3*time.Second, nil)
	want := "containers\n  ✓ start              docker compose up -d --wait\n" +
		"    ↳ docker compose up orbit-feat-x  5.0s\n" +
		"      │ · container orbit-feat-x-other-1 exited (0)\n" +
		"      │ ✔ bridge  Healthy  2.0s\n" +
		"      │ ✔ probe   Exited\n" +
		"      │\n" +
		"      │ => 1 of 2 containers up in 3s\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

// The live line shows the step that runs, and the call it waits on with the time of the call. A line of the log takes
// its place, and the next tick draws it again.
func TestLogLiveLine(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree = true
	l.Begin("cargo copy volumes")
	l.Calling("docker", "volume copy", "orbit_terra_data to orbit-feat-x_terra_data")
	l.living(func(lv *liveLine) {
		lv.since, lv.callSince = time.Now().Add(-5*time.Second), time.Now().Add(-2*time.Second)
		l.drawLive()
	})
	if got, want := out.String(), "\r\x1b[K  ⠋ cargo copy volumes  ↳ docker volume copy orbit_terra_data to "+
		"orbit-feat-x_terra_data  2.0s"; got != want {
		t.Errorf("live line %q, want %q", got, want)
	}
	out.Reset()
	l.Step("cargo copy volumes", "orbit_terra_data to orbit-feat-x_terra_data")
	if got := out.String(); !strings.HasPrefix(got, "\r\x1b[Kcargo\n") {
		t.Errorf("the line after the live one %q, want it to clear the live line first", got)
	}
	out.Reset()
	l.living(func(*liveLine) { l.drawLive() })
	if got := out.String(); !strings.HasPrefix(got, "\r\x1b[K    ⠋ ") {
		t.Errorf("live line under the line of the step %q", got)
	}
}

// A step under waitBefore, or while a question draws on the screen, shows no live line.
func TestLogLiveLineWaits(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.Begin("worktree create")
	l.living(func(*liveLine) { l.drawLive() })
	l.living(func(lv *liveLine) { lv.since = time.Now().Add(-time.Second) })
	l.Pause()
	l.living(func(*liveLine) { l.drawLive() })
	if out.Len() != 0 {
		t.Errorf("drew %q", out.String())
	}
	l.Resume()
	l.living(func(*liveLine) { l.drawLive() })
	if out.Len() == 0 {
		t.Error("drew nothing once resumed")
	}
}

// The line of a Compose call shows its last warning, and a line of the log, such as one of --verbose between the two
// ups of ComposeUp, takes its place first.
func TestLogComposeLineGivesWayToTheLog(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree, l.live = true, true
	l.Begin("containers start")
	l.Step("containers start", "docker compose up -d --wait")
	l.Calling("docker", "compose up", "p")
	event, done := l.Progress("p")
	defer done()
	out.Reset()
	event(engine.ComposeLine{ID: "Container p-web-1", Status: "Working", Text: "Waiting"})
	event(engine.ComposeLine{Message: "pull access denied for ghost", Level: "error"})
	event(engine.ComposeLine{Message: "a notice", Level: "info"})
	event(engine.ComposeLine{Message: "container p-job-1 exited (0)", Level: "error"})
	event(engine.ComposeLine{ID: "Container p-web-1", Status: "Working", Text: "Waiting"})
	if got := out.String(); !strings.Contains(got, "↳ docker compose up p: ! pull access denied for ghost, 0 of 1 done") {
		t.Errorf("live line %q, want the error in it", got)
	}
	out.Reset()
	l.Info("bay: docker ps -a")
	if got := out.String(); !strings.HasPrefix(got, "\r\x1b[Kbay: docker ps -a\n") {
		t.Errorf("log line %q, want it to clear the live line first", got)
	}
}

// A call that ended with nothing to report leaves the live line, and an action that ends gives the line back to the
// one around it, with its own time and under its own line.
func TestLogLiveLineFollowsTheActions(t *testing.T) {
	l := NewLog(&bytes.Buffer{}, &bytes.Buffer{}, "info", false, false)
	l.tree = true
	l.Begin("prune feat-x")
	l.Step("prune feat-x", "1 worktree")
	outer := l.lv.since
	l.Begin("network create")
	l.Calling("docker", "network create", "p_bay")
	l.Ended()
	if l.lv.call != "" || l.calling != nil {
		t.Errorf("call %q still shown after Ended", l.lv.call)
	}
	l.End("network create", time.Millisecond, nil)
	if l.lv.label != "prune feat-x" || !l.lv.open || !l.lv.since.Equal(outer) {
		t.Errorf("live line %q open %v since %v, want prune feat-x, open, since %v", l.lv.label, l.lv.open, l.lv.since,
			outer)
	}
}

// Once an action inside it printed, the live line of the outer action comes back at the indent of a step, as its line is
// no longer the last one, and under its line again once it prints.
func TestLogLiveLineAfterANestedActionThatPrinted(t *testing.T) {
	l := NewLog(&bytes.Buffer{}, &bytes.Buffer{}, "info", false, false)
	l.tree = true
	l.Begin("prune feat-x")
	l.Step("prune feat-x", "1 worktree")
	l.Begin("network remove")
	l.Step("network remove", "orbit-feat-x_bay")
	l.End("network remove", time.Millisecond, nil)
	if l.lv.label != "prune feat-x" || l.lv.open {
		t.Errorf("live line %q open %v, want prune feat-x at the indent of a step", l.lv.label, l.lv.open)
	}
	l.Step("prune feat-x", "2 worktrees")
	if !l.lv.open {
		t.Error("live line not under the line the outer action printed again")
	}
}
