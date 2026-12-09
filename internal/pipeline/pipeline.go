// Package pipeline runs the steps of a command in order over one typed state: --dry-run, the Done: list of what
// changed before a failure, and the debug trace. It knows no rule of bay.
package pipeline

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Step is one step over the state T of a command: a StepConfig, or a WorkflowConfig that runs other steps. Its
// methods are private, so no other type can be one
type Step[T any] interface {
	label() string
	run(ctx context.Context, shared *Shared, state *T) error
}

// Shared is what every state carries for the pipeline. Embed it in the state of a command, so nested pipelines share
// one Done list.
type Shared struct {
	DryRun bool
	// Label is the label of the step that runs now, so its functions log under it without naming it
	Label string
	// Done holds the label of each mutating step that finished, in order.
	Done []string
	// Debug logs one line at debug, or is nil.
	Debug func(line string)
	// Watch hears each action begin and end, or is nil. .bay.env leaves it out, since it would write only its type
	Watch Watcher `bay:"-"`
	// Confirm answers the question of a StepConfig, or is nil, which answers no. The CLI answers yes under --yes and
	// asks on a terminal
	Confirm func(question string) (bool, error)
}

// Watcher hears each action of a pipeline begin and end, with its time and its error, so a log can tell the steps
// apart and time them.
type Watcher interface {
	Begin(label string)
	End(label string, took time.Duration, err error)
}

func (shared *Shared) shared() *Shared { return shared }

type carrier interface{ shared() *Shared }

func sharedOf(state any) *Shared {
	withShared, ok := state.(carrier)
	if !ok {
		panic(fmt.Sprintf("pipeline: %T does not embed pipeline.Shared", state))
	}
	return withShared.shared()
}

// traced logs at debug when name starts, ends with its time, or fails with the first line of its error.
func traced(shared *Shared, name string, run func() error) error {
	debug := func(line string) {
		if shared.Debug != nil {
			shared.Debug(line)
		}
	}
	debug("start " + name)
	started := time.Now()
	if err := run(); err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n")
		debug("fail " + name + ": " + strings.TrimSpace(first))
		return err
	}
	debug(fmt.Sprintf("end %s (%dms)", name, time.Since(started).Round(time.Millisecond).Milliseconds()))
	return nil
}
