// Package pipeline runs the steps of a command in order over one typed state: --dry-run, the Done: list of what
// changed before a failure, and the debug trace. It knows no rule of bay.
package pipeline

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// Step is one step over the state T of a command.
type Step[T any] interface {
	Label() string
	Run(ctx context.Context, state *T) error
}

// Mutating is a step with a side effect: DryRun prints what Run would do and changes nothing.
type Mutating[T any] interface {
	Step[T]
	DryRun(ctx context.Context, state *T) error
}

// ReadOnly marks a step with no side effect, so --dry-run runs its Run. Embed it; never to skip writing DryRun.
type ReadOnly struct{}

func (ReadOnly) readOnly() {}

type readOnly interface{ readOnly() }

// Shared is what every state carries for the pipeline. Embed it in the state of a command, so nested pipelines share
// one Done list.
type Shared struct {
	DryRun bool
	// Done holds the label of each mutating step that finished, in order.
	Done []string
	// Debug logs one line at debug, or is nil.
	Debug func(line string)
	// Watch hears each action begin and end, or is nil.
	Watch Watcher
}

// Watcher hears each action of a pipeline begin and end, with its time and its error, so a log can tell the steps
// apart and time them.
type Watcher interface {
	Begin(label string)
	End(label string, took time.Duration, err error)
}

func (s *Shared) shared() *Shared { return s }

type carrier interface{ shared() *Shared }

// Pipeline runs its steps in order and stops at the first error. It is itself a step, so a workflow runs another one
// with the same state.
type Pipeline[T any] struct {
	// Name is the name of the workflow in the trace: "bays dock" gives "workflow bays dock".
	Name  string
	Steps []Step[T]
	// Around, when set, runs the steps through run and may change the error they return, as the cleanup hint of bay
	// dock does.
	Around func(ctx context.Context, state *T, run func() error) error
}

// Label is the name of the pipeline.
func (p Pipeline[T]) Label() string { return p.Name }

// Run runs the steps over state. *T must embed Shared.
func (p Pipeline[T]) Run(ctx context.Context, state *T) error {
	sh := sharedOf(state)
	return traced(sh, "workflow "+p.Name, func() error {
		run := func() error {
			for _, step := range p.Steps {
				if err := runStep(ctx, sh, state, step); err != nil {
					return err
				}
			}
			return nil
		}
		if p.Around != nil {
			return p.Around(ctx, state, run)
		}
		return run()
	})
}

func sharedOf(state any) *Shared {
	c, ok := state.(carrier)
	if !ok {
		panic(fmt.Sprintf("pipeline: %T does not embed pipeline.Shared", state))
	}
	return c.shared()
}

// nested is a step that runs other steps and traces itself, as Pipeline does.
type nested interface{ nestedPipeline() }

func (Pipeline[T]) nestedPipeline() {}

func runStep[T any](ctx context.Context, sh *Shared, state *T, step Step[T]) (err error) {
	if _, ok := step.(nested); ok {
		return step.Run(ctx, state)
	}
	mutating, isMutating := step.(Mutating[T])
	_, isReadOnly := step.(readOnly)
	if sh.Watch != nil {
		sh.Watch.Begin(step.Label())
		started := time.Now()
		defer func() { sh.Watch.End(step.Label(), time.Since(started), err) }()
	}
	return traced(sh, "action "+step.Label(), func() error {
		if isMutating && isReadOnly {
			return fmt.Errorf("%s is both read-only and mutating", typeName(step))
		}
		if sh.DryRun {
			switch {
			case isMutating:
				return mutating.DryRun(ctx, state)
			case isReadOnly:
				return step.Run(ctx, state)
			}
			return fmt.Errorf("%s defines no DryRun", typeName(step))
		}
		if err := step.Run(ctx, state); err != nil {
			if len(sh.Done) > 0 {
				return fmt.Errorf("%w\nDone: %s", err, strings.Join(sh.Done, ", "))
			}
			return err
		}
		if isMutating {
			sh.Done = append(sh.Done, step.Label())
		}
		return nil
	})
}

func typeName(v any) string { return reflect.TypeOf(v).String() }

// traced logs at debug when name starts, ends with its time, or fails with the first line of its error.
func traced(sh *Shared, name string, run func() error) error {
	debug := func(line string) {
		if sh.Debug != nil {
			sh.Debug(line)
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

// Label is the label of a step type in Done: and the trace: the name split at each capital and lowercased, "worktree
// create" for WorktreeCreate.
func Label(typeName string) string {
	var b strings.Builder
	for i, r := range typeName {
		if i > 0 && r >= 'A' && r <= 'Z' {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}
