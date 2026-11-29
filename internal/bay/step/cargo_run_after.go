package step

import (
	"context"

	"github.com/emaiax/bay/internal/bay"
)

// CargoRunAfter runs the after commands of each cargo for its mode, then for dock. It runs last, so a migration finds
// the copied volume and the network.
type CargoRunAfter struct{}

func (CargoRunAfter) Label() string { return "cargo run after" }

func (s CargoRunAfter) Run(ctx context.Context, st *bay.State) error {
	return runHooks(ctx, st, s, true, "dock", false)
}

func (s CargoRunAfter) DryRun(_ context.Context, st *bay.State) error {
	return planHooks(st, s, true, "dock")
}
