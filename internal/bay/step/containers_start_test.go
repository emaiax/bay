package step

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/worktree"
)

func TestSummary(t *testing.T) {
	states := []engine.ContainerState{{Service: "db", State: "running"}, {Service: "sidekiq", State: "exited",
		Status: "Exited (17) 3 minutes ago"}, {Service: "web", State: "exited", Status: "Exited (137) 1 second ago", OOM: true},
		{Service: "job", State: "created"}}
	want := "1 of 4 containers up in 7m42s. Exited: sidekiq (17), web (137, out of memory)"
	if got := summary(states, 7*time.Minute+41500*time.Millisecond); got != want {
		t.Errorf("summary = %q, want %q", got, want)
	}
	if got := summary(states[:1], 400*time.Millisecond); got != "1 of 1 containers up in 0s" {
		t.Errorf("summary = %q", got)
	}
}

// lines records what a step logs, as "[label] line" or the plan line itself.
type lines []string

func (l *lines) Error(m string)                        { *l = append(*l, "error: "+m) }
func (l *lines) Warn(m string)                         { *l = append(*l, "warn: "+m) }
func (l *lines) Info(m string)                         { *l = append(*l, "info: "+m) }
func (l *lines) Debug(string)                          {}
func (l *lines) Step(label, m string)                  { *l = append(*l, "["+label+"] "+bay.Plain(m)) }
func (l *lines) List(string, string, string, []string) {}
func (l *lines) Close()                                {}
func (l *lines) Plan(plan ...string)                   { *l = append(*l, plan...) }
func (l *lines) Nest(string) (io.Writer, func())       { return nil, func() {} }

// gitRepo is an empty main checkout with no worktree, so no dock shares anything from it.
func gitRepo(t *testing.T) worktree.Repo {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "init", "-q", "-b", "main")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	repo, err := worktree.FindRepo(t.Context(), dir)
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
		{"wait", false, false, []string{"MissingNetworks shop-feat-x", "ComposeUp shop-feat-x <dir>", "ContainerStates shop-feat-x"},
			[]string{"[containers start] docker compose up -d --wait, this can take minutes", "[containers start] 1 of 1 containers up in 0s"}},
		{"no wait", true, false, []string{"MissingNetworks shop-feat-x", "ComposeUpNoWait shop-feat-x <dir>"},
			[]string{"[containers start] docker compose up -d, without --wait", "[containers start] " + noWaitSummary(0)}},
		{"wait dry run", false, true, []string{"MissingNetworks shop-feat-x"}, []string{"would run docker compose -p shop-feat-x up -d --wait"}},
		{"no wait dry run", true, true, []string{"MissingNetworks shop-feat-x"}, []string{"would run docker compose -p shop-feat-x up -d"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			repo := gitRepo(t)
			fake := &enginetest.Fake{States: map[string][]engine.ContainerState{"shop-feat-x": {{Service: "web", State: "running"}}}}
			log := &lines{}
			ws := &bay.Workspace{Repo: repo, Config: config.Config{Project: "shop"}, Engine: fake, Log: log}
			st := &bay.State{Workspace: ws, Stack: bay.Stack{Workspace: ws, Checkout: worktree.Checkout{Branch: "feat/x", Dock: 1, Path: dir}},
				NoWait: tc.noWait}
			st.DryRun = tc.dryRun
			run := ContainersStart{}.Run
			if tc.dryRun {
				run = ContainersStart{}.DryRun
			}
			if err := run(t.Context(), st); err != nil {
				t.Fatal(err)
			}
			calls := make([]string, len(fake.Calls))
			for i, c := range fake.Calls {
				calls[i] = strings.ReplaceAll(c, dir, "<dir>")
			}
			if !slices.Equal(calls, tc.calls) || !slices.Equal(*log, tc.log) {
				t.Errorf("calls = %q, want %q\nlog = %q, want %q", calls, tc.calls, *log, tc.log)
			}
		})
	}
}

// Ctrl-C after the up stops the step with the error of the context, which exits 130, instead of a summary.
func TestContainersStartNoWaitStopsOnCtrlC(t *testing.T) {
	for _, noWait := range []bool{true, false} {
		ctx, cancel := context.WithCancel(t.Context())
		fake := &enginetest.Fake{}
		ws := &bay.Workspace{Repo: gitRepo(t), Config: config.Config{Project: "shop"}, Engine: fake, Log: &lines{}}
		st := &bay.State{Workspace: ws, Stack: bay.Stack{Workspace: ws, Checkout: worktree.Checkout{Branch: "feat/x", Dock: 1,
			Path: t.TempDir()}}, NoWait: noWait}
		cancel()
		if err := (ContainersStart{}).Run(ctx, st); !errors.Is(err, context.Canceled) {
			t.Errorf("no wait %v: err = %v", noWait, err)
		}
	}
}
