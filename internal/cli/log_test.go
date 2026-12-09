package cli

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine"
)

func TestLog(t *testing.T) {
	cases := []struct {
		name     string
		level    string
		prefix   bool
		run      func(l *Log)
		out, err string
	}{
		{"prints info on out and errors on err", "info", false, func(l *Log) { l.Info("hi"); l.Error("no"); l.Debug("x") },
			"hi\n", "bay: no\n"},
		{"keeps only errors under --quiet", "error", false, func(l *Log) { l.Info("hi"); l.Warn("w"); l.Error("no") },
			"", "bay: no\n"},
		{"prefixes the level under --debug", "debug", true, func(l *Log) { l.Info("hi"); l.Debug("x"); l.Warn("w") },
			"[info] hi\n", "[debug] x\n[warn] w\n"},
		{"logs debug as bay: without the prefix", "debug", false, func(l *Log) { l.Debug("x") }, "", "bay: x\n"},
		{"prints one line per event off a terminal, then closes", "info", false, func(l *Log) {
			l.Step("worktree create", "/a")
			l.Step("worktree create", "/b")
			l.Step("network create", "skip: isolated")
			l.Close()
			l.Close()
		}, "  0.0s  worktree   create             /a\n  0.0s  worktree   create             /b\n  0.0s  network    create             skip: isolated\n\n", ""},
		{"prints the plan under --quiet", "error", false, func(l *Log) { l.Step("a", "b"); l.Plan("[a] would", "[b] would") },
			"[a] would\n[b] would\n", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, err bytes.Buffer
			l := NewLog(&out, &err, tc.level, tc.prefix, true)
			l.now = func() time.Time { return l.start }
			tc.run(l)
			if out.String() != tc.out || err.String() != tc.err {
				t.Errorf("out %q err %q\nwant %q err %q", out.String(), err.String(), tc.out, tc.err)
			}
		})
	}
}

func TestLogLevel(t *testing.T) {
	cases := []struct {
		verbose, debug, quiet bool
		want                  string
	}{
		{false, false, false, "error"}, {true, false, true, "debug"}, {false, true, false, "debug"}, {false, false, true, "error"},
	}
	for _, tc := range cases {
		if got := LogLevel(tc.verbose, tc.debug, tc.quiet, "error"); got != tc.want {
			t.Errorf("LogLevel(%v, %v, %v) = %q, want %q", tc.verbose, tc.debug, tc.quiet, got, tc.want)
		}
	}
	if got := LogLevel(false, false, false, "info"); got != "info" {
		t.Errorf("verbosity = %q", got)
	}
}

// steps runs the steps of a bay dock on l, one second each, with the engine calls in them.
func steps(l *Log) {
	clock := l.start
	l.now = func() time.Time { return clock }
	step := func(label string, run func()) {
		l.Begin(label)
		run()
		clock = clock.Add(time.Second)
		l.End(label, time.Second, nil)
	}
	step("worktree create", func() { l.Step("worktree create", "/w from origin/main") })
	step("cargo run before", func() { l.Step("cargo run before", "skip: no before command") })
	step("cargo rewrite files", func() {
		l.Step("cargo rewrite files", "a/.env (localhost:1 -> localhost:2)")
		l.Step("cargo rewrite files", "b/.env (localhost:3 -> localhost:4)")
	})
	step("network create", func() {
		l.Engine("docker", "network create", "x_bay", 80*time.Millisecond)
		l.Step("network create", "x_bay")
	})
	step("cargo connect services", func() {
		for range 4 {
			l.Engine("docker", "network connect", "x_bay", 10*time.Millisecond)
		}
		l.Step("cargo connect services", "connected terra, sol, luna, mars to x_bay")
	})
	l.Engine("docker", "compose config", "x", time.Millisecond)
	l.Close()
}

func TestLogTree(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree = true
	steps(l)
	want := `worktree
  ✓ create             /w from origin/main

cargo
  · run before         no before command
  ✓ rewrite files      a/.env (localhost:1 -> localhost:2)
    · b/.env (localhost:3 -> localhost:4)

network
  ✓ create             x_bay
    ↳ docker network create x_bay  80ms

cargo
  ✓ connect services   connected terra, sol, luna, mars to x_bay
    ↳ docker network connect x_bay  10ms
    ↳ docker network connect x_bay  10ms
    ↳ docker network connect x_bay  10ms
    ↳ docker network connect x_bay  10ms

done in 5.0s: worktree 1.0s, cargo 3.0s, network 1.0s

`
	if out.String() != want {
		t.Errorf("tree:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestLogLines(t *testing.T) {
	var out bytes.Buffer
	steps(NewLog(&out, &out, "info", false, false))
	want := `  0.0s  worktree   create             /w from origin/main
  1.0s  cargo      run before         skip: no before command
  2.0s  cargo      rewrite files      a/.env (localhost:1 -> localhost:2)
  2.0s  cargo      rewrite files      b/.env (localhost:3 -> localhost:4)
  3.0s  docker     network create     x_bay  80ms
  3.0s  network    create             x_bay
  4.0s  docker     network connect    x_bay  10ms
  4.0s  docker     network connect    x_bay  10ms
  4.0s  docker     network connect    x_bay  10ms
  4.0s  docker     network connect    x_bay  10ms
  4.0s  cargo      connect services   connected terra, sol, luna, mars to x_bay

`
	if out.String() != want {
		t.Errorf("lines:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestLogFailedStep(t *testing.T) {
	cases := []struct {
		name string
		tree bool
		run  func(l *Log)
		want string
	}{
		{"a failed step with no line gets one, off a terminal", false, func(l *Log) {
			l.Engine("docker", "network create", "x_bay", time.Millisecond)
		}, "  0.0s  docker     network create     x_bay  1ms\n  0.0s  network    create             failed\n"},
		{"a failed step with no line gets one, in the tree", true, func(l *Log) {
			l.Engine("docker", "network create", "x_bay", time.Millisecond)
		}, "network\n  ✗ create\n    ↳ docker network create x_bay  1ms\n"},
		{"a refusal before anything ran prints no tree", true, func(*Log) {}, ""},
		{"a refusal before anything ran keeps its line off a terminal", false, func(*Log) {},
			"  0.0s  network    create             failed\n"},
		{"a step that printed ✓ and failed gets ✗ in place, in the tree", true, func(l *Log) {
			l.Step("network create", "x_bay")
			l.Engine("docker", "network create", "x_bay", time.Millisecond)
		}, "network\n  ✓ create             x_bay\n    ↳ docker network create x_bay  1ms\n\x1b[2A\r  ✗\x1b[2B\r"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			l := NewLog(&out, &out, "info", false, false)
			l.tree, l.now = tc.tree, func() time.Time { return l.start }
			l.Begin("network create")
			tc.run(l)
			l.End("network create", time.Millisecond, errors.New("boom"))
			if out.String() != tc.want {
				t.Errorf("got\n%q\nwant\n%q", out.String(), tc.want)
			}
		})
	}
}

// An action that runs actions, as bay prune runs bay undock, leaves the time to them and keeps its own engine calls.
func TestLogNestedSteps(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree, l.now = true, func() time.Time { return l.start }
	l.Begin("prune remove candidates")
	l.Begin("network remove")
	l.Engine("docker", "network rm", "a_bay", time.Millisecond)
	l.End("network remove", time.Second, nil)
	l.Engine("docker", "volume rm", "a_data", time.Millisecond)
	l.Begin("cargo drop volumes")
	l.End("cargo drop volumes", time.Second, nil)
	l.End("prune remove candidates", 3*time.Second, nil)
	l.Close()
	want := `network
  ✓ remove
    ↳ docker network rm a_bay  1ms

prune
  ✓ remove candidates
    ↳ docker volume rm a_data  1ms

done in 0ms: network 1.0s, cargo 1.0s

`
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

// --dry-run prints a plan and ran nothing worth a time.
func TestLogPlanHasNoTime(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree = true
	l.Begin("cargo run before")
	l.Plan("dry run: nothing created")
	l.Step("cargo run before", "skip: no before command")
	l.End("cargo run before", time.Second, nil)
	l.Close()
	if want := "dry run: nothing created\ncargo\n  · run before         no before command\n\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

func TestFold(t *testing.T) {
	cases := map[string][]string{
		"a":          {"a"},
		"a ×2":       {"a", "a"},
		"a, b, c":    {"a", "b", "c"},
		"a, b, c +2": {"a", "b", "c", "d", "e"},
	}
	for want, subjects := range cases {
		if got := fold(subjects); got != want {
			t.Errorf("fold(%q) = %q, want %q", subjects, got, want)
		}
	}
}

// With the trace of --debug between the lines, rows are not counted, so a failed step gets a line of its own.
func TestLogFailedStepUnderDebug(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &bytes.Buffer{}, "debug", false, false)
	l.tree = true
	l.Begin("network create")
	l.Step("network create", "x_bay")
	l.End("network create", time.Millisecond, errors.New("boom"))
	if want := "network\n  ✓ create             x_bay\n  ✗ create\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// One undock of bay prune fails after its line, the next one starts with the same step: it gets a line of its own.
func TestLogSameStepAgain(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree = true
	for _, err := range []error{errors.New("boom"), nil} {
		l.Begin("containers remove")
		l.Step("containers remove", "x")
		l.End("containers remove", time.Millisecond, err)
	}
	if want := "containers\n  ✓ remove             x\n\x1b[1A\r  ✗\x1b[1B\r  ✓ remove             x\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// A step that acted on several items prints them one per line, and its engine calls on them fold to ×N.
func TestLogList(t *testing.T) {
	volumes := []string{"x_db", "x_s3", "x_redis"}
	run := func(l *Log) {
		l.now = func() time.Time { return l.start }
		l.Begin("cargo drop volumes")
		for _, v := range volumes {
			l.Engine("docker", "volume rm", v, time.Millisecond)
		}
		l.List("cargo drop volumes", "3 volumes", "x_", volumes)
		l.End("cargo drop volumes", time.Millisecond, nil)
	}
	cases := []struct {
		name, level string
		tree        bool
		want        string
	}{
		{"in the tree, a line per call", "info", true, "cargo\n  ✓ drop volumes       3 volumes\n    · db\n    · s3\n" +
			"    · redis\n    ↳ docker volume rm x_db  1ms\n    ↳ docker volume rm x_s3  1ms\n    ↳ docker volume rm x_redis  1ms\n"},
		{"off a terminal, one line each with the full name", "info", false, "  0.0s  docker     volume rm          x_db  1ms\n" +
			"  0.0s  docker     volume rm          x_s3  1ms\n  0.0s  docker     volume rm          x_redis  1ms\n" +
			"  0.0s  cargo      drop volumes       3 volumes\n  0.0s  cargo      drop volumes       x_db\n" +
			"  0.0s  cargo      drop volumes       x_s3\n  0.0s  cargo      drop volumes       x_redis\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			l := NewLog(&out, &bytes.Buffer{}, tc.level, false, false)
			l.tree = tc.tree
			run(l)
			if out.String() != tc.want {
				t.Errorf("got\n%q\nwant\n%q", out.String(), tc.want)
			}
		})
	}
}

// composeEvents are the events of an up --wait of project p: a network, two containers, a warning, and a container
// that fails.
func composeEvents() []engine.ComposeLine {
	return []engine.ComposeLine{
		{ID: "Network p_default", Status: "Done", Text: "Created"},
		{ID: "Container p-web-1", Status: "Working", Text: "Creating"},
		{ID: "Container p-db-1", Status: "Done", Text: "Started"},
		{ID: "Container p-web-1", Status: "Working", Text: "Waiting"},
		{ID: "layer", Parent: "Image busybox:1.36", Status: "Working", Text: "Extracting"},
		{Message: "Warning: slow", Level: "warning"},
		{ID: "Container p-web-1", Status: "Done", Text: "Healthy"},
		{ID: "Container p-db-2", Status: "Error", Text: "Error"},
	}
}

// Compose events print nested under the line of their step in the tree, one line per resource once the call ends,
// the warnings as they come. Off a terminal each resource that is done is one line as it happens. Under --quiet the
// engine gets no event function, so the output stays in the error only.
func TestLogProgress(t *testing.T) {
	cases := []struct {
		name, level string
		tree        bool
		want        string
	}{
		{"shows nothing under --quiet", "error", true, ""},
		{"nests the resources under the step in the tree", "info", true, "containers\n  ✓ start\n" +
			"    ! Warning: slow\n" +
			"    · network default     Created\n" +
			"    · web                 Healthy\n" +
			"    · db                  Started\n" +
			"    · image busybox:1.36  Pulling\n" +
			"    · db-2                Error\n"},
		{"prints each resource that is done off a terminal", "info", false,
			"  0.0s  docker     network create     a  1ms\n" +
				"  0.0s  compose    network default    Created\n" +
				"  0.0s  compose    db                 Started\n" +
				"  0.0s  compose                       Warning: slow\n" +
				"  0.0s  compose    web                Healthy\n" +
				"  0.0s  compose    db-2               Error\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			l := NewLog(&out, &bytes.Buffer{}, tc.level, false, false)
			l.now = func() time.Time { return l.start }
			l.tree = tc.tree
			l.Begin("containers start")
			if !tc.tree {
				l.Engine("docker", "network create", "a", time.Millisecond)
			}
			event, done := l.Progress("p")
			if tc.level == "error" {
				if event != nil {
					t.Fatal("Progress under --quiet gave an event function")
				}
				done()
				return
			}
			for _, e := range composeEvents() {
				event(e)
			}
			done()
			if out.String() != tc.want {
				t.Errorf("got\n%s\nwant\n%s", out.String(), tc.want)
			}
		})
	}
}

// A step that drew Compose in the tree and then fails gets its first line marked ✗ in place: the log counted the rows
// of the resources.
func TestLogFailedStepAfterCompose(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &bytes.Buffer{}, "info", false, false)
	l.tree = true
	l.Begin("containers start")
	l.Step("containers start", "up")
	event, done := l.Progress("p")
	event(engine.ComposeLine{ID: "Container p-web-1", Status: "Error", Text: "Error"})
	done()
	l.End("containers start", time.Millisecond, errors.New("boom"))
	want := "containers\n  ✓ start              up\n    · web  Error\n\x1b[2A\r  ✗\x1b[2B\r"
	if out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// /dev/null is a character device on Unix, not a terminal.
func TestDevNullIsNotATerminal(t *testing.T) {
	f, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	})
	if isTerminal(f) {
		t.Error("isTerminal(/dev/null) = true, want false")
	}
	if inputTerminal(f) {
		t.Error("inputTerminal(/dev/null) = true, want false")
	}
}

// A tool that a step runs writes under the step: after the gutter in the tree, as lines of the step elsewhere, and
// a line written in parts or redrawn with a carriage return prints once, with no space at its end. Under --quiet the tool gets no writer.
func TestLogNest(t *testing.T) {
	cases := []struct {
		name, level string
		tree        bool
		want        string
	}{
		{"nests the lines under the step in the tree", "info", true,
			"cargo\n  ✓ run after          db after fresh\n    ↳ make migrate\n      · applied 001\n      · 100%\n      · done"},
		{"prints lines of the step off a terminal", "info", false,
			"  0.0s  cargo      run after          db after fresh\n" +
				"  0.0s  cargo      run after          $ db: make migrate\n" +
				"  0.0s  cargo      run after          applied 001\n" +
				"  0.0s  cargo      run after          100%\n" +
				"  0.0s  cargo      run after\n" +
				"  0.0s  cargo      run after          done"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			l := NewLog(&out, &bytes.Buffer{}, tc.level, false, false)
			l.now = func() time.Time { return l.start }
			l.tree = tc.tree
			l.Begin("cargo run after")
			l.Step("cargo run after", "db after fresh")
			w, done := l.Nest("cargo run after")
			end := l.Command("cargo run after", "db", "make migrate")
			for _, part := range []string{"app", "lied 001 \t\n", "10%\r50%\r100%\n", "old\r   \n", "done"} {
				w.Write([]byte(part)) //nolint:errcheck // a buffer
			}
			done()
			end()
			if got := strings.TrimSuffix(out.String(), "\n"); got != tc.want {
				t.Errorf("got\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
	l := NewLog(&bytes.Buffer{}, &bytes.Buffer{}, "error", false, false)
	if w, _ := l.Nest("cargo run after"); w != nil {
		t.Error("Nest under --quiet gave a writer")
	}
}

// A job that exited 0 fails up --wait but not bay: its error prints after a green ·, while any other error of Compose
// gets a red !.
func TestLogProgressJobExitedZero(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &bytes.Buffer{}, "info", false, true)
	l.tree, l.forceColor = true, true
	l.Begin("containers start")
	l.Step("containers start", "up")
	event, done := l.Progress("p")
	event(engine.ComposeLine{Message: "container p-job-1 exited (0)", Level: "error"})
	event(engine.ComposeLine{Message: "container p-web-1 exited (1)", Level: "error"})
	done()
	if s := out.String(); !strings.Contains(s, green+"·"+reset+" "+gray+"container p-job-1 exited (0)"+reset) ||
		!strings.Contains(s, red+"!"+reset+" "+gray+"container p-web-1 exited (1)") {
		t.Errorf("out %q", s)
	}
}

// The engine calls of a step that came before Compose print before its resources, not after them, also when the
// step printed its line first.
func TestLogProgressAfterAnEngineCall(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &bytes.Buffer{}, "info", false, false)
	l.tree = true
	l.Begin("containers start")
	l.Step("containers start", "up")
	l.Engine("docker", "network connect", "p_bay", 0)
	event, done := l.Progress("p")
	event(engine.ComposeLine{ID: "Container p-web-1", Status: "Done", Text: "Started"})
	done()
	want := "containers\n  ✓ start              up\n    ↳ docker network connect p_bay  0ms\n    · web  Started\n"
	if got := out.String(); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// One summary closes the Compose resources of a step: what the step prints next goes under it as any other line.
func TestLogSummaryAfterCompose(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &bytes.Buffer{}, "info", false, false)
	l.tree = true
	l.Begin("cargo connect services")
	l.Step("cargo connect services", "starting terra in main")
	event, done := l.Progress("p")
	event(engine.ComposeLine{ID: "Container p-terra-1", Status: "Done", Text: "Started"})
	done()
	l.List("cargo connect services", "started 1 service in main", "", []string{"terra"})
	l.Step("cargo connect services", "connected terra to x_bay")
	want := "cargo\n  ✓ connect services   starting terra in main\n    · terra  Started\n" +
		"    · started 1 service in main\n    · terra\n    · connected terra to x_bay\n"
	if got := out.String(); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// A warning in the middle of a step comes after the engine calls of the step, between blank lines. A blank line on an
// error stream that is no terminal takes no row, so a later ✗ still finds the line of its step.
func TestLogWarningInAStep(t *testing.T) {
	var out, errOut bytes.Buffer
	l := NewLog(&out, &errOut, "info", false, false)
	l.tree = true
	l.Begin("containers stop")
	l.Step("containers stop", "orbit")
	l.Engine("docker", "compose stop", "orbit", time.Millisecond)
	rows := l.rows
	l.Warn("the worktrees lose terra of main until bay start in main dock")
	if want := "containers\n  ✓ stop               orbit\n    ↳ docker compose stop orbit  1ms\n"; out.String() != want {
		t.Errorf("out\n%q\nwant\n%q", out.String(), want)
	}
	if want := "\nbay: the worktrees lose terra of main until bay start in main dock\n"; errOut.String() != want {
		t.Errorf("err %q, want %q", errOut.String(), want)
	}
	if l.rows != rows+1 {
		t.Errorf("rows %d, want %d: the ↳ line only", l.rows, rows+1)
	}
}

// A warning or an error colors only bay:. On a terminal the command a ". Run " names goes on a line of its own; off one
// the message stays one line, for a script to read it whole.
func TestLogHint(t *testing.T) {
	message := "feat/x is already docked at ~/w. Run bay start feat/x"
	var tree bytes.Buffer
	l := NewLog(&tree, &tree, "info", false, true)
	l.forceColor = true
	l.Error(message)
	l.Warn("main stops\nthe docks lose terra. Run bay start develop")
	want := red + "bay:" + reset + " feat/x is already docked at ~/w.\n     " + bold + "Run" + reset + ": bay start feat/x\n" +
		yellow + "bay:" + reset + " main stops\n     the docks lose terra.\n     " + bold + "Run" + reset + ": bay start develop\n"
	if tree.String() != want {
		t.Errorf("terminal:\ngot  %q\nwant %q", tree.String(), want)
	}
	var lines bytes.Buffer
	l = NewLog(&lines, &lines, "info", false, false)
	l.Error(message)
	if want := "bay: " + message + "\n"; lines.String() != want {
		t.Errorf("off a terminal: got %q, want %q", lines.String(), want)
	}
}

// A hook command that writes nothing keeps the live line, and gets its line with its time once it ends.
func TestLogCommandWithNoOutput(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &bytes.Buffer{}, "info", false, false)
	l.tree = true
	at := l.start
	l.now = func() time.Time { at = at.Add(200 * time.Millisecond); return at }
	l.Begin("cargo run before")
	l.Step("cargo run before", "fresh: db")
	end := l.Command("cargo run before", "db", "just snapshot")
	if l.lv.call != "↳ just snapshot" {
		t.Errorf("live line call %q, want the command", l.lv.call)
	}
	end()
	if want := "cargo\n  ✓ run before         fresh: db\n    ↳ just snapshot  200ms\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

// A hook command that writes, as a prompt does, prints its line and keeps the live line off the screen until it ends,
// so what a user types stays. A failure of the step then gets a ✗ line of its own, under the rows the user typed.
func TestLogCommandLeavesTheScreenToTheUser(t *testing.T) {
	var out lockedBuffer
	l := NewLog(&out, &bytes.Buffer{}, "info", false, false)
	l.tree = true
	l.Begin("cargo run before")
	l.Step("cargo run before", "fresh: db")
	w, done := l.Nest("cargo run before")
	end := l.Command("cargo run before", "db", "read -p 'Drop db? ' a")
	w.Write([]byte("Drop db? ")) //nolint:errcheck // a buffer
	if want := "cargo\n  ✓ run before         fresh: db\n    ↳ read -p 'Drop db? ' a\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
	// The prompt has no newline: it prints once it stalls, before the user answers.
	time.Sleep(2 * stall)
	if want := "      · Drop db?\n"; !strings.HasSuffix(out.String(), want) {
		t.Errorf("got %q, want the prompt %q", out.String(), want)
	}
	done()
	out.Reset()
	l.living(func(lv *liveLine) { lv.since = time.Now().Add(-time.Minute); l.drawLive() })
	if out.Len() != 0 {
		t.Errorf("live line drew %q while the command ran", out.String())
	}
	end()
	l.End("cargo run before", time.Second, errors.New("db failed"))
	if want := "  ✗ run before\n"; out.String() != want {
		t.Errorf("failure got %q, want %q", out.String(), want)
	}
}

// A time reads in milliseconds under a second, in seconds under a minute, and in minutes and seconds above.
func TestDuration(t *testing.T) {
	for d, want := range map[time.Duration]string{
		120 * time.Millisecond:    "120ms",
		1400 * time.Millisecond:   "1.4s",
		59900 * time.Millisecond:  "59.9s",
		59960 * time.Millisecond:  "1m00s",
		time.Minute:               "1m00s",
		137500 * time.Millisecond: "2m18s",
		61 * time.Minute:          "61m00s",
	} {
		if got := duration(d); got != want {
			t.Errorf("duration(%v) = %q, want %q", d, got, want)
		}
	}
}

// A hook the config does not have leaves the tree, --verbose keeps it, and off a terminal it prints as a skip.
func TestLogIdleStep(t *testing.T) {
	cases := []struct {
		name, level string
		tree        bool
		want        string
	}{
		{"tree", "info", true, ""},
		{"tree under --verbose", "debug", true, "cargo\n  · run before         no before command\n"},
		{"off a terminal", "info", false, "  0.0s  cargo      run before         skip: no before command\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			l := NewLog(&out, &bytes.Buffer{}, tc.level, false, false)
			l.tree = tc.tree
			l.now = func() time.Time { return l.start }
			l.Step("cargo run before", "idle: no before command")
			if out.String() != tc.want {
				t.Errorf("got %q, want %q", out.String(), tc.want)
			}
		})
	}
}

// The tree paints the phase bold in its hue, a summary gray with its count and its resource strong, and each item of a
// list gray after a green ·. Off a terminal the marks go.
func TestLogMarks(t *testing.T) {
	summary := bay.Count("2") + " services reachable on " + bay.Name("x_bay")
	var tree bytes.Buffer
	l := NewLog(&tree, &tree, "info", false, true)
	l.tree, l.forceColor = true, true
	l.List("cargo connect services", summary, "", []string{"db", "s3"})
	item := "    " + green + "·" + reset + " " + gray
	want := bold + orange + "cargo" + reset + "\n  " + green + "✓" + reset + " " + bold + pad("connect services") + reset +
		gray + reset + bold + "2" + reset + gray + " services reachable on " + reset + bold + "x_bay" + reset + gray + reset +
		"\n" + item + "db" + reset + "\n" + item + "s3" + reset + "\n"
	if tree.String() != want {
		t.Errorf("tree:\ngot  %q\nwant %q", tree.String(), want)
	}
	var lines bytes.Buffer
	l = NewLog(&lines, &lines, "info", false, false)
	l.now = func() time.Time { return l.start }
	l.List("cargo connect services", summary, "", []string{"db"})
	if want := "  0.0s  cargo      connect services   2 services reachable on x_bay\n"; !strings.HasPrefix(lines.String(), want) {
		t.Errorf("lines: got %q, want it to start with %q", lines.String(), want)
	}
}

// After Hold, the output of the command comes between the steps and the line with the time, which ends it.
func TestLogHoldPrintsTheTimeLast(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree = true
	l.now = func() time.Time { return l.start }
	l.Begin("network create")
	l.Step("network create", "x_bay")
	l.End("network create", time.Second, nil)
	l.Hold()
	out.WriteString("urls\n")
	l.Close()
	if want := "network\n  ✓ create             x_bay\n\nurls\n\ndone in 0ms: network 1.0s\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// A step the tree hides adds no time to its phase, which has no heading.
func TestLogIdleStepHasNoTime(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, false)
	l.tree = true
	l.now = func() time.Time { return l.start }
	l.Begin("network create")
	l.Step("network create", "x_bay")
	l.End("network create", time.Second, nil)
	l.Begin("cargo run after")
	l.Step("cargo run after", "idle: no after command")
	l.End("cargo run after", time.Millisecond, nil)
	l.Close()
	if want := "network\n  ✓ create             x_bay\n\ndone in 0ms: network 1.0s\n\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// A call that changed nothing says why in place of its time, on a line of its own in the tree and off a terminal.
func TestLogUnchanged(t *testing.T) {
	run := func(l *Log) {
		l.now = func() time.Time { return l.start }
		l.Begin("cargo connect services")
		l.Step("cargo connect services", "connect dock x_bay to main")
		l.Unchanged("docker", "network connect", "x_bay terra", "already connected")
		l.Unchanged("docker", "network connect", "x_bay sol", "already connected")
		l.Engine("docker", "network connect", "x_bay luna", 41*time.Millisecond)
		l.End("cargo connect services", time.Millisecond, nil)
	}
	var tree bytes.Buffer
	l := NewLog(&tree, &tree, "info", false, false)
	l.tree = true
	run(l)
	want := "cargo\n  ✓ connect services   connect dock x_bay to main\n" +
		"    ↳ docker network connect x_bay terra  already connected\n" +
		"    ↳ docker network connect x_bay sol  already connected\n" +
		"    ↳ docker network connect x_bay luna  41ms\n"
	if tree.String() != want {
		t.Errorf("tree:\ngot  %q\nwant %q", tree.String(), want)
	}
	var lines bytes.Buffer
	l = NewLog(&lines, &lines, "info", false, false)
	run(l)
	want = "  0.0s  cargo      connect services   connect dock x_bay to main\n" +
		"  0.0s  docker     network connect    x_bay terra  already connected\n" +
		"  0.0s  docker     network connect    x_bay sol  already connected\n" +
		"  0.0s  docker     network connect    x_bay luna  41ms\n"
	if lines.String() != want {
		t.Errorf("lines:\ngot  %q\nwant %q", lines.String(), want)
	}
}

// Each line of a step gets the engine calls that came before it, under it in the tree and above it off a terminal, so
// the reconnect of two docks keeps each call with its dock.
func TestLogCallsGoUnderTheirLine(t *testing.T) {
	run := func(l *Log) {
		l.now = func() time.Time { return l.start }
		l.Begin("containers start")
		l.Step("containers start", "7 of 8 containers up in 3s")
		l.Engine("docker", "network connect", "a_bay terra", 10*time.Millisecond)
		l.Step("containers start", "reconnect dock a_bay to main")
		l.Engine("docker", "network connect", "b_bay terra", 20*time.Millisecond)
		l.Step("containers start", "reconnect dock b_bay to main")
		l.End("containers start", time.Second, nil)
	}
	var tree bytes.Buffer
	l := NewLog(&tree, &tree, "info", false, false)
	l.tree = true
	run(l)
	want := "containers\n  ✓ start              7 of 8 containers up in 3s\n    · reconnect dock a_bay to main\n" +
		"    ↳ docker network connect a_bay terra  10ms\n    · reconnect dock b_bay to main\n" +
		"    ↳ docker network connect b_bay terra  20ms\n"
	if tree.String() != want {
		t.Errorf("tree:\ngot  %q\nwant %q", tree.String(), want)
	}
	var lines bytes.Buffer
	l = NewLog(&lines, &lines, "info", false, false)
	run(l)
	want = "  0.0s  containers start              7 of 8 containers up in 3s\n" +
		"  0.0s  docker     network connect    a_bay terra  10ms\n" +
		"  0.0s  containers start              reconnect dock a_bay to main\n" +
		"  0.0s  docker     network connect    b_bay terra  20ms\n" +
		"  0.0s  containers start              reconnect dock b_bay to main\n"
	if lines.String() != want {
		t.Errorf("lines:\ngot  %q\nwant %q", lines.String(), want)
	}
}

// lockedBuffer is a buffer a timer of the log writes to while the test reads it.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *lockedBuffer) Len() int { return len(b.String()) }

func (b *lockedBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf.Reset()
}

// A quiet list, as resolve sources with every share from main, hides at info in the tree, shows with ✓ and its items
// under --verbose, and keeps its line alone off a terminal.
func TestLogQuietList(t *testing.T) {
	cases := []struct {
		name, level string
		tree        bool
		want        string
	}{
		{"hidden at info", "info", true, ""},
		{"shown under --verbose", "debug", true, "cargo\n  ✓ resolve sources    from dock main\n    · db\n    · bundle\n"},
		{"its line alone off a terminal", "info", false, "  0.0s  cargo      resolve sources    from dock main\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			l := NewLog(&out, &out, tc.level, false, false)
			l.tree, l.now = tc.tree, func() time.Time { return l.start }
			l.Begin("cargo resolve sources")
			l.List("cargo resolve sources", "quiet: from dock main", "", []string{"db", "bundle"})
			l.End("cargo resolve sources", time.Millisecond, nil)
			if out.String() != tc.want {
				t.Errorf("got\n%q\nwant\n%q", out.String(), tc.want)
			}
		})
	}
}

// A step that has no line when Compose starts gets a bare one, for Compose to go under, and its result fills that line
// in place once Compose ends. A failure then marks the filled line ✗ in place too.
func TestLogStepLineFilledAfterCompose(t *testing.T) {
	for _, fails := range []bool{false, true} {
		var out bytes.Buffer
		l := NewLog(&out, &bytes.Buffer{}, "info", false, false)
		l.tree = true
		l.Begin("containers start")
		event, done := l.Progress("p")
		event(engine.ComposeLine{ID: "Container p-web-1", Status: "Healthy", Text: "Healthy"})
		done()
		l.Step("containers start", "1 of 1 containers up")
		l.Step("containers start", "reconnect dock x_bay to main")
		var err error
		want := "containers\n  ✓ start\n    · web  Healthy\n\x1b[2A\r  ✓ start              1 of 1 containers up\x1b[K\x1b[2B\r" +
			"    · reconnect dock x_bay to main\n"
		if fails {
			err = errors.New("boom")
			want += "\x1b[3A\r  ✗\x1b[3B\r"
		}
		l.End("containers start", time.Millisecond, err)
		if out.String() != want {
			t.Errorf("fails %v: got\n%q\nwant\n%q", fails, out.String(), want)
		}
	}
}
