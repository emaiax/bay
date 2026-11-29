package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
)

// CargoRunBeforeUndock runs the before.undock commands of each cargo before the containers go, so a failure stops bay
// undock before it removes anything. With --force a failure is a warning.
type CargoRunBeforeUndock struct{}

func (CargoRunBeforeUndock) Label() string { return "cargo run before undock" }

func (s CargoRunBeforeUndock) Run(ctx context.Context, st *bay.State) error {
	return runHooks(ctx, st, s, false, "undock", st.Force)
}

func (s CargoRunBeforeUndock) DryRun(_ context.Context, st *bay.State) error {
	return planHooks(st, s, false, "undock")
}

// CargoRunAfterUndock runs the after.undock commands of each cargo once the project is gone and before the worktree
// is. A failure is a warning: the stack is gone, and a retry would run before.undock on nothing.
type CargoRunAfterUndock struct{}

func (CargoRunAfterUndock) Label() string { return "cargo run after undock" }

func (s CargoRunAfterUndock) Run(ctx context.Context, st *bay.State) error {
	return runHooks(ctx, st, s, true, "undock", true)
}

func (s CargoRunAfterUndock) DryRun(_ context.Context, st *bay.State) error {
	return planHooks(st, s, true, "undock")
}
