package pipeline

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

type state struct {
	Shared
	Calls []string
}

// change is a mutating step that records Run or DryRun, and fails Run when fail is set.
type change struct {
	label string
	fail  error
}

func (c change) Label() string { return c.label }

func (c change) Run(_ context.Context, st *state) error {
	st.Calls = append(st.Calls, "run "+c.label)
	return c.fail
}

func (c change) DryRun(_ context.Context, st *state) error {
	st.Calls = append(st.Calls, "plan "+c.label)
	return nil
}

type check struct {
	ReadOnly
	label string
}

func (c check) Label() string { return c.label }

func (c check) Run(_ context.Context, st *state) error {
	st.Calls = append(st.Calls, "check "+c.label)
	return nil
}

// forgot is a step that changes something and declares neither kind.
type forgot struct{}

func (forgot) Label() string                         { return "forgot" }
func (forgot) Run(_ context.Context, _ *state) error { return nil }

type both struct{ ReadOnly }

func (both) Label() string                            { return "both" }
func (both) Run(_ context.Context, _ *state) error    { return nil }
func (both) DryRun(_ context.Context, _ *state) error { return nil }

var errBoom = errors.New("boom\nsecond line")

func TestPipeline(t *testing.T) {
	inner := Pipeline[state]{Name: "cargo copy", Steps: []Step[state]{change{label: "cargo copy volumes"}}}
	cases := []struct {
		name   string
		dryRun bool
		steps  []Step[state]
		calls  []string
		done   []string
		err    string
	}{
		{"runs every step in order", false, []Step[state]{check{label: "a"}, change{label: "b"}, inner},
			[]string{"check a", "run b", "run cargo copy volumes"}, []string{"b", "cargo copy volumes"}, ""},
		{"runs DryRun of a mutating step and Run of a read-only one under --dry-run", true,
			[]Step[state]{check{label: "a"}, change{label: "b"}, inner}, []string{"check a", "plan b", "plan cargo copy volumes"}, nil, ""},
		{"stops at the first error and names what changed", false,
			[]Step[state]{change{label: "a"}, check{label: "b"}, inner, change{label: "c", fail: errBoom}, change{label: "d"}},
			[]string{"run a", "check b", "run cargo copy volumes", "run c"}, []string{"a", "cargo copy volumes"},
			"boom\nsecond line\nDone: a, cargo copy volumes"},
		{"adds no Done line when nothing changed", false, []Step[state]{change{label: "a", fail: errBoom}},
			[]string{"run a"}, nil, "boom\nsecond line"},
		{"refuses a step with no DryRun under --dry-run", true, []Step[state]{forgot{}}, nil, nil,
			"pipeline.forgot defines no DryRun"},
		{"refuses a step that is both kinds under --dry-run", true, []Step[state]{both{}}, nil, nil,
			"pipeline.both is both read-only and mutating"},
		{"runs a step with no DryRun outside --dry-run, but never counts it", false, []Step[state]{forgot{}}, nil, nil, ""},
		{"refuses a step that is both kinds outside --dry-run too", false, []Step[state]{both{}}, nil, nil,
			"pipeline.both is both read-only and mutating"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := &state{DryRun: tc.dryRun}
			err := Pipeline[state]{Name: "bays dock", Steps: tc.steps}.Run(t.Context(), st)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != tc.err || !slices.Equal(st.Calls, tc.calls) || !slices.Equal(st.Done, tc.done) {
				t.Errorf("err %q calls %v done %v\nwant %q calls %v done %v", got, st.Calls, st.Done, tc.err, tc.calls, tc.done)
			}
		})
	}
}

func TestPipelineKeepsTheErrorType(t *testing.T) {
	st := &state{}
	err := Pipeline[state]{Name: "x", Steps: []Step[state]{change{label: "a"}, change{label: "b", fail: errBoom}}}.Run(t.Context(), st)
	if !errors.Is(err, errBoom) {
		t.Errorf("errors.Is(%v, errBoom) = false", err)
	}
}

func TestPipelineTraces(t *testing.T) {
	var lines []string
	st := &state{Debug: func(l string) { lines = append(lines, l) }}
	steps := []Step[state]{check{label: "worktree find target"}, Pipeline[state]{Name: "cargo copy",
		Steps: []Step[state]{change{label: "worktree create", fail: errBoom}}}}
	if err := (Pipeline[state]{Name: "bays dock", Steps: steps}).Run(t.Context(), st); !errors.Is(err, errBoom) {
		t.Fatalf("Run = %v, want errBoom", err)
	}
	ms := regexp.MustCompile(`\(\d+ms\)`)
	for i := range lines {
		lines[i] = ms.ReplaceAllString(lines[i], "(Nms)")
	}
	want := []string{
		"start workflow bays dock",
		"start action worktree find target", "end action worktree find target (Nms)",
		"start workflow cargo copy",
		"start action worktree create", "fail action worktree create: boom",
		"fail workflow cargo copy: boom",
		"fail workflow bays dock: boom",
	}
	if !slices.Equal(lines, want) {
		t.Errorf("trace\n%s\nwant\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

func TestPipelineAround(t *testing.T) {
	st := &state{}
	hint := func(_ context.Context, _ *state, run func() error) error {
		if err := run(); err != nil {
			return errors.Join(err, errors.New("hint"))
		}
		return nil
	}
	err := Pipeline[state]{Name: "x", Steps: []Step[state]{change{label: "a", fail: errBoom}}, Around: hint}.Run(t.Context(), st)
	if err == nil || !strings.HasSuffix(err.Error(), "\nhint") || !errors.Is(err, errBoom) {
		t.Errorf("Around error = %v", err)
	}
}

func TestLabel(t *testing.T) {
	for name, want := range map[string]string{"WorktreeCreate": "worktree create", "CargoBringFiles": "cargo bring files",
		"BaysUndockReleased": "bays undock released"} {
		if got := Label(name); got != want {
			t.Errorf("Label(%q) = %q, want %q", name, got, want)
		}
	}
}

type watch []string

func (w *watch) Begin(label string) { *w = append(*w, "begin "+label) }
func (w *watch) End(label string, _ time.Duration, err error) {
	*w = append(*w, fmt.Sprintf("end %s %t", label, err != nil))
}

func TestPipelineWatch(t *testing.T) {
	w := &watch{}
	st := &state{Watch: w}
	steps := []Step[state]{check{label: "a"}, Pipeline[state]{Name: "inner",
		Steps: []Step[state]{change{label: "b", fail: errBoom}}}}
	if err := (Pipeline[state]{Name: "outer", Steps: steps}).Run(t.Context(), st); !errors.Is(err, errBoom) {
		t.Fatalf("Run = %v", err)
	}
	if want := []string{"begin a", "end a false", "begin b", "end b true"}; !slices.Equal(*w, want) {
		t.Errorf("watch = %q, want %q", *w, want)
	}
}
