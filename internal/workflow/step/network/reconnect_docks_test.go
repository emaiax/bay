package network

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/steptest"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/enginetest"
)

// Ctrl-C during the reconnect stops the step with the error of the context, which exits 130
func TestReconnectDocksStopsOnCtrlC(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("git", "-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "init", "-q", "-b", "main")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	repo, err := bay.FindRepo(t.Context(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	hangar := &bay.Hangar{Repo: repo, Config: config.Config{Project: "shop"}, Engine: &enginetest.Fake{}}
	state := &run.State{Hangar: hangar, Console: &steptest.Lines{}, Cargo: bay.Cargo{Hangar: hangar,
		Dock: bay.Dock{Branch: "feat/x", Slot: 1, Path: t.TempDir()}}}
	cancel()
	if err := ReconnectDocks.Run(ctx, state); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}
