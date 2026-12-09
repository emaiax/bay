package workflow

import (
	"errors"
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
)

// A shared container of main that Compose recreates comes back on the networks of main only, so bay start of main puts
// it back on the network of each dock that shares it. Under --dry-run nothing starts, so nothing is connected.
func TestDockStartOfMainReconnectsTheDocks(t *testing.T) {
	for _, dryRun := range []bool{false, true} {
		state, fake, lines := shop(t)
		if err := DockCreate.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		fake.Connected = nil
		main, err := state.Hangar.Repo.MainDock(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		start := &run.State{Hangar: state.Hangar, Console: state.Console, Cargo: state.Hangar.Load(main)}
		start.DryRun = dryRun
		fake.Calls, lines.lines = nil, nil
		if err := DockStart.Run(t.Context(), start); err != nil {
			t.Fatal(err)
		}
		connect := slices.Contains(fake.Calls, "Connect shop-feat-x_bay shop-db-1 db")
		reconnected := lines.has("[network reconnect docks] dock shop-feat-x_bay to main")
		if connect == dryRun || reconnected == dryRun {
			t.Errorf("dry run %v: calls = %v\nlog = %v", dryRun, fake.Calls, lines.lines)
		}
	}
}

// The stack is up once Compose returns, so a dock bay cannot reconnect warns and bay start of main still succeeds.
func TestDockStartOfMainWarnsWhenADockCannotBeReconnected(t *testing.T) {
	state, fake, lines := shop(t)
	if err := DockCreate.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	main, err := state.Hangar.Repo.MainDock(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	fake.Fail = map[string]error{"RunningServices": errors.New("daemon hiccup")}
	start := &run.State{Hangar: state.Hangar, Console: state.Console, Cargo: state.Hangar.Load(main)}
	if err := DockStart.Run(t.Context(), start); err != nil {
		t.Fatalf("err = %v", err)
	}
	if !lines.has("warn: cannot reconnect the shared services of feat/x: daemon hiccup") {
		t.Errorf("log = %v", lines.lines)
	}
}
