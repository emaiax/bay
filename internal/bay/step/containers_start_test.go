package step

import (
	"testing"
	"time"

	"github.com/emaiax/bay/internal/engine"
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
