package step

import (
	"testing"

	"github.com/emaiax/bay/internal/bay"
)

// The summary of a hook step names each item once, under the event or the mode it runs on, in the order they run.
func TestHookSummary(t *testing.T) {
	found := []hook{
		{id: "idp", key: "dock"},
		{id: "db_data", key: "fresh"},
		{id: "db", key: "fresh"},
		{id: "db", key: "fresh"},
	}
	want := "dock: " + bay.Name("idp") + "; fresh: " + bay.Name("db_data") + ", " + bay.Name("db")
	if got := hookSummary(found); got != want {
		t.Errorf("got %q, want %q", bay.Plain(got), bay.Plain(want))
	}
}
