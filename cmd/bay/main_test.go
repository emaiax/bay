package main

import (
	"testing"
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
	for v, want := range map[string]string{
		"v0.1.0":                               "v0.1.0",
		"v0.1.0-rc.1":                          "v0.1.0-rc.1",
		"(devel)":                              "",
		"":                                     "",
		"v0.0.0-20261126120000-0123456789ab":   "",
		"v0.1.1-0.20261126120000-0123456789ab": "",
		"v0.1.1-0.20261126120000-0123456789ab+dirty": "",
		"v0.1.0+dirty": "",
	} {
		if got := tagOf(v); got != want {
			t.Errorf("tagOf(%q) = %q, want %q", v, got, want)
		}
	}
}
