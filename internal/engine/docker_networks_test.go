package engine

import (
	"context"
	"maps"
	"slices"
	"testing"
	"time"
)

// docker network inspect leaves out stopped containers, so the list comes from docker ps -a, which keeps them.
func TestNetworkContainersListsStoppedContainers(t *testing.T) {
	fakeDocker(t, `[ "$*" = "ps -a --filter network=shop-feat-x_bay --format {{.Names}}" ] || exit 9
printf 'shop-s3-1\nshop-db-1\n'`)
	got, err := NewDocker(nil, t.TempDir()).NetworkContainers(t.Context(), "shop-feat-x_bay")
	if err != nil || !slices.Equal(got, []string{"shop-db-1", "shop-s3-1"}) {
		t.Errorf("NetworkContainers = %q, %v", got, err)
	}
}

func TestMissingNetworks(t *testing.T) {
	cases := []struct {
		name   string
		script string
		want   map[string][]string
		err    bool
	}{
		{"no container", `[ "$1" = ps ] || exit 9`, nil, false},
		{"gone networks", `case "$1" in
ps) printf 'a1\nb2\n' ;;
inspect) printf '/shop-s3-1 shop_default=d1 shop-feat-old_bay=o1\n/shop-db-1 shop_default=d1 shop-feat-old_bay=o1 vpn=v1\n' ;;
network) printf 'bridge b0\nshop_default d1\n' ;;
esac`, map[string][]string{"shop-feat-old_bay": {"shop-db-1", "shop-s3-1"}, "vpn": {"shop-db-1"}}, false},
		{"made again under a new ID", `case "$1" in
ps) printf 'a1\n' ;;
inspect) printf '/shop-db-1 shop_default=d1 shop-feat-x_bay=old\n' ;;
network) printf 'shop_default d1\nshop-feat-x_bay new\n' ;;
esac`, map[string][]string{"shop-feat-x_bay": {"shop-db-1"}}, false},
		{"never started, no ID yet", `case "$1" in
ps) printf 'a1\n' ;;
inspect) printf '/shop-db-1 shop_default=\n' ;;
network) printf 'shop_default d1\n' ;;
esac`, map[string][]string{}, false},
		{"a container removed since ps", `case "$1" in
ps) printf 'a1\nb2\n' ;;
inspect) printf '/shop-db-1 shop-feat-old_bay=o1\n'; echo 'Error: No such object: b2' >&2; exit 1 ;;
network) printf 'bridge b0\n' ;;
esac`, map[string][]string{"shop-feat-old_bay": {"shop-db-1"}}, false},
		{"socket gone", `case "$1" in
ps) printf 'a1\n' ;;
inspect) echo 'dial unix /var/run/docker.sock: connect: no such file or directory' >&2; exit 1 ;;
esac`, nil, true},
		{"inspect fails", `case "$1" in
ps) printf 'a1\n' ;;
inspect) echo 'Cannot connect to the Docker daemon' >&2; exit 1 ;;
esac`, nil, true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			fakeDocker(t, test.script)
			got, err := NewDocker(nil, t.TempDir()).MissingNetworks(t.Context(), "shop")
			if (err != nil) != test.err || !maps.EqualFunc(got, test.want, slices.Equal) || (got == nil) != (test.want == nil) {
				t.Errorf("MissingNetworks = %q, %v, want %q", got, err, test.want)
			}
		})
	}
}

// calls records what the engine logs of each call that changes state, or that found nothing to change.
type calls struct {
	shown
	lines []string
}

func (recorded *calls) Engine(_, kind, subject string, _ time.Duration) {
	recorded.lines = append(recorded.lines, kind+" "+subject)
}

func (recorded *calls) Unchanged(_, kind, subject, why string) {
	recorded.lines = append(recorded.lines, kind+" "+subject+": "+why)
}

// network connect names the service it connects, and a container on the network already logs why it changed
// nothing, unless the ctx is quiet.
func TestConnectLogsTheService(t *testing.T) {
	fakeDocker(t, `[ "$4" = web ] && exit 0
echo 'endpoint with name shop-db-1 already exists in network shop-feat-x_bay' >&2; exit 1`)
	log := &calls{}
	docker := NewDocker(log, t.TempDir())
	for _, ctx := range []context.Context{t.Context(), Quietly(t.Context())} {
		for _, service := range []string{"web", "db"} {
			if _, err := docker.Connect(ctx, "shop-feat-x_bay", "shop-"+service+"-1", []string{service}); err != nil {
				t.Fatal(err)
			}
		}
	}
	want := []string{"network connect shop-feat-x_bay web", "network connect shop-feat-x_bay db: already connected",
		"network connect shop-feat-x_bay web"}
	if !slices.Equal(log.lines, want) {
		t.Errorf("logged %q, want %q", log.lines, want)
	}
}
