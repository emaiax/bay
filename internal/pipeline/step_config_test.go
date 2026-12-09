package pipeline

import (
	"context"
	"errors"
	"slices"
	"testing"
)

var errNo = errors.New("nothing removed")

// record is a StepConfig that records what ran in the state: ask, act or plan
func record(title string, question string) StepConfig[state] {
	return StepConfig[state]{
		Label: title,
		Ask: func(_ context.Context, workflowState *state) (Question, error) {
			workflowState.Calls = append(workflowState.Calls, "ask "+title)
			return Question{Text: question, No: errNo}, nil
		},
		Run: func(_ context.Context, workflowState *state) error {
			workflowState.Calls = append(workflowState.Calls, "act "+title)
			return nil
		},
		Plan: func(_ context.Context, workflowState *state) error {
			workflowState.Calls = append(workflowState.Calls, "plan "+title)
			return nil
		},
	}
}

func TestStepConfig(t *testing.T) {
	yes := func(string) (bool, error) { return true, nil }
	refuse := func(string) (bool, error) { return false, nil }
	read := StepConfig[state]{Label: "read", ReadOnly: true,
		Run: func(_ context.Context, workflowState *state) error {
			workflowState.Calls = append(workflowState.Calls, "act read")
			return nil
		}}
	cases := []struct {
		name    string
		dryRun  bool
		confirm func(string) (bool, error)
		steps   []Step[state]
		calls   []string
		done    []string
		err     string
	}{
		{"asks, then acts on yes, and counts the step", false, yes, []Step[state]{record("a", "go on?")},
			[]string{"ask a", "act a"}, []string{"a"}, ""},
		{"stops with the error of the question on no", false, refuse, []Step[state]{record("a", "go on?"), record("b", "")},
			[]string{"ask a"}, nil, "nothing removed"},
		{"names what changed before a no", false, refuse, []Step[state]{change("c", nil), record("a", "go on?")},
			[]string{"run c", "ask a"}, []string{"c"}, "nothing removed\nDone: c"},
		{"takes no for an answer with no Confirm", false, nil, []Step[state]{record("a", "go on?")},
			[]string{"ask a"}, nil, "nothing removed"},
		{"acts without asking when the question is empty", false, nil, []Step[state]{record("a", "")},
			[]string{"ask a", "act a"}, []string{"a"}, ""},
		{"plans and never asks under --dry-run", true, yes, []Step[state]{record("a", "go on?")},
			[]string{"plan a"}, nil, ""},
		{"acts a read-only Def under --dry-run and never counts it", true, nil, []Step[state]{read},
			[]string{"act read"}, nil, ""},
		{"refuses a StepConfig with no Plan under --dry-run", true, nil, []Step[state]{StepConfig[state]{Label: "x"}}, nil, nil,
			"x defines no Plan"},
		{"refuses a read-only StepConfig with a Plan outside --dry-run too", false, nil,
			[]Step[state]{StepConfig[state]{Label: "x", ReadOnly: true, Plan: read.Run}}, nil, nil,
			"x is both read-only and planned"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			workflowState := &state{Shared: Shared{DryRun: test.dryRun, Confirm: test.confirm}}
			err := WorkflowConfig[state]{Name: "dock reset", Steps: test.steps}.Run(t.Context(), workflowState)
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

// A step that returns ErrUnchanged succeeds, and the next error does not list it in Done:
func TestUnchanged(t *testing.T) {
	idle := StepConfig[state]{Label: "cargo start services", Plan: func(context.Context, *state) error { return nil },
		Run: func(context.Context, *state) error { return ErrUnchanged }}
	steps := []Step[state]{change("a", nil), idle, change("b", errBoom)}
	err := (WorkflowConfig[state]{Name: "x", Steps: steps}).Run(t.Context(), &state{})
	if err == nil || err.Error() != "boom\nsecond line\nDone: a" {
		t.Errorf("err %v, want boom with Done: a", err)
	}
}

// A StepConfig that only asks acts on nothing, so Done: does not list it
func TestStepConfigThatOnlyAsks(t *testing.T) {
	ask := StepConfig[state]{Label: "confirm", Plan: func(context.Context, *state) error { return nil },
		Ask: func(context.Context, *state) (Question, error) { return Question{Text: "go on?"}, nil }}
	workflowState := &state{Shared: Shared{Confirm: func(string) (bool, error) { return true, nil }}}
	if err := (WorkflowConfig[state]{Name: "x", Steps: []Step[state]{ask}}).Run(t.Context(), workflowState); err != nil || workflowState.Done != nil {
		t.Errorf("err %v done %v", err, workflowState.Done)
	}
}

// A read-only step with nothing to do succeeds under --dry-run too
func TestUnchangedUnderDryRun(t *testing.T) {
	idle := StepConfig[state]{Label: "cargo check", ReadOnly: true, Run: func(context.Context, *state) error { return ErrUnchanged }}
	if err := (WorkflowConfig[state]{Name: "x", Steps: []Step[state]{idle}}).Run(t.Context(), &state{Shared: Shared{DryRun: true}}); err != nil {
		t.Errorf("err %v, want nil", err)
	}
}
