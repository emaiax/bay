package pipeline

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type dock struct{ project string }

func (fakeDock dock) DebugValue() string { return fakeDock.project }

type debugState struct {
	Shared
	Dock       dock
	Branch     string
	Modes      map[string]string
	Kept       []string
	Worktree   bool
	unexported string
}

func TestDebugWrite(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 11, 22, 17, 4, 5, 0, time.FixedZone("", -3*3600))
	workflowState := &debugState{DryRun: true, Done: []string{"worktree create"}, Dock: dock{"orbit-feat-x"},
		Branch: "feat/x", Modes: map[string]string{"db": "share"}, Kept: []string{"a b"}, unexported: "no"}
	cases := []struct {
		name string
		d    Debug
		code int
		err  string
		want string
	}{
		{"writes the command, the state and the variables", Debug{Root: root, State: workflowState, Now: func() time.Time { return now },
			Vars: func() ([]string, error) { return []string{"COMPOSE_PROJECT_NAME=orbit-feat-x", "BAY_HOST=feat x"}, nil }},
			1, "worktree exists\nDone: worktree create",
			"BAY_DEBUG_COMMAND=\"bay dock feat/x --debug\"\nBAY_DEBUG_EXIT=1\nBAY_DEBUG_ERROR=\"worktree exists\\nDone: worktree create\"\n" +
				"BAY_DEBUG_AT=2026-11-22T17:04:05-03:00\nBAY_CONTEXT_DRY_RUN=true\nBAY_CONTEXT_DONE=\"[\\\"worktree create\\\"]\"\n" +
				"BAY_CONTEXT_DOCK=orbit-feat-x\nBAY_CONTEXT_BRANCH=feat/x\nBAY_CONTEXT_MODES=\"{\\\"db\\\":\\\"share\\\"}\"\n" +
				"BAY_CONTEXT_KEPT=\"[\\\"a b\\\"]\"\nCOMPOSE_PROJECT_NAME=orbit-feat-x\nBAY_HOST=\"feat x\"\n"},
		{"says when the variables could not be read, and skips no error", Debug{Root: root, Now: func() time.Time { return now },
			Vars: func() ([]string, error) { return nil, errors.New("compose failed") }}, 0, "",
			"BAY_DEBUG_COMMAND=\"bay dock feat/x --debug\"\nBAY_DEBUG_EXIT=0\nBAY_DEBUG_AT=2026-11-22T17:04:05-03:00\n" +
				"BAY_DEBUG_VARS_ERROR=\"compose failed\"\n"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			path, err := test.d.Write([]string{"dock", "feat/x", "--debug"}, test.code, test.err)
			if err != nil || path != filepath.Join(root, ".bay.env") {
				t.Fatalf("Write = %q, %v", path, err)
			}
			got, _ := os.ReadFile(path)
			if string(got) != test.want {
				t.Errorf("got\n%s\nwant\n%s", got, test.want)
			}
		})
	}
}

// A .bay.env that a branch versions as a link out of the worktree is refused, and the file it points at stays
func TestDebugWriteRefusesALinkOutOfTheRoot(t *testing.T) {
	dir := t.TempDir()
	root, outside := filepath.Join(dir, "repo"), filepath.Join(dir, "zshrc")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outside, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../zshrc", filepath.Join(root, ".bay.env")); err != nil {
		t.Fatal(err)
	}
	_, err := Debug{Root: root}.Write([]string{"ls"}, 0, "")
	if err == nil || !strings.HasPrefix(err.Error(), "cannot write "+filepath.Join(root, ".bay.env")+": ") {
		t.Errorf("err = %v, want one that names the file", err)
	}
	if got, _ := os.ReadFile(outside); string(got) != "mine\n" {
		t.Errorf("the file outside became %q", got)
	}
}

func TestSnake(t *testing.T) {
	for name, want := range map[string]string{"DryRun": "dry_run", "ContainersOf": "containers_of", "URLs": "urls", "HTTPServer": "http_server", "Stack": "stack"} {
		if got := snake(name); got != want {
			t.Errorf("snake(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestDumpKinds(t *testing.T) {
	type cfg struct{ Project string }
	value := struct {
		Port   uint16
		Count  int32
		Config cfg
	}{8080, 3, cfg{"orbit"}}
	got := contextLines(value)
	want := []string{"BAY_CONTEXT_PORT=8080", "BAY_CONTEXT_COUNT=3", `BAY_CONTEXT_CONFIG="{\"Project\":\"orbit\"}"`}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

// quote scrubs, one U+FFFD per invalid sequence, then writes JSON.
func TestQuoteScrubsThenWritesJSON(t *testing.T) {
	cases := [][2]string{
		{"\x61\xe2\x82", "\x22\x61\xef\xbf\xbd\x22"},
		{"\x61\xe2\x82\x41", "\x22\x61\xef\xbf\xbd\x41\x22"},
		{"\xff\xff", "\x22\xef\xbf\xbd\xef\xbf\xbd\x22"},
		{"\xc3\x41", "\x22\xef\xbf\xbd\x41\x22"},
		{"\xf0\x9f\x98\x41", "\x22\xef\xbf\xbd\x41\x22"},
		{"\xe2\x82\xe2\x82\xac", "\x22\xef\xbf\xbd\xe2\x82\xac\x22"},
		{"\xe0\x80\x78", "\x22\xef\xbf\xbd\xef\xbf\xbd\x78\x22"},
		{"\xed\xa0\x80", "\x22\xef\xbf\xbd\xef\xbf\xbd\xef\xbf\xbd\x22"},
		{"\x61\xe2\x80\xa8\x62", "\x22\x61\xe2\x80\xa8\x62\x22"},
		{"\x78\x20\x3c\x79\x3e\x20\x26\x20\x7a", "\x22\x78\x20\x3c\x79\x3e\x20\x26\x20\x7a\x22"},
		{"\x6f\x6b", "\x6f\x6b"},
	}
	for _, test := range cases {
		if got := quote(test[0]); got != test[1] {
			t.Errorf("quote(%q) = %q, want %q", test[0], got, test[1])
		}
	}
}

func TestContextLinesInline(t *testing.T) {
	type hooks struct {
		Confirm func() bool
		Name    string `bay:"who"`
	}
	type group struct {
		Branch string
		Slot   int
	}
	value := struct {
		Hooks hooks `bay:",inline"`
		Dock  group `bay:",inline"`
		Other group
	}{hooks{func() bool { return true }, "x"}, group{"feat/x", 1}, group{"b", 2}}
	got := contextLines(value)
	want := []string{"BAY_CONTEXT_WHO=x", "BAY_CONTEXT_BRANCH=feat/x", "BAY_CONTEXT_SLOT=1",
		`BAY_CONTEXT_OTHER="{\"Branch\":\"b\",\"Slot\":2}"`}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// ContextKeys walks the zero groups too, and leaves out what contextLines leaves out: funcs, bay:"-" and unexported
// fields. A duplicate stays in the list, for the test of a state to find
func TestContextKeysListsEveryFieldSetOrNot(t *testing.T) {
	type hooks struct {
		Confirm func() bool
		Name    string `bay:"who"`
	}
	type group struct {
		Branch string
		Slot   int
	}
	value := struct {
		Hooks   hooks  `bay:",inline"`
		Dock    group  `bay:",inline"`
		Again   group  `bay:",inline"`
		Console string `bay:"-"`
	}{}
	got := ContextKeys(value)
	want := []string{"WHO", "BRANCH", "SLOT", "BRANCH", "SLOT"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

type quietWatcher struct{}

func (quietWatcher) Begin(string)                     {}
func (quietWatcher) End(string, time.Duration, error) {}

// The watcher of the trace says nothing of the state, so .bay.env leaves it out even when it is set
func TestContextLinesLeaveOutTheWatcher(t *testing.T) {
	value := struct{ Shared }{Shared{Watch: quietWatcher{}, DryRun: true}}
	got := contextLines(value)
	if want := []string{"BAY_CONTEXT_DRY_RUN=true"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
