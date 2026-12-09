package dock

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/steptest"

	"github.com/emaiax/bay/internal/bay"
)

// failing is a workflow that fails on the branches in fail
func failing(fail ...string) run.Workflow {
	return run.Workflow{Name: "failing", Steps: []run.Step{run.WorkflowStep{
		Label:    "failing",
		ReadOnly: true,
		Run: func(_ context.Context, state *run.State) error {
			if slices.Contains(fail, state.Cargo.Dock.Branch) {
				return errors.New("boom")
			}
			return nil
		},
	}}}
}

func TestRemovePrunableReportsAFailureAndGoesOn(t *testing.T) {
	tests := []struct {
		name, fail string
		want       steptest.Lines
		failed     int
	}{
		{name: "none fails", want: nil, failed: 0},
		{name: "the first fails", fail: "feat/a", want: steptest.Lines{"error: feat/a: boom"}, failed: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			log := &steptest.Lines{}
			state := run.NewState(&bay.Hangar{}, log)
			state.Prune.Yes = true
			state.Prune.Candidates = []bay.Dock{{Branch: "feat/a", Path: "/a"}, {Branch: "feat/b", Path: "/b"}}
			removeStep := RemovePrunable(failing(test.fail))
			if err := removeStep.Run(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(*log, test.want) || len(state.Prune.Failed) != test.failed {
				t.Errorf("log %q, failed %d, want %q and %d", *log, len(state.Prune.Failed), test.want, test.failed)
			}
		})
	}
}
