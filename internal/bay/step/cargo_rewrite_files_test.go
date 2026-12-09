package step

import (
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/bay"
)

// Each file says what it got: the bay block only, or with the ports it moved and the vars it set, then each swap on a
// line under the file. One port counts once, whatever host it showed with.
func TestRewrittenSaysWhatAFileGot(t *testing.T) {
	cases := []struct {
		name  string
		swaps []string
		vars  int
		want  []string
	}{
		{"block only", nil, 0, []string{"api/.env: bay block only"}},
		{"vars only", nil, 2, []string{"api/.env: bay block, " + bay.Count("2") + " vars set"}},
		{"one port, two hosts", []string{"localhost:8080 -> localhost:20993", "127.0.0.1:8080 -> 127.0.0.1:20993"}, 1,
			[]string{"api/.env: bay block, " + bay.Count("1") + " port moved, " + bay.Count("1") + " var set",
				"  localhost:8080 -> localhost:20993", "  127.0.0.1:8080 -> 127.0.0.1:20993"}},
		{"ports", []string{"localhost:8080 -> x.orbit.localhost:20993", "localhost:3000 -> localhost:15913 ×5"}, 0,
			[]string{"api/.env: bay block, " + bay.Count("2") + " ports moved", "  localhost:8080 -> x.orbit.localhost:20993",
				"  localhost:3000 -> localhost:15913 ×5"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := rewritten("api/.env", tc.swaps, tc.vars); !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
