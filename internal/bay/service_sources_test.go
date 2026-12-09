package bay

import "testing"

// Started records a service of main by its name, and one of a dock as branch:service, so the two never meet
func TestServiceSourceStarted(t *testing.T) {
	cases := []struct {
		name   string
		source ServiceSource
		want   string
	}{
		{"main", ServiceSource{Name: "main", Main: true}, "db"},
		{"a dock", ServiceSource{Name: "feat/api"}, "feat/api:db"},
		{"a dock on a branch named main", ServiceSource{Name: "main"}, "main:db"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := test.source.Started("db"); got != test.want {
				t.Errorf("Started = %q, want %q", got, test.want)
			}
		})
	}
}
