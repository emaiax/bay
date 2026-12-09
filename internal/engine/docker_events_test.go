package engine

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// Each line of docker events is one event, read as it comes, with the name of a volume from its ID. since and until
// go to docker as they are.
func TestEvents(t *testing.T) {
	fakeDocker(t, `[ "$*" = "events --format {{json .}} --filter type=container --filter type=volume --filter type=network --since 10m --until 0s" ] || { echo "$*" >&2; exit 1; }
echo '{"Type":"volume","Action":"destroy","Actor":{"ID":"orbit_terra_data","Attributes":{"driver":"local"}},"timeNano":1795567712945915508}'
echo '{"Type":"container","Action":"die","Actor":{"ID":"41a4","Attributes":{"name":"orbit-sol-1","exitCode":"1","com.docker.compose.project":"orbit"}},"timeNano":1795567713000000000}'
`)
	var got []Event
	err := NewDocker(nil, t.TempDir()).Events(t.Context(), "10m", "0s", func(event Event) error { got = append(got, event); return nil })
	if err != nil {
		t.Fatal(err)
	}
	want := []Event{
		{Time: time.Unix(0, 1795567712945915508), Type: "volume", Action: "destroy", Name: "orbit_terra_data",
			Attributes: map[string]string{"driver": "local"}},
		{Time: time.Unix(0, 1795567713000000000), Type: "container", Action: "die", Name: "orbit-sol-1",
			Attributes: map[string]string{"name": "orbit-sol-1", "exitCode": "1", "com.docker.compose.project": "orbit"}},
	}
	if len(got) != len(want) {
		t.Fatalf("events = %+v", got)
	}
	for i := range want {
		event, wanted := got[i], want[i]
		if !event.Time.Equal(wanted.Time) || event.Type != wanted.Type || event.Action != wanted.Action || event.Name != wanted.Name ||
			len(event.Attributes) != len(wanted.Attributes) || event.Attributes["exitCode"] != wanted.Attributes["exitCode"] {
			t.Errorf("event %d = %+v, want %+v", i, event, wanted)
		}
	}
}

// A docker that fails gives its stderr; a cancelled context, the end of the stream that Ctrl-C asks for.
func TestEventsFailAndCancel(t *testing.T) {
	fakeDocker(t, "echo 'bad flag' >&2\nexit 1\n")
	err := NewDocker(nil, t.TempDir()).Events(t.Context(), "", "", func(Event) error { return nil })
	if err == nil || err.Error() != "docker events: bad flag" {
		t.Errorf("err = %v", err)
	}
	fakeDocker(t, "echo '{\"Type\":\"network\",\"Action\":\"create\",\"Actor\":{\"ID\":\"1e\",\"Attributes\":{\"name\":\"p_bay\"}}}'\nexec sleep 30\n")
	ctx, cancel := context.WithCancel(t.Context())
	var names []string
	err = NewDocker(nil, t.TempDir()).Events(ctx, "", "", func(event Event) error {
		names = append(names, event.Name)
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || !slices.Equal(names, []string{"p_bay"}) {
		t.Errorf("err = %v, names = %v", err, names)
	}
}

// A line longer than any buffer is read whole, and an fn that fails stops the stream with its error, as a closed
// stdout must for a docker events with no --until.
func TestEventsLongLineAndFailedFn(t *testing.T) {
	fakeDocker(t, `printf '{"Type":"container","Action":"start","Actor":{"ID":"1","Attributes":{"name":"a","x":"%s"}}}\n' "$(head -c 2000000 /dev/zero | tr '\\0' x)"
echo '{"Type":"container","Action":"die","Actor":{"ID":"2","Attributes":{"name":"b"}}}'
exec sleep 30
`)
	closed := errors.New("write: broken pipe")
	var names []string
	err := NewDocker(nil, t.TempDir()).Events(t.Context(), "", "", func(event Event) error {
		names = append(names, event.Name)
		if event.Name == "b" {
			return closed
		}
		return nil
	})
	if !errors.Is(err, closed) || !slices.Equal(names, []string{"a", "b"}) {
		t.Errorf("err = %v, names = %v", err, names)
	}
}
