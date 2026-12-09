package container

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/steptest"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/engine/enginetest"
)

func TestSummary(t *testing.T) {
	states := []engine.ContainerState{{Service: "db", State: "running"}, {Service: "sidekiq", State: "exited",
		Status: "Exited (17) 3 minutes ago"}, {Service: "web", State: "exited", Status: "Exited (137) 1 second ago", OOM: true},
		{Service: "job", State: "created"}}
	want := "1 of 4 containers up. Exited: sidekiq (17), web (137, out of memory)"
	if got := summary(states); got != want {
		t.Errorf("summary = %q, want %q", got, want)
	}
	if got := summary(states[:1]); got != "1 of 1 containers up" {
		t.Errorf("summary = %q", got)
	}
}

// gitRepo is an empty repo with main only, so no dock shares anything from it.
func gitRepo(t *testing.T) bay.Repo {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "init", "-q", "-b", "main")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	repo, err := bay.FindRepo(t.Context(), dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

// Without NoWait the step runs up -d --wait and counts the containers. With it, up -d returns once Compose started
// them, so the step says it did not wait and counts nothing.
func TestContainersStartWaitsUnlessNoWait(t *testing.T) {
	cases := []struct {
		name           string
		noWait, dryRun bool
		calls          []string
		log            []string
	}{
		{"wait", false, false, []string{"ComposeUp shop-feat-x <dir>", "ContainerStates shop-feat-x"},
			[]string{"[container start] 1 of 1 containers up"}},
		{"no wait", true, false, []string{"ComposeUpNoWait shop-feat-x <dir>"},
			[]string{"[container start] " + noWaitSummary}},
		{"wait dry run", false, true, nil, []string{"would run docker compose -p shop-feat-x up -d --wait"}},
		{"no wait dry run", true, true, nil, []string{"would run docker compose -p shop-feat-x up -d"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			repo := gitRepo(t)
			fake := &enginetest.Fake{Projects: map[string][]enginetest.Container{"shop-feat-x": {enginetest.Running("shop-feat-x-web-1", "web")}}}
			log := &steptest.Lines{}
			hangar := &bay.Hangar{Repo: repo, Config: config.Config{Project: "shop"}, Engine: fake}
			state := &run.State{Hangar: hangar, Console: log, Cargo: bay.Cargo{Hangar: hangar, Dock: bay.Dock{Branch: "feat/x", Slot: 1, Path: dir}},
				Containers: run.Containers{NoWait: test.noWait}}
			state.DryRun, state.Label = test.dryRun, Start.Label
			call := Start.Run
			if test.dryRun {
				call = Start.Plan
			}
			if err := call(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			calls := make([]string, len(fake.Calls))
			for i, call := range fake.Calls {
				calls[i] = strings.ReplaceAll(call, dir, "<dir>")
			}
			if !slices.Equal(calls, test.calls) || !slices.Equal(*log, test.log) {
				t.Errorf("calls = %q, want %q\nlog = %q, want %q", calls, test.calls, *log, test.log)
			}
		})
	}
}
