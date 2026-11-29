package engine

import (
	"bytes"
	"context"
	"errors"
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

// shown is a log that shows the output of Compose on w, the terminal when terminal is true, or nowhere when w is nil.
type shown struct {
	w        io.Writer
	terminal bool
}

func (shown) Debug(string)                                 {}
func (shown) Engine(string, string, string, time.Duration) {}
func (s shown) Output() (io.Writer, bool)                  { return s.w, s.terminal }

// fakeDocker puts a docker that runs script first in PATH, and gives its directory.
func fakeDocker(t *testing.T, script string) string {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	return bin
}

// up, stop and down show the output of Compose: the terminal gets it straight, a stream a line at a time, and under
// --quiet only the error keeps it.
func TestComposeShowsOutput(t *testing.T) {
	// The docker tells whether its stdout is a pipe of bay or the terminal bay gave it.
	script := "if [ -p /dev/stdout ]; then echo piped; else echo direct; fi\necho err >&2\n"
	calls := []struct {
		name string
		call func(Docker, string) error
	}{
		{"up", func(d Docker, dir string) error { return d.ComposeUp(t.Context(), "p", dir, nil) }},
		{"stop", func(d Docker, dir string) error { return d.ComposeStop(t.Context(), "p", dir, nil) }},
		{"down", func(d Docker, dir string) error { return d.ComposeDown(t.Context(), "p", dir, nil) }},
	}
	cases := []struct {
		name     string
		terminal bool
		quiet    bool
		out      string
	}{
		{"terminal", true, false, "direct\nerr\n"},
		{"lines", false, false, "piped\nerr\n"},
		{"quiet", false, true, ""},
	}
	for _, c := range calls {
		for _, tc := range cases {
			t.Run(c.name+" "+tc.name, func(t *testing.T) {
				bin := fakeDocker(t, script)
				out, err := os.CreateTemp(t.TempDir(), "out")
				if err != nil {
					t.Fatal(err)
				}
				log := shown{out, tc.terminal}
				if tc.quiet {
					log = shown{}
				}
				if err := c.call(NewDocker(log, bin), bin); err != nil {
					t.Fatal(err)
				}
				if got, _ := os.ReadFile(out.Name()); string(got) != tc.out {
					t.Errorf("output %q, want %q", got, tc.out)
				}
			})
		}
	}
}

// A failed stop keeps the end of the output of Compose in its error, also when the lines went to a stream.
func TestComposeShownFailure(t *testing.T) {
	bin := fakeDocker(t, "echo stopping\necho gone wrong >&2\nexit 1\n")
	var out bytes.Buffer
	err := NewDocker(shown{w: &out}, bin).ComposeStop(t.Context(), "p", bin, nil)
	if want := "docker compose -p p stop: stopping\ngone wrong"; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if out.String() != "stopping\ngone wrong\n" {
		t.Errorf("output %q", out.String())
	}
}

// A line longer than the buffer of a bufio.Scanner must neither stop the reads nor hang up the command.
func TestStreamReadsLongLines(t *testing.T) {
	bin := fakeDocker(t, "head -c 100000 /dev/zero | tr '\\0' x\necho\nfor i in 1 2 3 4 5 6; do echo line $i; done\nexit 1\n")
	err := NewDocker(shown{w: io.Discard}, bin).stream(t.Context(), "p", bin, nil, io.Discard, false, "up")
	want := "docker compose -p p up: line 2\nline 3\nline 4\nline 5\nline 6"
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

// Ctrl-C interrupts Compose rather than killing it, so it can put the terminal back as it found it.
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
