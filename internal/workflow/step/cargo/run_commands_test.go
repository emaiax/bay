package cargo

import (
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/workflow/run"
)

// The summary of a hook step names each item once, under the event or the mode it runs on, in the order they run.
func TestHookSummary(t *testing.T) {
	found := []bay.NamedHook{
		{ID: "idp", On: "dock"},
		{ID: "db_data", On: "fresh"},
		{ID: "db", On: "fresh"},
		{ID: "db", On: "fresh"},
	}
	want := "dock: " + run.Name("idp") + "; fresh: " + run.Name("db_data") + ", " + run.Name("db")
	if got := hookSummary(found); got != want {
		t.Errorf("got %q, want %q", run.Plain(got), run.Plain(want))
	}
}
