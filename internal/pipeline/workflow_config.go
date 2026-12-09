package pipeline

import "context"

// WorkflowConfig is a workflow as a value: it runs its steps in order and stops at the first error. It is itself a
// step, so a workflow runs another one with the same state.
type WorkflowConfig[T any] struct {
	// Name is the name of the workflow in the trace: "dock create" gives "workflow dock create".
	Name  string
	Steps []Step[T]
	// Around, when set, runs the steps through run and may change the error they return, as the cleanup hint of bay
	// dock does.
	Around func(ctx context.Context, state *T, run func() error) error
}

func (workflow WorkflowConfig[T]) label() string { return workflow.Name }

// Run runs the steps over state. *T must embed Shared.
func (workflow WorkflowConfig[T]) Run(ctx context.Context, state *T) error {
	shared := sharedOf(state)
	return traced(shared, "workflow "+workflow.Name, func() error {
		run := func() error {
			for _, step := range workflow.Steps {
				if err := step.run(ctx, shared, state); err != nil {
					return err
				}
			}
			return nil
		}
		if workflow.Around != nil {
			return workflow.Around(ctx, state, run)
		}
		return run()
	})
}

// run runs workflow inside another pipeline, with the same state
func (workflow WorkflowConfig[T]) run(ctx context.Context, _ *Shared, state *T) error {
	return workflow.Run(ctx, state)
}
