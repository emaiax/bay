package engine

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// bay copy volumes names the containers it stops, so RunningServices asks one docker ps for names, not IDs.
func TestRunningServicesListsNames(t *testing.T) {
	fakeDocker(t, `[ "$*" = "ps --format {{.Label \"com.docker.compose.service\"}}\\t{{.Names}} `+
		`--filter label=com.docker.compose.project=shop --filter status=running" ] || exit 9
printf 'db\tshop-db-1\ns3\tshop-s3-1\ndb\tshop-db-2\n'`)
	got, err := NewDocker(nil, t.TempDir()).RunningServices(t.Context(), "shop")
	want := map[string][]string{"db": {"shop-db-1", "shop-db-2"}, "s3": {"shop-s3-1"}}
	if err != nil || !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("RunningServices = %q, %v", got, err)
	}
}

// ContainerStates reads the OOM flag of every container of the project with one docker inspect, in the order of ps
func TestContainerStatesInspectsOnce(t *testing.T) {
	calls := filepath.Join(t.TempDir(), "calls")
	fakeDocker(t, `echo "$1" >> `+calls+`
case "$1" in
ps) printf 'web\trunning\tUp\tb2\ndb\texited\tExited (137)\ta1\n' ;;
inspect) [ "$*" = "inspect -f {{.State.OOMKilled}} a1 b2" ] || exit 9; printf 'true\nfalse\n' ;;
esac`)
	got, err := NewDocker(nil, t.TempDir()).ContainerStates(t.Context(), "shop")
	want := []ContainerState{{Service: "db", State: "exited", Status: "Exited (137)", OOM: true},
		{Service: "web", State: "running", Status: "Up"}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("ContainerStates = %+v, %v, want %+v", got, err, want)
	}
	if data, err := os.ReadFile(calls); err != nil || string(data) != "ps\ninspect\n" {
		t.Errorf("docker ran %q, %v, want one ps and one inspect", data, err)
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
