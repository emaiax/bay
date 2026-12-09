package pipeline

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// StepConfig is a step as a value: its label, the question it asks, what it does and what it would do under --dry-run.
// A step with options is a function that returns its StepConfig
type StepConfig[T any] struct {
	// Label names the step in the log, Done: and the trace: "cargo confirm drop"
	Label string
	// ReadOnly says the step changes nothing, so --dry-run runs Run. A StepConfig that is not read-only needs Plan
	ReadOnly bool
	// Ask runs before Run, never under --dry-run, and may store in the state what it found for Run
	Ask func(ctx context.Context, state *T) (Question, error)
	// Run does the step. A StepConfig that only asks leaves it nil
	Run func(ctx context.Context, state *T) error
	// Plan says what Run would do and changes nothing
	Plan func(ctx context.Context, state *T) error
	// Runs are the workflows Run runs inside the step, as bay prune runs bay undock for each candidate. The runner never
	// reads it: the tests of workflow do, to check every label and the map of docs/pipelines.html
	Runs []Step[T]
}

// Question is what a step asks before it acts. An empty Text asks nothing
type Question struct {
	Text string
	// No is the error of the step when the answer is no
	No error
}

// ErrUnchanged is what a step returns when it had nothing to do, as a start with no service stopped. The step
// succeeds, and Done: does not list it
var ErrUnchanged = errors.New("unchanged")

// errBoth marks a step that is both read-only and planned, which fails on every run, not only under --dry-run
var errBoth = errors.New("both read-only and planned")

// Check fails when the StepConfig cannot run under --dry-run: read-only with a Plan, or neither read-only nor with one
func (config StepConfig[T]) Check() error {
	switch {
	case config.ReadOnly && config.Plan != nil:
		return fmt.Errorf("%s is %w", config.Label, errBoth)
	case !config.ReadOnly && config.Plan == nil:
		return errors.New(config.Label + " defines no Plan")
	}

	return nil
}

// Mutating says whether the step changes something, so that Done: lists it once it ran
func (config StepConfig[T]) Mutating() bool {
	return !config.ReadOnly && config.Run != nil && config.Plan != nil
}

func (config StepConfig[T]) label() string { return config.Label }

// run runs the step inside a pipeline: Plan under --dry-run, or Run when read-only; otherwise Ask, then Run
func (config StepConfig[T]) run(ctx context.Context, shared *Shared, state *T) (err error) {
	// A step that runs workflows inside gets its label back once they end
	outer := shared.Label
	shared.Label = config.Label
	defer func() { shared.Label = outer }()

	if shared.Watch != nil {
		shared.Watch.Begin(config.Label)
		started := time.Now()
		defer func() { shared.Watch.End(config.Label, time.Since(started), err) }()
	}

	return traced(shared, "action "+config.Label, func() error {
		check := config.Check()
		if check != nil && (shared.DryRun || errors.Is(check, errBoth)) {
			return check
		}

		if shared.DryRun {
			plan := config.Plan
			if config.ReadOnly {
				plan = config.act
			}
			if err := plan(ctx, state); !errors.Is(err, ErrUnchanged) {
				return err
			}
			return nil
		}

		// A no, or a question that fails, names what changed before it too
		err := config.ask(ctx, shared, state)
		if err == nil {
			err = config.act(ctx, state)
		}
		if errors.Is(err, ErrUnchanged) {
			return nil
		}

		if err != nil {
			if len(shared.Done) > 0 {
				return fmt.Errorf("%w\nDone: %s", err, strings.Join(shared.Done, ", "))
			}
			return err
		}

		if config.Mutating() {
			shared.Done = append(shared.Done, config.Label)
		}

		return nil
	})
}

// act runs Run, when the StepConfig has one
func (config StepConfig[T]) act(ctx context.Context, state *T) error {
	if config.Run == nil {
		return nil
	}

	return config.Run(ctx, state)
}

// ask asks the question of the StepConfig through Confirm, which answers no when it is nil
func (config StepConfig[T]) ask(ctx context.Context, shared *Shared, state *T) error {
	if config.Ask == nil {
		return nil
	}

	question, err := config.Ask(ctx, state)
	if err != nil || question.Text == "" {
		return err
	}

	yes := false
	if shared.Confirm != nil {
		if yes, err = shared.Confirm(question.Text); err != nil {
			return err
		}
	}

	if yes {
		return nil
	}

	if question.No != nil {
		return question.No
	}

	return errors.New(config.Label + ": the answer was no")
}
