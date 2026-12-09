package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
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
func (shown) Unchanged(string, string, string, string)     {}
func (shown) Calling(string, string, string)               {}
func (shown) Ended()                                       {}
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
	err := NewDocker(shown{w: out}, bin).Grouped(NewGroups()).ComposeStop(ctx, "p", bin, nil)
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

// counted is a log that counts the blocks of Compose output it opens, and keeps each event.
type counted struct {
	shown
	blocks int
	events []string
}

func (c *counted) Progress(string) (func(ComposeLine), func()) {
	c.blocks++
	return func(e ComposeLine) { c.events = append(c.events, e.String()) }, func() {}
}

// An up that goes on past a job that exited 0 runs Compose twice, in one block of output: a resource the first up left
// waiting and the second one made healthy is one resource.
func TestComposeUpPastAJobIsOneBlock(t *testing.T) {
	bin := fakeDocker(t, `case "$*" in
*"--no-deps"*) echo '{"id":"Container p-bridge-1","status":"Done","text":"Healthy"}' >&2 ;;
*"up -d --wait"*) echo '{"id":"Container p-bridge-1","status":"Working","text":"Waiting"}' >&2
  echo '{"error":true,"message":"container p-probe-1 exited (0)"}' >&2; exit 1 ;;
"ps -a "*) printf 'bridge\trunning\tUp 1s\tb1\nprobe\texited\tExited (0) 1s ago\tp1\n' ;;
"inspect "*) echo false ;;
esac`)
	log := &counted{}
	if err := NewDocker(log, bin).ComposeUp(t.Context(), "p", bin, nil); err != nil {
		t.Fatal(err)
	}
	want := []string{"Container p-bridge-1 Waiting", "container p-probe-1 exited (0)", "Container p-bridge-1 Healthy"}
	if log.blocks != 1 || !slices.Equal(log.events, want) {
		t.Errorf("blocks = %d, events = %q, want 1 and %q", log.blocks, log.events, want)
	}
}

// A cancel interrupts the whole group of a Compose call once, the docker CLI and the plugin it runs, with its output
// shown or under --quiet. A second signal of the groups, the second Ctrl-C, interrupts it once more: Compose reads it as
// force. Once the call ended, the groups have nothing left to signal.
func TestComposeIsInterruptedAsAGroup(t *testing.T) {
	for _, tc := range []struct {
		name string
		log  shown
	}{{"shown", shown{w: io.Discard}}, {"quiet", shown{}}} {
		t.Run(tc.name, func(t *testing.T) {
			log := filepath.Join(t.TempDir(), "log")
			t.Setenv("INT_LOG", log)
			// The plugin in perl: a background job of sh starts with SIGINT ignored, and a trap of sh cannot take it back.
			bin := fakeDocker(t, `perl -e 'my $n = 0; $SIG{INT} = sub { open(my $f, ">>", $ENV{INT_LOG}); print $f "plugin\n";
close $f; exit 0 if ++$n >= 2 }; open(my $r, ">", "$ENV{INT_LOG}.ready"); close $r; sleep 1 while 1' &
plugin=$!
trap 'echo cli >> "$INT_LOG"' INT
while kill -0 $plugin 2>/dev/null; do wait $plugin; done
exit 130
`)
			groups := NewGroups()
			ctx, cancel := context.WithCancel(t.Context())
			ended := make(chan error, 1)
			go func() { ended <- NewDocker(tc.log, bin).Grouped(groups).ComposeStop(ctx, "p", bin, nil) }()
			lines := func() []string {
				data, _ := os.ReadFile(log)
				return strings.Fields(string(data))
			}
			waitFor := func(done func() bool) {
				for deadline := time.Now().Add(5 * time.Second); !done() && time.Now().Before(deadline); {
					time.Sleep(20 * time.Millisecond)
				}
			}
			waitFor(func() bool { _, err := os.Stat(log + ".ready"); return err == nil })
			cancel()
			waitFor(func() bool { return len(lines()) >= 2 })
			if !groups.Signal(syscall.SIGINT) {
				t.Error("the groups saw no call that runs")
			}
			if err := <-ended; !errors.Is(err, context.Canceled) {
				t.Errorf("err = %v", err)
			}
			got := lines()
			slices.Sort(got)
			if want := []string{"cli", "cli", "plugin", "plugin"}; !slices.Equal(got, want) {
				t.Errorf("interrupts = %q, want %q", got, want)
			}
			if groups.Signal(syscall.SIGINT) {
				t.Error("the groups still see the call once it ended")
			}
		})
	}
}
