package main

import (
	"os"
	"syscall"
	"testing"

	"github.com/emaiax/bay/internal/engine"
)

func TestWidthReadsColumns(t *testing.T) {
	if got := width(map[string]string{"COLUMNS": "120"}); got != 120 {
		t.Errorf("width(COLUMNS=120) = %d, want 120", got)
	}
	// A width below 10 is not one a table fits in, so it falls back to the terminal, then 80.
	for _, env := range []string{"5", "abc", ""} {
		if got := width(map[string]string{"COLUMNS": env}); got < 10 {
			t.Errorf("width(COLUMNS=%q) = %d, want 10 or more", env, got)
		}
	}
}

func TestTagOfKeepsOnlyATag(t *testing.T) {
	for version, want := range map[string]string{
		"v0.1.0":                               "v0.1.0",
		"v0.1.0-rc.1":                          "v0.1.0-rc.1",
		"(devel)":                              "",
		"":                                     "",
		"v0.0.0-20261126120000-0123456789ab":   "",
		"v0.1.1-0.20261126120000-0123456789ab": "",
		"v0.1.1-0.20261126120000-0123456789ab+dirty": "",
		"v0.1.0+dirty": "",
	} {
		if got := tagOf(version); got != want {
			t.Errorf("tagOf(%q) = %q, want %q", version, got, want)
		}
	}
}

// The first Ctrl-C cancels the steps, the second ends bay when no docker call runs, and a hang-up ends it at once.
func TestEscalate(t *testing.T) {
	cases := []struct {
		name    string
		signals []os.Signal
		stopped bool
		code    int
	}{
		{"one Ctrl-C", []os.Signal{os.Interrupt}, true, -1},
		{"two Ctrl-C, no call", []os.Signal{os.Interrupt, os.Interrupt}, true, 130},
		{"SIGTERM then Ctrl-C", []os.Signal{syscall.SIGTERM, os.Interrupt}, true, 130},
		{"hang-up", []os.Signal{syscall.SIGHUP}, false, 129},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			signals := make(chan os.Signal, len(test.signals))
			for _, signal := range test.signals {
				signals <- signal
			}
			close(signals)
			stopped, code := false, -1
			escalate(signals, func() { stopped = true }, engine.NewGroups(), func(exitCode int) { code = exitCode })
			if stopped != test.stopped || code != test.code {
				t.Errorf("stopped %v, exit %d, want %v, %d", stopped, code, test.stopped, test.code)
			}
		})
	}
}
