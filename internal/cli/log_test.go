package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/workflow/run"
)

func TestLog(t *testing.T) {
	cases := []struct {
		name     string
		level    string
		prefix   bool
		run      func(log *Log)
		out, err string
	}{
		{"prints info on out and errors on err", "info", false, func(log *Log) { log.Info("hi"); log.Error("no"); log.Debug("x") },
			"hi\n", "bay: no\n"},
		{"keeps only errors under --quiet", "error", false, func(log *Log) { log.Info("hi"); log.Warn("w"); log.Error("no") },
			"", "bay: no\n"},
		{"prefixes the level under --debug", "debug", true, func(log *Log) { log.Info("hi"); log.Debug("x"); log.Warn("w") },
			"[info] hi\n", "[debug] x\n[warn] w\n"},
		{"logs debug as bay: without the prefix", "debug", false, func(log *Log) { log.Debug("x") }, "", "bay: x\n"},
		{"prints one line per event off a terminal, then closes", "info", false, func(log *Log) {
			log.Step("worktree create", "/a")
			log.Step("worktree create", "/b")
			log.Step("network create", "skip: isolated")
			log.Close()
			log.Close()
		}, "  0.0s  worktree   create             /a\n  0.0s  worktree   create             /b\n  0.0s  network    create             skip: isolated\n\n", ""},
		{"prints the plan under --quiet", "error", false, func(log *Log) { log.Step("a", "b"); log.Plan("[a] would", "[b] would") },
			"[a] would\n[b] would\n", ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out, err bytes.Buffer
			log := newLog(&out, &err, test.level, test.prefix, true)
			log.now = func() time.Time { return log.start }
			test.run(log)
			if out.String() != test.out || err.String() != test.err {
				t.Errorf("out %q err %q\nwant %q err %q", out.String(), err.String(), test.out, test.err)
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
	for _, test := range cases {
		if got := logLevel(test.verbose, test.debug, test.quiet, "error"); got != test.want {
			t.Errorf("LogLevel(%v, %v, %v) = %q, want %q", test.verbose, test.debug, test.quiet, got, test.want)
		}
	}
	if got := logLevel(false, false, false, "info"); got != "info" {
		t.Errorf("verbosity = %q", got)
	}
}

// steps runs the steps of a bay dock on log, one second each, with the engine calls in them.
func steps(log *Log) {
	clock := log.start
	log.now = func() time.Time { return clock }
	step := func(label string, run func()) {
		log.Begin(label)
		run()
		clock = clock.Add(time.Second)
		log.End(label, time.Second, nil)
	}
	step("worktree create", func() { log.Step("worktree create", "/w from origin/main") })
	step("cargo run before", func() { log.Step("cargo run before", "skip: no before command") })
	step("cargo rewrite files", func() {
		log.Step("cargo rewrite files", "a/.env (localhost:1 -> localhost:2)")
		log.Step("cargo rewrite files", "b/.env (localhost:3 -> localhost:4)")
	})
	step("network create", func() {
		log.Engine("docker", "network create", "x_bay", 80*time.Millisecond)
		log.Step("network create", "x_bay")
	})
	step("cargo connect services", func() {
		for range 4 {
			log.Engine("docker", "network connect", "x_bay", 10*time.Millisecond)
		}
		log.Step("cargo connect services", "connected terra, sol, luna, mars to x_bay")
	})
	log.Engine("docker", "compose config", "x", time.Millisecond)
	log.Close()
}

func TestLogTree(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &out, "info", false, false)
	log.tree = true
	steps(log)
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
	steps(newLog(&out, &out, "info", false, false))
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
		run  func(log *Log)
		want string
	}{
		{"a failed step with no line gets one, off a terminal", false, func(log *Log) {
			log.Engine("docker", "network create", "x_bay", time.Millisecond)
		}, "  0.0s  docker     network create     x_bay  1ms\n  0.0s  network    create             failed\n"},
		{"a failed step with no line gets one, in the tree", true, func(log *Log) {
			log.Engine("docker", "network create", "x_bay", time.Millisecond)
		}, "network\n  ✗ create\n    ↳ docker network create x_bay  1ms\n"},
		{"a refusal before anything ran prints no tree", true, func(*Log) {}, ""},
		{"a refusal before anything ran keeps its line off a terminal", false, func(*Log) {},
			"  0.0s  network    create             failed\n"},
		{"a step that printed ✓ and failed gets ✗ in place, in the tree", true, func(log *Log) {
			log.Step("network create", "x_bay")
			log.Engine("docker", "network create", "x_bay", time.Millisecond)
		}, "network\n  ✓ create             x_bay\n    ↳ docker network create x_bay  1ms\n\x1b[2A\r  ✗\x1b[2B\r"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			log := newLog(&out, &out, "info", false, false)
			log.tree, log.now = test.tree, func() time.Time { return log.start }
			log.Begin("network create")
			test.run(log)
			log.End("network create", time.Millisecond, errors.New("boom"))
			if out.String() != test.want {
				t.Errorf("got\n%q\nwant\n%q", out.String(), test.want)
			}
		})
	}
}

// An action that runs actions, as bay prune runs bay undock, leaves the time to them and keeps its own engine calls.
func TestLogNestedSteps(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &out, "info", false, false)
	log.tree, log.now = true, func() time.Time { return log.start }
	log.Begin("dock remove prunable")
	log.Begin("network remove")
	log.Engine("docker", "network rm", "a_bay", time.Millisecond)
	log.End("network remove", time.Second, nil)
	log.Engine("docker", "volume rm", "a_data", time.Millisecond)
	log.Begin("cargo drop volumes")
	log.End("cargo drop volumes", time.Second, nil)
	log.End("dock remove prunable", 3*time.Second, nil)
	log.Close()
	want := `network
  ✓ remove
    ↳ docker network rm a_bay  1ms

dock
  ✓ remove prunable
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
	log := newLog(&out, &out, "info", false, false)
	log.tree = true
	log.Begin("cargo run before")
	log.Plan("dry run: nothing created")
	log.Step("cargo run before", "skip: no before command")
	log.End("cargo run before", time.Second, nil)
	log.Close()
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
	log := newLog(&out, &bytes.Buffer{}, "debug", false, false)
	log.tree = true
	log.Begin("network create")
	log.Step("network create", "x_bay")
	log.End("network create", time.Millisecond, errors.New("boom"))
	if want := "network\n  ✓ create             x_bay\n  ✗ create\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// One undock of bay prune fails after its line, the next one starts with the same step: it gets a line of its own.
func TestLogSameStepAgain(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &out, "info", false, false)
	log.tree = true
	for _, err := range []error{errors.New("boom"), nil} {
		log.Begin("container remove")
		log.Step("container remove", "x")
		log.End("container remove", time.Millisecond, err)
	}
	if want := "container\n  ✓ remove             x\n\x1b[1A\r  ✗\x1b[1B\r  ✓ remove             x\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// A step that acted on several items prints them one per line, and its engine calls on them fold to ×N.
func TestLogList(t *testing.T) {
	volumes := []string{"x_db", "x_s3", "x_redis"}
	run := func(log *Log) {
		log.now = func() time.Time { return log.start }
		log.Begin("cargo drop volumes")
		for _, volume := range volumes {
			log.Engine("docker", "volume rm", volume, time.Millisecond)
		}
		log.List("cargo drop volumes", "3 volumes", "x_", volumes)
		log.End("cargo drop volumes", time.Millisecond, nil)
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
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			log := newLog(&out, &bytes.Buffer{}, test.level, false, false)
			log.tree = test.tree
			run(log)
			if out.String() != test.want {
				t.Errorf("got\n%q\nwant\n%q", out.String(), test.want)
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
		{"nests the resources under the step in the tree", "info", true, "container\n  ✓ start\n" +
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
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			log := newLog(&out, &bytes.Buffer{}, test.level, false, false)
			log.now = func() time.Time { return log.start }
			log.tree = test.tree
			log.Begin("container start")
			if !test.tree {
				log.Engine("docker", "network create", "a", time.Millisecond)
			}
			event, done := log.Progress("p")
			if test.level == "error" {
				if event != nil {
					t.Fatal("Progress under --quiet gave an event function")
				}
				done()
				return
			}
			for _, line := range composeEvents() {
				event(line)
			}
			done()
			if out.String() != test.want {
				t.Errorf("got\n%s\nwant\n%s", out.String(), test.want)
			}
		})
	}
}

// A step that drew Compose in the tree and then fails gets its first line marked ✗ in place: the log counted the rows
// of the resources.
func TestLogFailedStepAfterCompose(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &bytes.Buffer{}, "info", false, false)
	log.tree = true
	log.Begin("container start")
	log.Step("container start", "up")
	event, done := log.Progress("p")
	event(engine.ComposeLine{ID: "Container p-web-1", Status: "Error", Text: "Error"})
	done()
	log.End("container start", time.Millisecond, errors.New("boom"))
	want := "container\n  ✓ start              up\n    · web  Error\n\x1b[2A\r  ✗\x1b[2B\r"
	if out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// /dev/null is a character device on Unix, not a terminal.
func TestDevNullIsNotATerminal(t *testing.T) {
	file, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	})
	if isTerminal(file) {
		t.Error("isTerminal(/dev/null) = true, want false")
	}
	if inputTerminal(file) {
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
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			log := newLog(&out, &bytes.Buffer{}, test.level, false, false)
			log.now = func() time.Time { return log.start }
			log.tree = test.tree
			log.Begin("cargo run after")
			log.Step("cargo run after", "db after fresh")
			writer, _, done := log.Nest("cargo run after")
			end := log.Command("cargo run after", "db", "make migrate")
			for _, part := range []string{"app", "lied 001 \t\n", "10%\r50%\r100%\n", "old\r   \n", "done"} {
				writer.Write([]byte(part)) //nolint:errcheck // a buffer
			}
			done()
			end()
			if got := strings.TrimSuffix(out.String(), "\n"); got != test.want {
				t.Errorf("got\n%s\nwant\n%s", got, test.want)
			}
		})
	}
	out, errs := &bytes.Buffer{}, &bytes.Buffer{}
	log := newLog(out, errs, "error", false, false)
	if writer, errWriter, _ := log.Nest("cargo run after"); writer != io.Writer(out) || errWriter != io.Writer(errs) {
		t.Error("Nest under --quiet gave other writers than the output and the error stream of bay")
	}
}

func TestLogPrint(t *testing.T) {
	tests := []struct {
		name, level string
	}{
		{name: "info", level: "info"},
		{name: "quiet", level: "error"},
		{name: "debug", level: "debug"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out, errs := &bytes.Buffer{}, &bytes.Buffer{}
			log := newLog(out, errs, test.level, test.level == "debug", true)
			if err := log.Print("feat/x"); err != nil {
				t.Fatal(err)
			}
			if out.String() != "feat/x\n" || errs.Len() > 0 {
				t.Errorf("out %q, errs %q, want the line as is on out", out, errs)
			}
		})
	}
}

// A job that exited 0 fails up --wait but not bay: its error prints after a green ·, while any other error of Compose
// gets a red !.
func TestLogProgressJobExitedZero(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &bytes.Buffer{}, "info", false, true)
	log.tree, log.forceColor = true, true
	log.Begin("container start")
	log.Step("container start", "up")
	event, done := log.Progress("p")
	event(engine.ComposeLine{Message: "container p-job-1 exited (0)", Level: "error"})
	event(engine.ComposeLine{Message: "container p-web-1 exited (1)", Level: "error"})
	done()
	if text := out.String(); !strings.Contains(text, green+"·"+reset+" "+gray+"container p-job-1 exited (0)"+reset) ||
		!strings.Contains(text, red+"!"+reset+" "+gray+"container p-web-1 exited (1)") {
		t.Errorf("out %q", text)
	}
}

// The engine calls of a step that came before Compose print before its resources, not after them, also when the
// step printed its line first.
func TestLogProgressAfterAnEngineCall(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &bytes.Buffer{}, "info", false, false)
	log.tree = true
	log.Begin("container start")
	log.Step("container start", "up")
	log.Engine("docker", "network connect", "p_bay", 0)
	event, done := log.Progress("p")
	event(engine.ComposeLine{ID: "Container p-web-1", Status: "Done", Text: "Started"})
	done()
	want := "container\n  ✓ start              up\n    ↳ docker network connect p_bay  0ms\n    · web  Started\n"
	if got := out.String(); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

// One summary closes the Compose resources of a step: what the step prints next goes under it as any other line.
func TestLogSummaryAfterCompose(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &bytes.Buffer{}, "info", false, false)
	log.tree = true
	log.Begin("cargo connect services")
	log.Step("cargo connect services", "starting terra in main")
	event, done := log.Progress("p")
	event(engine.ComposeLine{ID: "Container p-terra-1", Status: "Done", Text: "Started"})
	done()
	log.List("cargo connect services", "started 1 service in main", "", []string{"terra"})
	log.Step("cargo connect services", "connected terra to x_bay")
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
	log := newLog(&out, &errOut, "info", false, false)
	log.tree = true
	log.Begin("container stop")
	log.Step("container stop", "orbit")
	log.Engine("docker", "compose stop", "orbit", time.Millisecond)
	rows := log.rows
	log.Warn("the worktrees lose terra of main until bay start in main dock")
	if want := "container\n  ✓ stop               orbit\n    ↳ docker compose stop orbit  1ms\n"; out.String() != want {
		t.Errorf("out\n%q\nwant\n%q", out.String(), want)
	}
	if want := "\nbay: the worktrees lose terra of main until bay start in main dock\n"; errOut.String() != want {
		t.Errorf("err %q, want %q", errOut.String(), want)
	}
	if log.rows != rows+1 {
		t.Errorf("rows %d, want %d: the ↳ line only", log.rows, rows+1)
	}
}

// A warning or an error colors only bay:. On a terminal the command a ". Run " names goes on a line of its own; off one
// the message stays one line, for a script to read it whole.
func TestLogHint(t *testing.T) {
	message := "feat/x is already docked at ~/w. Run bay start feat/x"
	var tree bytes.Buffer
	log := newLog(&tree, &tree, "info", false, true)
	log.forceColor = true
	log.Error(message)
	log.Warn("main stops\nthe docks lose terra. Run bay start develop")
	want := red + "bay:" + reset + " feat/x is already docked at ~/w.\n     " + bold + "Run" + reset + ": bay start feat/x\n" +
		yellow + "bay:" + reset + " main stops\n     the docks lose terra.\n     " + bold + "Run" + reset + ": bay start develop\n"
	if tree.String() != want {
		t.Errorf("terminal:\ngot  %q\nwant %q", tree.String(), want)
	}
	var lines bytes.Buffer
	log = newLog(&lines, &lines, "info", false, false)
	log.Error(message)
	if want := "bay: " + message + "\n"; lines.String() != want {
		t.Errorf("off a terminal: got %q, want %q", lines.String(), want)
	}
}

// A hook command that writes nothing keeps the live line, and gets its line with its time once it ends.
func TestLogCommandWithNoOutput(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &bytes.Buffer{}, "info", false, false)
	log.tree = true
	start := log.start
	log.now = func() time.Time { start = start.Add(200 * time.Millisecond); return start }
	log.Begin("cargo run before")
	log.Step("cargo run before", "fresh: db")
	end := log.Command("cargo run before", "db", "just snapshot")
	if log.lv.call != "↳ just snapshot" {
		t.Errorf("live line call %q, want the command", log.lv.call)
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
	log := newLog(&out, &bytes.Buffer{}, "info", false, false)
	log.tree = true
	log.Begin("cargo run before")
	log.Step("cargo run before", "fresh: db")
	writer, _, done := log.Nest("cargo run before")
	end := log.Command("cargo run before", "db", "read -p 'Drop db? ' a")
	writer.Write([]byte("Drop db? ")) //nolint:errcheck // a buffer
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
	log.living(func(live *liveLine) { live.since = time.Now().Add(-time.Minute); log.drawLive() })
	if out.Len() != 0 {
		t.Errorf("live line drew %q while the command ran", out.String())
	}
	end()
	log.End("cargo run before", time.Second, errors.New("db failed"))
	if want := "  ✗ run before\n"; out.String() != want {
		t.Errorf("failure got %q, want %q", out.String(), want)
	}
}

// A time reads in milliseconds under a second, in seconds under a minute, and in minutes and seconds above.
func TestDuration(t *testing.T) {
	for elapsed, want := range map[time.Duration]string{
		120 * time.Millisecond:    "120ms",
		1400 * time.Millisecond:   "1.4s",
		59900 * time.Millisecond:  "59.9s",
		59960 * time.Millisecond:  "1m00s",
		time.Minute:               "1m00s",
		137500 * time.Millisecond: "2m18s",
		61 * time.Minute:          "61m00s",
	} {
		if got := duration(elapsed); got != want {
			t.Errorf("duration(%v) = %q, want %q", elapsed, got, want)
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
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			log := newLog(&out, &bytes.Buffer{}, test.level, false, false)
			log.tree = test.tree
			log.now = func() time.Time { return log.start }
			log.Step("cargo run before", "idle: no before command")
			if out.String() != test.want {
				t.Errorf("got %q, want %q", out.String(), test.want)
			}
		})
	}
}

// The tree paints the phase bold in its hue, a summary gray with its count and its resource strong, and each item of a
// list gray after a green ·. Off a terminal the marks go.
func TestLogMarks(t *testing.T) {
	summary := run.Count("2") + " services reachable on " + run.Name("x_bay")
	var tree bytes.Buffer
	log := newLog(&tree, &tree, "info", false, true)
	log.tree, log.forceColor = true, true
	log.List("cargo connect services", summary, "", []string{"db", "s3"})
	item := "    " + green + "·" + reset + " " + gray
	want := bold + orange + "cargo" + reset + "\n  " + green + "✓" + reset + " " + bold + pad("connect services") + reset +
		gray + reset + bold + "2" + reset + gray + " services reachable on " + reset + bold + "x_bay" + reset + gray + reset +
		"\n" + item + "db" + reset + "\n" + item + "s3" + reset + "\n"
	if tree.String() != want {
		t.Errorf("tree:\ngot  %q\nwant %q", tree.String(), want)
	}
	var lines bytes.Buffer
	log = newLog(&lines, &lines, "info", false, false)
	log.now = func() time.Time { return log.start }
	log.List("cargo connect services", summary, "", []string{"db"})
	if want := "  0.0s  cargo      connect services   2 services reachable on x_bay\n"; !strings.HasPrefix(lines.String(), want) {
		t.Errorf("lines: got %q, want it to start with %q", lines.String(), want)
	}
}

// After Hold, the output of the command comes between the steps and the line with the time, which ends it.
func TestLogHoldPrintsTheTimeLast(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &out, "info", false, false)
	log.tree = true
	log.now = func() time.Time { return log.start }
	log.Begin("network create")
	log.Step("network create", "x_bay")
	log.End("network create", time.Second, nil)
	log.Hold()
	out.WriteString("urls\n")
	log.Close()
	if want := "network\n  ✓ create             x_bay\n\nurls\n\ndone in 0ms: network 1.0s\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// A step the tree hides adds no time to its phase, which has no heading.
func TestLogIdleStepHasNoTime(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &out, "info", false, false)
	log.tree = true
	log.now = func() time.Time { return log.start }
	log.Begin("network create")
	log.Step("network create", "x_bay")
	log.End("network create", time.Second, nil)
	log.Begin("cargo run after")
	log.Step("cargo run after", "idle: no after command")
	log.End("cargo run after", time.Millisecond, nil)
	log.Close()
	if want := "network\n  ✓ create             x_bay\n\ndone in 0ms: network 1.0s\n\n"; out.String() != want {
		t.Errorf("got\n%q\nwant\n%q", out.String(), want)
	}
}

// A call that changed nothing says why in place of its time, on a line of its own in the tree and off a terminal.
func TestLogUnchanged(t *testing.T) {
	run := func(log *Log) {
		log.now = func() time.Time { return log.start }
		log.Begin("cargo connect services")
		log.Step("cargo connect services", "connect dock x_bay to main")
		log.Unchanged("docker", "network connect", "x_bay terra", "already connected")
		log.Unchanged("docker", "network connect", "x_bay sol", "already connected")
		log.Engine("docker", "network connect", "x_bay luna", 41*time.Millisecond)
		log.End("cargo connect services", time.Millisecond, nil)
	}
	var tree bytes.Buffer
	log := newLog(&tree, &tree, "info", false, false)
	log.tree = true
	run(log)
	want := "cargo\n  ✓ connect services   connect dock x_bay to main\n" +
		"    ↳ docker network connect x_bay terra  already connected\n" +
		"    ↳ docker network connect x_bay sol  already connected\n" +
		"    ↳ docker network connect x_bay luna  41ms\n"
	if tree.String() != want {
		t.Errorf("tree:\ngot  %q\nwant %q", tree.String(), want)
	}
	var lines bytes.Buffer
	log = newLog(&lines, &lines, "info", false, false)
	run(log)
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
	run := func(log *Log) {
		log.now = func() time.Time { return log.start }
		log.Begin("container start")
		log.Step("container start", "7 of 8 containers up in 3s")
		log.Engine("docker", "network connect", "a_bay terra", 10*time.Millisecond)
		log.Step("container start", "reconnect dock a_bay to main")
		log.Engine("docker", "network connect", "b_bay terra", 20*time.Millisecond)
		log.Step("container start", "reconnect dock b_bay to main")
		log.End("container start", time.Second, nil)
	}
	var tree bytes.Buffer
	log := newLog(&tree, &tree, "info", false, false)
	log.tree = true
	run(log)
	want := "container\n  ✓ start              7 of 8 containers up in 3s\n    · reconnect dock a_bay to main\n" +
		"    ↳ docker network connect a_bay terra  10ms\n    · reconnect dock b_bay to main\n" +
		"    ↳ docker network connect b_bay terra  20ms\n"
	if tree.String() != want {
		t.Errorf("tree:\ngot  %q\nwant %q", tree.String(), want)
	}
	var lines bytes.Buffer
	log = newLog(&lines, &lines, "info", false, false)
	run(log)
	want = "  0.0s  container  start              7 of 8 containers up in 3s\n" +
		"  0.0s  docker     network connect    a_bay terra  10ms\n" +
		"  0.0s  container  start              reconnect dock a_bay to main\n" +
		"  0.0s  docker     network connect    b_bay terra  20ms\n" +
		"  0.0s  container  start              reconnect dock b_bay to main\n"
	if lines.String() != want {
		t.Errorf("lines:\ngot  %q\nwant %q", lines.String(), want)
	}
}

// lockedBuffer is a buffer a timer of the log writes to while the test reads it.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (buffer *lockedBuffer) Write(data []byte) (int, error) {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	return buffer.buf.Write(data)
}

func (buffer *lockedBuffer) String() string {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	return buffer.buf.String()
}

func (buffer *lockedBuffer) Len() int { return len(buffer.String()) }

func (buffer *lockedBuffer) Reset() {
	buffer.mu.Lock()
	defer buffer.mu.Unlock()
	buffer.buf.Reset()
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
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			log := newLog(&out, &out, test.level, false, false)
			log.tree, log.now = test.tree, func() time.Time { return log.start }
			log.Begin("cargo resolve sources")
			log.List("cargo resolve sources", "quiet: from dock main", "", []string{"db", "bundle"})
			log.End("cargo resolve sources", time.Millisecond, nil)
			if out.String() != test.want {
				t.Errorf("got\n%q\nwant\n%q", out.String(), test.want)
			}
		})
	}
}

// A step that has no line when Compose starts gets a bare one, for Compose to go under, and its result fills that line
// in place once Compose ends. A failure then marks the filled line ✗ in place too.
func TestLogStepLineFilledAfterCompose(t *testing.T) {
	for _, fails := range []bool{false, true} {
		var out bytes.Buffer
		log := newLog(&out, &bytes.Buffer{}, "info", false, false)
		log.tree = true
		log.Begin("container start")
		event, done := log.Progress("p")
		event(engine.ComposeLine{ID: "Container p-web-1", Status: "Healthy", Text: "Healthy"})
		done()
		log.Step("container start", "1 of 1 containers up")
		log.Step("container start", "reconnect dock x_bay to main")
		var err error
		want := "container\n  ✓ start\n    · web  Healthy\n\x1b[2A\r  ✓ start              1 of 1 containers up\x1b[K\x1b[2B\r" +
			"    · reconnect dock x_bay to main\n"
		if fails {
			err = errors.New("boom")
			want += "\x1b[3A\r  ✗\x1b[3B\r"
		}
		log.End("container start", time.Millisecond, err)
		if out.String() != want {
			t.Errorf("fails %v: got\n%q\nwant\n%q", fails, out.String(), want)
		}
	}
}

func TestLogTilde(t *testing.T) {
	tests := []struct {
		name, home, path, want string
	}{
		{name: "under home", home: "/h", path: "/h/code/orbit", want: "~/code/orbit"},
		{name: "home itself", home: "/h", path: "/h", want: "~"},
		{name: "a sibling of home", home: "/h", path: "/home/x", want: "/home/x"},
		{name: "no home", home: "", path: "/h/code", want: "/h/code"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			log := newLog(&bytes.Buffer{}, &bytes.Buffer{}, "info", false, false)
			log.home = test.home
			if got := log.Tilde(test.path); got != test.want {
				t.Errorf("Tilde(%q) = %q, want %q", test.path, got, test.want)
			}
		})
	}
}
