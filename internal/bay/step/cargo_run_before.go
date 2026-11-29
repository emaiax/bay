package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
)

// CargoRunBefore runs the before commands of each cargo for dock, then for its mode. It runs once the worktree exists
// and before bay brings any cargo, so a failure stops bay dock before it touches main.
type CargoRunBefore struct{}

func (CargoRunBefore) Label() string { return "cargo run before" }

func (s CargoRunBefore) Run(ctx context.Context, st *bay.State) error {
	return runHooks(ctx, st, s, false, "dock", false)
}

func (s CargoRunBefore) DryRun(_ context.Context, st *bay.State) error {
	return planHooks(st, s, false, "dock")
}
