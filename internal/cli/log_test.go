package cli

import (
	"bytes"
	"errors"
	"os"
	"testing"
	"time"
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
                       b/.env (localhost:3 -> localhost:4)
network
  ✓ create             x_bay
    ↳ docker network create x_bay  80ms
cargo
  ✓ connect services   connected terra, sol, luna, mars to x_bay
    ↳ docker network connect x_bay ×4  40ms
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
  4.0s  docker     network connect    x_bay ×4  40ms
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
		{"in the tree", "info", true, "cargo\n  ✓ drop volumes       3 volumes\n                       db\n                       s3\n" +
			"                       redis\n    ↳ docker volume rm ×3  3ms\n"},
		{"in the tree under --verbose, with the names", "debug", true, "cargo\n  ✓ drop volumes       3 volumes\n" +
			"                       db\n                       s3\n                       redis\n    ↳ docker volume rm x_db, x_s3, x_redis  3ms\n"},
		{"off a terminal, one line each with the full name", "info", false, "  0.0s  docker     volume rm          x_db, x_s3, x_redis  3ms\n" +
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

// Compose shows its output on the terminal or as lines at info and debug, nowhere under --quiet. On the terminal the
// step gets its line first, and the rows Compose draws are not counted, so a failed step gets a ✗ line of its own.
func TestLogOutput(t *testing.T) {
	cases := []struct {
		name, level string
		tree        bool
		wantOut     bool
		terminal    bool
		out         string
	}{
		{"shows nothing under --quiet", "error", true, false, false, ""},
		{"takes lines off a terminal, after the engine calls so far", "info", false, true, false,
			"  0.0s  docker     network create     a  1ms\n"},
		{"gives the terminal to Compose under the line of the step", "info", true, true, true,
			"containers\n  ✓ stop\n"},
		{"shows the same under --verbose", "debug", true, true, true, "containers\n  ✓ stop\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			l := NewLog(&out, &bytes.Buffer{}, tc.level, false, false)
			l.now = func() time.Time { return l.start }
			l.tree = tc.tree
			l.Begin("containers stop")
			if !tc.tree {
				l.Engine("docker", "network create", "a", time.Millisecond)
			}
			w, terminal := l.Output()
			if (w != nil) != tc.wantOut || terminal != tc.terminal || out.String() != tc.out {
				t.Errorf("Output() = %v, %v, out %q; want %v, %v, out %q", w != nil, terminal, out.String(), tc.wantOut,
					tc.terminal, tc.out)
			}
		})
	}
}

// A step that drew Compose on the terminal and then fails gets a ✗ line of its own: its rows are not known.
func TestLogFailedStepAfterCompose(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &bytes.Buffer{}, "info", false, false)
	l.tree = true
	l.Begin("containers start")
	l.Step("containers start", "up")
	w, _ := l.Output()
	w.Write([]byte("[+] Running 1/1\n")) //nolint:errcheck // a buffer
	l.End("containers start", time.Millisecond, errors.New("boom"))
	if want := "containers\n  ✓ start              up\n[+] Running 1/1\n  ✗ start\n"; out.String() != want {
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
