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

// change is a mutating step that records Run or Plan, and fails Run with fail
func change(label string, fail error) StepConfig[state] {
	return StepConfig[state]{
		Label: label,
		Run: func(_ context.Context, workflowState *state) error {
			workflowState.Calls = append(workflowState.Calls, "run "+label)
			return fail
		},
		Plan: func(_ context.Context, workflowState *state) error {
			workflowState.Calls = append(workflowState.Calls, "plan "+label)
			return nil
		},
	}
}

// check is a read-only step that records Run
func check(label string) StepConfig[state] {
	return StepConfig[state]{Label: label, ReadOnly: true,
		Run: func(_ context.Context, workflowState *state) error {
			workflowState.Calls = append(workflowState.Calls, "check "+label)
			return nil
		}}
}

// forgot is a step that changes something and declares neither kind
var forgot = StepConfig[state]{Label: "forgot", Run: func(context.Context, *state) error { return nil }}

var both = StepConfig[state]{Label: "both", ReadOnly: true,
	Run:  func(context.Context, *state) error { return nil },
	Plan: func(context.Context, *state) error { return nil }}

var errBoom = errors.New("boom\nsecond line")

func TestWorkflowConfig(t *testing.T) {
	inner := WorkflowConfig[state]{Name: "cargo copy", Steps: []Step[state]{change("cargo copy volumes", nil)}}
	cases := []struct {
		name   string
		dryRun bool
		steps  []Step[state]
		calls  []string
		done   []string
		err    string
	}{
		{"runs every step in order", false, []Step[state]{check("a"), change("b", nil), inner},
			[]string{"check a", "run b", "run cargo copy volumes"}, []string{"b", "cargo copy volumes"}, ""},
		{"runs Plan of a mutating step and Run of a read-only one under --dry-run", true,
			[]Step[state]{check("a"), change("b", nil), inner}, []string{"check a", "plan b", "plan cargo copy volumes"}, nil, ""},
		{"stops at the first error and names what changed", false,
			[]Step[state]{change("a", nil), check("b"), inner, change("c", errBoom), change("d", nil)},
			[]string{"run a", "check b", "run cargo copy volumes", "run c"}, []string{"a", "cargo copy volumes"},
			"boom\nsecond line\nDone: a, cargo copy volumes"},
		{"adds no Done line when nothing changed", false, []Step[state]{change("a", errBoom)},
			[]string{"run a"}, nil, "boom\nsecond line"},
		{"refuses a step with no Plan under --dry-run", true, []Step[state]{forgot}, nil, nil,
			"forgot defines no Plan"},
		{"refuses a step that is both kinds under --dry-run", true, []Step[state]{both}, nil, nil,
			"both is both read-only and planned"},
		{"runs a step with no Plan outside --dry-run, but never counts it", false, []Step[state]{forgot}, nil, nil, ""},
		{"refuses a step that is both kinds outside --dry-run too", false, []Step[state]{both}, nil, nil,
			"both is both read-only and planned"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			workflowState := &state{DryRun: test.dryRun}
			err := WorkflowConfig[state]{Name: "dock create", Steps: test.steps}.Run(t.Context(), workflowState)
			got := ""
			if err != nil {
				got = err.Error()
			}
			if got != test.err || !slices.Equal(workflowState.Calls, test.calls) || !slices.Equal(workflowState.Done, test.done) {
				t.Errorf("err %q calls %v done %v\nwant %q calls %v done %v", got, workflowState.Calls, workflowState.Done, test.err, test.calls, test.done)
			}
		})
	}
}

func TestWorkflowConfigKeepsTheErrorType(t *testing.T) {
	workflowState := &state{}
	err := WorkflowConfig[state]{Name: "x", Steps: []Step[state]{change("a", nil), change("b", errBoom)}}.Run(t.Context(), workflowState)
	if !errors.Is(err, errBoom) {
		t.Errorf("errors.Is(%v, errBoom) = false", err)
	}
}

func TestWorkflowConfigTraces(t *testing.T) {
	var lines []string
	workflowState := &state{Debug: func(line string) { lines = append(lines, line) }}
	steps := []Step[state]{check("worktree find target"), WorkflowConfig[state]{Name: "cargo copy",
		Steps: []Step[state]{change("worktree create", errBoom)}}}
	if err := (WorkflowConfig[state]{Name: "dock create", Steps: steps}).Run(t.Context(), workflowState); !errors.Is(err, errBoom) {
		t.Fatalf("Run = %v, want errBoom", err)
	}
	pattern := regexp.MustCompile(`\(\d+ms\)`)
	for i := range lines {
		lines[i] = pattern.ReplaceAllString(lines[i], "(Nms)")
	}
	want := []string{
		"start workflow dock create",
		"start action worktree find target", "end action worktree find target (Nms)",
		"start workflow cargo copy",
		"start action worktree create", "fail action worktree create: boom",
		"fail workflow cargo copy: boom",
		"fail workflow dock create: boom",
	}
	if !slices.Equal(lines, want) {
		t.Errorf("trace\n%s\nwant\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

func TestWorkflowConfigAround(t *testing.T) {
	workflowState := &state{}
	hint := func(_ context.Context, _ *state, run func() error) error {
		if err := run(); err != nil {
			return errors.Join(err, errors.New("hint"))
		}
		return nil
	}
	err := WorkflowConfig[state]{Name: "x", Steps: []Step[state]{change("a", errBoom)}, Around: hint}.Run(t.Context(), workflowState)
	if err == nil || !strings.HasSuffix(err.Error(), "\nhint") || !errors.Is(err, errBoom) {
		t.Errorf("Around error = %v", err)
	}
}

type watch []string

func (watched *watch) Begin(label string) { *watched = append(*watched, "begin "+label) }
func (watched *watch) End(label string, _ time.Duration, err error) {
	*watched = append(*watched, fmt.Sprintf("end %s %t", label, err != nil))
}

func TestWorkflowConfigWatch(t *testing.T) {
	watched := &watch{}
	workflowState := &state{Watch: watched}
	steps := []Step[state]{check("a"), WorkflowConfig[state]{Name: "inner",
		Steps: []Step[state]{change("b", errBoom)}}}
	if err := (WorkflowConfig[state]{Name: "outer", Steps: steps}).Run(t.Context(), workflowState); !errors.Is(err, errBoom) {
		t.Fatalf("Run = %v", err)
	}
	if want := []string{"begin a", "end a false", "begin b", "end b true"}; !slices.Equal(*watched, want) {
		t.Errorf("watch = %q, want %q", *watched, want)
	}
}
