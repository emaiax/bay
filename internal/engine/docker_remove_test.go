package engine

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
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
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeDocker(t, tc.script)
			got, err := NewDocker(nil, t.TempDir()).MissingNetworks(t.Context(), "shop")
			if (err != nil) != tc.err || !maps.EqualFunc(got, tc.want, slices.Equal) || (got == nil) != (tc.want == nil) {
				t.Errorf("MissingNetworks = %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}

// RemoveProject hands NetworkContainers each network by name: its ps filter matches no short ID.
func TestRemoveProjectDisconnectsByNetworkName(t *testing.T) {
	log := filepath.Join(t.TempDir(), "calls")
	fakeDocker(t, `echo "$*" >> `+log+`
case "$1 $2" in
"network ls") if [ "$3" = -q ]; then printf '3f2a9c1b7d4e\n'; else printf 'shop-feat-x_bay\n'; fi ;;
"ps -a") [ "$4" = network=shop-feat-x_bay ] && printf 'shop-db-1\n' ;;
esac
exit 0`)
	if err := NewDocker(nil, t.TempDir()).RemoveProject(t.Context(), "shop-feat-x"); err != nil {
		t.Fatal(err)
	}
	calls, err := os.ReadFile(log)
	if err != nil || !strings.Contains(string(calls), "network disconnect shop-feat-x_bay shop-db-1") {
		t.Errorf("calls = %s, %v", calls, err)
	}
}

// calls records what the engine logs of each call that changes state, or that found nothing to change.
type calls struct {
	shown
	lines []string
}

func (c *calls) Engine(_, kind, subject string, _ time.Duration) {
	c.lines = append(c.lines, kind+" "+subject)
}
func (c *calls) Unchanged(_, kind, subject, why string) {
	c.lines = append(c.lines, kind+" "+subject+": "+why)
}

// network connect names the service it connects, and a container on the network already logs why it changed
// nothing, unless the ctx is quiet.
func TestConnectLogsTheService(t *testing.T) {
	fakeDocker(t, `[ "$4" = web ] && exit 0
echo 'endpoint with name shop-db-1 already exists in network shop-feat-x_bay' >&2; exit 1`)
	log := &calls{}
	d := NewDocker(log, t.TempDir())
	for _, ctx := range []context.Context{t.Context(), Quietly(t.Context())} {
		for _, service := range []string{"web", "db"} {
			if _, err := d.Connect(ctx, "shop-feat-x_bay", "shop-"+service+"-1", []string{service}); err != nil {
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
