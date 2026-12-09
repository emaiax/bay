package dock

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// orbit is the config of scenario/orbit
func orbit(t *testing.T) parser.Compose {
	t.Helper()
	data, err := os.ReadFile("testdata/orbit-config.json")
	if err != nil {
		t.Fatal(err)
	}
	compose, err := parser.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return compose
}

func parse(t *testing.T, data string) parser.Compose {
	t.Helper()
	compose, err := parser.Parse([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return compose
}

func TestVolumeNameIsAConfigError(t *testing.T) {
	compose := parse(t, `{"services": {}, "volumes": {"data": {"name": "orbit_data"}}}`)
	if name, err := VolumeName(compose, "data"); err != nil || name != "orbit_data" {
		t.Errorf("VolumeName = %q, %v", name, err)
	}
	var cfgErr config.Error
	if _, err := VolumeName(compose, "x"); !errors.As(err, &cfgErr) || err.Error() != "no volume x in docker compose config" {
		t.Errorf("VolumeName(x) = %v", err)
	}
}

func TestMoved(t *testing.T) {
	compose := parse(t, `{"services": {
		"web": {"ports": [{"target": 3000, "published": "13000", "protocol": "tcp"}, {"target": 53, "published": "5353", "protocol": "udp"}]},
		"db": {"ports": [{"target": 5432, "published": "15432", "protocol": "tcp"}, {"target": 5432, "host_ip": "127.0.0.1", "protocol": "tcp"}]},
		"jobs": {"scale": 0, "ports": [{"target": 9000, "published": "9000", "protocol": "tcp"}]},
		"range": {"ports": [{"target": 8000, "published": "8000-8002", "protocol": "tcp"}]}}}`)
	override := Moved(compose, 30, []string{"db"}, nil)
	env, err := override.Env()
	if err != nil {
		t.Fatal(err)
	}
	want := []cargo.Var{{Name: "BAY_PORT_WEB_3000", Value: "13030"}, {Name: "BAY_PORT_WEB_53", Value: "5383"}, {Name: "BAY_PORT_RANGE_8000", Value: "8030-8032"}}
	if !slices.Equal(env, want) {
		t.Errorf("env = %v, want %v", env, want)
	}
	tcp := []TCPPort{{"web", 3000, "13030", ""}, {"range", 8000, "8030-8032", ""}}
	if got := override.TCPPorts(); !slices.Equal(got, tcp) {
		t.Errorf("tcp ports = %v", got)
	}
	moves := []cargo.Port{{From: "13000", To: "13030", Host: ""}, {From: "5353", To: "5383", Host: ""}, {From: "8000", To: "8030", Host: ""}, {From: "8001", To: "8031", Host: ""}, {From: "8002", To: "8032", Host: ""}}
	if got := override.PortMap(); !slices.Equal(got, moves) {
		t.Errorf("port map = %v", got)
	}
}

// A service shared from main keeps no port of its own, and one shared from a dock reaches the port and the host that
// dock publishes it on.
func TestMovedReachesASourceDock(t *testing.T) {
	compose := parse(t, `{"services": {
		"web": {"ports": [{"target": 3000, "published": "13000", "protocol": "tcp"}]},
		"db": {"ports": [{"target": 5432, "published": "15432", "protocol": "tcp"}]},
		"cache": {"ports": [{"target": 6379, "published": "16379", "protocol": "tcp"}]}}}`)
	// The source publishes db on a port of its own files, not main's port moved by its offset.
	override := Moved(compose, 30, []string{"db", "cache"}, map[string]Source{"db": {Host: "feat-api.shop.localhost",
		Ports: []parser.Port{{Service: "db", Target: 5432, Published: "15452", Protocol: "tcp"}}}})
	env, err := override.Env()
	if err != nil {
		t.Fatal(err)
	}
	if want := []cargo.Var{{Name: "BAY_PORT_WEB_3000", Value: "13030"}, {Name: "BAY_PORT_DB_5432", Value: "15452"}}; !slices.Equal(env, want) {
		t.Errorf("env = %v, want %v", env, want)
	}
	tcp := []TCPPort{{"web", 3000, "13030", ""}, {"db", 5432, "15452", "feat-api.shop.localhost"}}
	if got := override.TCPPorts(); !slices.Equal(got, tcp) {
		t.Errorf("tcp ports = %v, want %v", got, tcp)
	}
	if got, want := override.PortMap(), []cargo.Port{{From: "13000", To: "13030", Host: ""}, {From: "15432", To: "15452", Host: "feat-api.shop.localhost"}}; !slices.Equal(got, want) {
		t.Errorf("port map = %v, want %v", got, want)
	}
}

// Two ports of one container port meet the two of the source in order, and a range moves only onto a range as long.
func TestMovedMatchesTheSourcePortsInOrder(t *testing.T) {
	compose := parse(t, `{"services": {
		"db": {"ports": [{"target": 5432, "published": "5432", "protocol": "tcp"}, {"target": 5432, "published": "5433", "protocol": "tcp"}]},
		"web": {"ports": [{"target": 80, "published": "8000-8002", "protocol": "tcp"}]}}}`)
	override := Moved(compose, 10, []string{"db", "web"}, map[string]Source{
		"db":  {Ports: []parser.Port{{Target: 5432, Published: "15452", Protocol: "tcp"}, {Target: 5432, Published: "15453", Protocol: "tcp"}}},
		"web": {Ports: []parser.Port{{Target: 80, Published: "9000", Protocol: "tcp"}}},
	})
	if got, want := override.PortMap(), []cargo.Port{{From: "5432", To: "15452", Host: ""}, {From: "5433", To: "15453", Host: ""}}; !slices.Equal(got, want) {
		t.Errorf("port map = %v, want %v", got, want)
	}
}

func TestEnvRefusesTwoValuesForOneVariable(t *testing.T) {
	compose := parse(t, `{"services": {"web": {"ports": [{"target": 80, "published": "8080", "protocol": "tcp"},
		{"target": 80, "published": "8081", "protocol": "udp"}]}}}`)
	_, err := Moved(compose, 0, nil, nil).Env()
	if err == nil || err.Error() != "web:80/tcp and web:80/udp all set BAY_PORT_WEB_80: 8080, 8081" {
		t.Errorf("Env = %v", err)
	}
}

// A high port of main moved by a large offset leaves the host's ports: Env and CheckPorts name the service and the port
// before Compose sees the override.
func TestMovedRefusesAPortPastTheLast(t *testing.T) {
	cases := []struct{ name, published, want string }{
		{"a port", "60000", "web publishes 80 on 80000, outside 1 to 65535"},
		{"the end of a range", "45000-45600", "web publishes 80 on 65000-65600, outside 1 to 65535"},
	}
	src := parse(t, `{"services": {"db": {"ports": [{"target": 5432, "published": "5432", "protocol": "tcp"}]}}}`)
	sourced := Moved(src, 0, []string{"db"}, map[string]Source{"db": {Host: "feat-api.shop.localhost",
		Ports: []parser.Port{{Target: 5432, Published: "70000", Protocol: "tcp"}}}})
	if err := sourced.CheckPorts(); err == nil || err.Error() != "db publishes 5432 on 70000, outside 1 to 65535. It comes from "+
		"the dock at feat-api.shop.localhost: undock that dock and dock it again for a smaller offset" {
		t.Errorf("CheckPorts of a source = %v", err)
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			compose := parse(t, `{"services": {"web": {"ports": [{"target": 80, "published": "`+test.published+`", "protocol": "tcp"}]}}}`)
			override := Moved(compose, 20000, nil, nil)
			if _, err := override.Env(); err == nil || !strings.HasPrefix(err.Error(), test.want) {
				t.Errorf("Env = %v, want %s", err, test.want)
			}
			if err := override.CheckPorts(); err == nil || !strings.HasPrefix(err.Error(), test.want) {
				t.Errorf("CheckPorts = %v, want %s", err, test.want)
			}
		})
	}
	compose := parse(t, `{"services": {"web": {"ports": [{"target": 80, "published": "45535", "protocol": "tcp"}]}}}`)
	if err := Moved(compose, 20000, nil, nil).CheckPorts(); err != nil {
		t.Errorf("CheckPorts of 65535 = %v", err)
	}
}

func TestPorts(t *testing.T) {
	if got := shift("13000", 30); got != "13030" {
		t.Errorf("Shift = %q", got)
	}
	if got := shift("8000-8002", 30); got != "8030-8032" {
		t.Errorf("Shift range = %q", got)
	}
	if got := numbers("8000-8002"); !slices.Equal(got, []int{8000, 8001, 8002}) {
		t.Errorf("Numbers = %v", got)
	}
	if got := portMoves([]string{"x", "80", "80"}, 1); !slices.Equal(got, []cargo.Port{{From: "80", To: "81", Host: ""}}) {
		t.Errorf("Moves = %v", got)
	}
}
