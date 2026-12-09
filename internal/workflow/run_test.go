package workflow

import (
	"slices"
	"testing"
)

// The up of a worktree runs without the names its .env sets, so the .env that bay wrote wins over the shell of main.
func TestDockRunUpLeavesTheDotenvToCompose(t *testing.T) {
	state, fake, _ := shop(t)
	if err := DockRun.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	got := fake.Unset["shop-feat-x"]
	for _, name := range []string{"WEB", "API", "COMPOSE_PROJECT_NAME", "BAY_HOST"} {
		if !slices.Contains(got, name) {
			t.Errorf("unset = %q, want %s in it", got, name)
		}
	}
}
