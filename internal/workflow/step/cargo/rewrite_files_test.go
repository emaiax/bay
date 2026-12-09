package cargo

import (
	"slices"
	"testing"
)

// Each file gets one line, the names in one column: the ports it moved by their ports alone when the host stays, each
// once whatever host it showed with and its times added up, then the vars it set, or the bay block only.
func TestRewrittenSaysWhatAFileGot(t *testing.T) {
	cases := []struct {
		name  string
		swaps []string
		vars  int
		want  string
	}{
		{"block only", nil, 0, "api/.env  bay block only"},
		{"one var", nil, 1, "api/.env  1 var"},
		{"one port, two hosts", []string{"localhost:8080 -> localhost:20993", "127.0.0.1:8080 -> 127.0.0.1:20993"}, 2,
			"api/.env  :8080 -> :20993 ×2, 2 vars"},
		{"a host that moves", []string{"localhost:8080 -> x.orbit.localhost:20993", "localhost:3000 -> localhost:15913 ×5"}, 0,
			"api/.env  localhost:8080 -> x.orbit.localhost:20993, :3000 -> :15913 ×5"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := rewritten([]rewrittenFile{{"api/.env", test.swaps, test.vars}})
			if !slices.Equal(got, []string{test.want}) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
	got := rewritten([]rewrittenFile{{"api/.env", []string{"localhost:8080 -> localhost:20993 ×2", "127.0.0.1:8080 -> 127.0.0.1:20993"}, 0}})
	if want := []string{"api/.env  :8080 -> :20993 ×3"}; !slices.Equal(got, want) {
		t.Errorf("times: got %q, want %q", got, want)
	}
	got = rewritten([]rewrittenFile{{"a/.env", nil, 1}, {"apps/sol/.env", nil, 2}})
	if want := []string{"a/.env         1 var", "apps/sol/.env  2 vars"}; !slices.Equal(got, want) {
		t.Errorf("columns: got %q, want %q", got, want)
	}
}
