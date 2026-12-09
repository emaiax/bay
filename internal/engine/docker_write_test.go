package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFailure(t *testing.T) {
	err := errors.New("docker compose -p x up: 1\n2\n3\n4\n5\n6\n")
	if got := lastLines(err.Error()); got != "2\n3\n4\n5\n6" {
		t.Errorf("lastLines = %q", got)
	}
	failed := []exitedContainer{{"sidekiq", "Exited (17) 3 minutes ago"}, {"web", "Exited (1) now"}}
	if got := failure(err, failed); got != "2\n3\n4\n5\n6\nExited: sidekiq (17), web (1)" {
		t.Errorf("failure = %q", got)
	}
}

// shown is a log that writes each event of Compose to w as one line, or nowhere when w is nil, as under --quiet.
type shown struct{ w io.Writer }

func (shown) Debug(string)                                 {}
func (shown) Engine(string, string, string, time.Duration) {}
func (s shown) Progress(string) (func(ComposeLine), func()) {
	if s.w == nil {
		return nil, func() {}
	}
	// Write, not io.WriteString: a writer that embeds bytes.Buffer would skip its own Write.
	return func(e ComposeLine) { s.w.Write([]byte(e.String() + "\n")) }, func() {} //nolint:errcheck // a test buffer
}

// fakeDocker puts a docker that runs script first in PATH, and gives its directory.
func fakeDocker(t *testing.T, script string) string {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	return bin
}

// up, stop and down run Compose with --progress json and hand each line to the log as an event, and under --quiet
// only the error keeps the output.
func TestComposeShowsOutput(t *testing.T) {
	script := "echo \"$*\" >&2\necho '{\"id\":\"Container p-web-1\",\"status\":\"Done\",\"text\":\"Started\"}' >&2\n"
	calls := []struct {
		name, args string
		call       func(Docker, string) error
	}{
		{"up", "compose -p p --progress json up -d --wait", func(d Docker, dir string) error {
			return d.ComposeUp(t.Context(), "p", dir, nil)
		}},
		{"stop", "compose -p p --progress json stop", func(d Docker, dir string) error {
			return d.ComposeStop(t.Context(), "p", dir, nil)
		}},
		{"down", "compose -p p --progress json down --remove-orphans", func(d Docker, dir string) error {
			return d.ComposeDown(t.Context(), "p", dir, nil)
		}},
	}
	for _, c := range calls {
		for _, quiet := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s quiet %v", c.name, quiet), func(t *testing.T) {
				bin := fakeDocker(t, script)
				var out bytes.Buffer
				log := shown{&out}
				want := c.args + "\nContainer p-web-1 Started\n"
				if quiet {
					log, want = shown{}, ""
				}
				if err := c.call(NewDocker(log, bin), bin); err != nil {
					t.Fatal(err)
				}
				if out.String() != want {
					t.Errorf("output %q, want %q", out.String(), want)
				}
			})
		}
	}
}

// A Compose that refuses --progress json, as one older than the flag does, runs again without it, as under --quiet.
func TestComposeWithoutProgressJSON(t *testing.T) {
	script := "case \"$*\" in *--progress*) echo 'unknown flag: --progress' >&2; exit 1;; esac\necho \"$*\" >> calls\n"
	bin := fakeDocker(t, script)
	var out bytes.Buffer
	if err := NewDocker(shown{&out}, bin).ComposeStop(t.Context(), "p", bin, nil); err != nil {
		t.Fatal(err)
	}
	calls, err := os.ReadFile(filepath.Join(bin, "calls"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(calls); got != "compose -p p stop\n" || out.Len() != 0 {
		t.Errorf("calls %q, output %q", got, out.String())
	}
}

// Each line of --progress json becomes a ComposeLine: a resource, an error or a warning of Compose, and a line that
// is no JSON passes as a message.
func TestParseComposeLine(t *testing.T) {
	cases := []struct {
		line string
		want ComposeLine
	}{
		{`{"id":"Container p-web-1","status":"Working","text":"Waiting"}`,
			ComposeLine{ID: "Container p-web-1", Status: "Working", Text: "Waiting"}},
		{`{"id":"235378d388b7","parent_id":"Image busybox:1.35","status":"Done","text":"Pull complete","details":"0B","percent":100}`,
			ComposeLine{ID: "235378d388b7", Parent: "Image busybox:1.35", Status: "Done", Text: "Pull complete", Details: "0B"}},
		{`{"error":true}`, ComposeLine{}},
		{`{"error":true,"msg":"pull access denied"}`, ComposeLine{Message: "pull access denied"}},
		{`{"error":true,"message":"container p-job-1 exited (0)"}`,
			ComposeLine{Message: "container p-job-1 exited (0)", Level: "error"}},
		{`{"level":"warning","msg":"Warning: No resource found to remove for project \"p\".","time":"2026-12-02T01:50:26-03:00"}`,
			ComposeLine{Message: `Warning: No resource found to remove for project "p".`, Level: "warning"}},
		{"unknown flag: --progress", ComposeLine{Message: "unknown flag: --progress"}},
		{`{"other":1}`, ComposeLine{Message: `{"other":1}`}},
	}
	for _, tc := range cases {
		if got := parseComposeLine(tc.line); got != tc.want {
			t.Errorf("parseComposeLine(%s) = %+v, want %+v", tc.line, got, tc.want)
		}
	}
}

// A failed stop keeps the end of the output of Compose in its error, also when the lines went to a stream.
func TestComposeShownFailure(t *testing.T) {
	bin := fakeDocker(t, "echo stopping\necho gone wrong >&2\nexit 1\n")
	var out bytes.Buffer
	err := NewDocker(shown{w: &out}, bin).ComposeStop(t.Context(), "p", bin, nil)
	if want := "docker compose -p p --progress json stop: stopping\ngone wrong"; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if out.String() != "stopping\ngone wrong\n" {
		t.Errorf("output %q", out.String())
	}
}

// A line longer than the buffer of a bufio.Scanner must neither stop the reads nor hang up the command.
func TestStreamReadsLongLines(t *testing.T) {
	bin := fakeDocker(t, "head -c 100000 /dev/zero | tr '\\0' x\necho\nfor i in 1 2 3 4 5 6; do echo line $i; done\nexit 1\n")
	err := NewDocker(shown{w: io.Discard}, bin).stream(t.Context(), "p", bin, nil, func(ComposeLine) {}, "up")
	want := "docker compose -p p --progress json up: line 2\nline 3\nline 4\nline 5\nline 6"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

// Compose calls turn off the hints of the Docker CLI, which call an up that bay recovers from a Compose error to fix.
// Under --quiet the error keeps the last lines, which a hint would take.
func TestComposeHasNoHints(t *testing.T) {
	for _, log := range []shown{{w: io.Discard}, {}} {
		bin := fakeDocker(t, "echo \"hints=$DOCKER_CLI_HINTS\" >&2\nexit 1\n")
		err := NewDocker(log, bin).ComposeStop(t.Context(), "p", bin, nil)
		if err == nil || !strings.HasSuffix(err.Error(), ": hints=false") {
			t.Errorf("shown %v: err = %v", log.w != nil, err)
		}
	}
}

// Ctrl-C interrupts Compose rather than killing it, so it can stop what it started.
func TestComposeShownIsInterrupted(t *testing.T) {
	bin := fakeDocker(t, "trap 'echo interrupted; exit 130' INT\necho ready\nwhile :; do sleep 0.1; done\n")
	ctx, cancel := context.WithCancel(t.Context())
	out := &cancelOn{line: "ready", cancel: cancel}
	err := NewDocker(shown{w: out}, bin).ComposeStop(ctx, "p", bin, nil)
	if !errors.Is(err, context.Canceled) || out.String() != "ready\ninterrupted\n" {
		t.Errorf("err = %v, output %q", err, out.String())
	}
}

// cancelOn is a buffer that cancels once it gets line.
type cancelOn struct {
	bytes.Buffer
	line   string
	cancel func()
}

func (c *cancelOn) Write(p []byte) (int, error) {
	if strings.TrimSpace(string(p)) == c.line {
		defer c.cancel()
	}
	return c.Buffer.Write(p)
}

// A name in unset leaves the environment of a Compose call, so Compose reads it from the .env of dir, while the
// project stays the one bay gives.
func TestComposeUnsets(t *testing.T) {
	t.Setenv("PHX_HOST", "main.localhost")
	t.Setenv("PORT", "4000")
	for _, log := range []shown{{w: io.Discard}, {}} {
		bin := fakeDocker(t, "echo \"PHX_HOST=${PHX_HOST-none} PORT=$PORT P=$COMPOSE_PROJECT_NAME\" >&2\nexit 1\n")
		err := NewDocker(log, bin).ComposeStop(t.Context(), "p", bin, []string{"PHX_HOST", "COMPOSE_PROJECT_NAME"})
		if err == nil || !strings.HasSuffix(err.Error(), ": PHX_HOST=none PORT=4000 P=p") {
			t.Errorf("shown %v: err = %v", log.w != nil, err)
		}
	}
}

// ComposeUp waits for the containers, ComposeUpNoWait returns once Compose started them.
func TestComposeUpWaitsOrNot(t *testing.T) {
	cases := []struct {
		name string
		call func(Docker, string) error
		want string
	}{
		{"wait", func(d Docker, dir string) error { return d.ComposeUp(t.Context(), "p", dir, nil) }, "compose -p p --progress json up -d --wait\n"},
		{"wait for services", func(d Docker, dir string) error { return d.ComposeUp(t.Context(), "p", dir, nil, "db") },
			"compose -p p --progress json up -d --wait db\n"},
		{"no wait", func(d Docker, dir string) error { return d.ComposeUpNoWait(t.Context(), "p", dir, nil) }, "compose -p p --progress json up -d\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bin := fakeDocker(t, "echo \"$@\"\n")
			var out bytes.Buffer
			if err := tc.call(NewDocker(shown{w: &out}, bin), bin); err != nil || out.String() != tc.want {
				t.Errorf("err = %v, docker got %q, want %q", err, out.String(), tc.want)
			}
		})
	}
}
