package workflow

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/emaiax/bay/internal/workflow/step/container"
)

// Stop and remove print their line once Compose ends, with the count of containers: the log fills the bare line it
// printed for Compose to go under.
func TestContainersSayTheirResultAfterCompose(t *testing.T) {
	cases := []struct {
		label, call string
		run         func(*run.State) error
	}{
		{"container stop", "ComposeStop", func(state *run.State) error { return runStep(t.Context(), container.Stop, state) }},
		{"container remove", "ComposeDown", func(state *run.State) error { return DockRemove.Run(t.Context(), state) }},
	}
	for _, test := range cases {
		t.Run(test.label, func(t *testing.T) {
			state, fake, lines := built(t)
			lines.calls, lines.at = &fake.Calls, map[string]int{}
			if err := test.run(state); err != nil {
				t.Fatal(err)
			}
			position, ok := lines.at[test.label]
			composeAt := slices.IndexFunc(fake.Calls, func(call string) bool { return strings.HasPrefix(call, test.call+" ") })
			if !ok || composeAt < 0 || position <= composeAt {
				t.Errorf("first line after %d calls, %s is call %d: %v", position, test.call, composeAt, fake.Calls)
			}
			if want := "[" + test.label + "] 1 container of shop-feat-x"; !lines.has(want) {
				t.Errorf("log lacks %q:\n%s", want, strings.Join(lines.lines, "\n"))
			}
		})
	}
	// A docker that cannot count still stops and removes: the line names the project alone.
	for _, test := range cases {
		t.Run(test.label+" without a count", func(t *testing.T) {
			state, fake, lines := built(t)
			fake.Fail = map[string]error{"ContainerCount": errors.New("no such object")}
			if err := test.run(state); err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(fake.Calls, func(call string) bool { return strings.HasPrefix(call, test.call+" ") }) {
				t.Errorf("no %s: %v", test.call, fake.Calls)
			}
			if want := "[" + test.label + "] shop-feat-x"; !lines.has(want) {
				t.Errorf("log lacks %q:\n%s", want, strings.Join(lines.lines, "\n"))
			}
		})
	}
}
