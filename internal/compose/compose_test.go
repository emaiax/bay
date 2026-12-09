package compose

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/config"
)

func orbit(t *testing.T) Compose {
	t.Helper()
	data, err := os.ReadFile("testdata/orbit-config.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func parse(t *testing.T, data string) Compose {
	t.Helper()
	c, err := Parse([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestComposeReadsOrbit(t *testing.T) {
	c := orbit(t)
	var published []Port
	for _, p := range c.Ports() {
		if p.Published != "" {
			published = append(published, p)
		}
	}
	if len(published) != 31 {
		t.Errorf("published ports = %d, want 31", len(published))
	}
	i := slices.IndexFunc(published, func(p Port) bool { return p.Service == "sol" })
	if p := published[i]; p.Target != 3000 || p.Published != "13000" || p.Protocol != "tcp" {
		t.Errorf("sol port = %+v", p)
	}
	users := c.VolumeUsers()
	if !slices.Equal(users["sol_bundle"], []string{"fleet", "sol"}) || !slices.Equal(users["terra_data"], []string{"terra"}) {
		t.Errorf("volume users = %v", users)
	}
	if _, ok := users["/repo/db/terra.sql"]; ok {
		t.Error("a bind mount counts as a volume")
	}
}

func TestComposeNetworksAndVolumes(t *testing.T) {
	c := parse(t, `{"services": {"a": {"networks": {"x": null, "default": null}}, "b": {"network_mode": "host"}, "c": {}},
		"volumes": {"data": {"name": "orbit_data"}}}`)
	if got, ok := c.Networks("a"); !ok || !slices.Equal(got, []string{"x", "default"}) {
		t.Errorf("networks of a = %v, %v", got, ok)
	}
	if _, ok := c.Networks("b"); ok {
		t.Error("a service with network_mode has networks")
	}
	if got, _ := c.Networks("c"); !slices.Equal(got, []string{"default"}) {
		t.Errorf("networks of c = %v", got)
	}
	if name, err := c.VolumeName("data"); err != nil || name != "orbit_data" {
		t.Errorf("VolumeName = %q, %v", name, err)
	}
	var cfgErr config.Error
	if _, err := c.VolumeName("x"); !errors.As(err, &cfgErr) || err.Error() != "no volume x in docker compose config" {
		t.Errorf("VolumeName(x) = %v", err)
	}
}

func TestComposeKeepsServicesInOrder(t *testing.T) {
	c := parse(t, `{"services": {"web": {}, "api": {}, "db": {}}}`)
	if got := c.Services(); !slices.Equal(got, []string{"web", "api", "db"}) {
		t.Errorf("services = %v", got)
	}
	if got := parse(t, `{"name": "x"}`).Services(); len(got) != 0 {
		t.Errorf("services of no services = %v", got)
	}
}

func TestMoved(t *testing.T) {
	c := parse(t, `{"services": {
		"web": {"ports": [{"target": 3000, "published": "13000", "protocol": "tcp"}, {"target": 53, "published": "5353", "protocol": "udp"}]},
		"db": {"ports": [{"target": 5432, "published": "15432", "protocol": "tcp"}, {"target": 5432, "host_ip": "127.0.0.1", "protocol": "tcp"}]},
		"jobs": {"scale": 0, "ports": [{"target": 9000, "published": "9000", "protocol": "tcp"}]},
		"range": {"ports": [{"target": 8000, "published": "8000-8002", "protocol": "tcp"}]}}}`)
	o := c.Moved(30, []string{"db"}, nil)
	env, err := o.Env()
	if err != nil {
		t.Fatal(err)
	}
	want := []Var{{"BAY_PORT_WEB_3000", "13030"}, {"BAY_PORT_WEB_53", "5383"}, {"BAY_PORT_RANGE_8000", "8030-8032"}}
	if !slices.Equal(env, want) {
		t.Errorf("env = %v, want %v", env, want)
	}
	tcp := []TCPPort{{"web", 3000, "13030", ""}, {"range", 8000, "8030-8032", ""}}
	if got := o.TCPPorts(); !slices.Equal(got, tcp) {
		t.Errorf("tcp ports = %v", got)
	}
	moves := []Move{{"13000", "13030", ""}, {"5353", "5383", ""}, {"8000", "8030", ""}, {"8001", "8031", ""}, {"8002", "8032", ""}}
	if got := o.PortMap(); !slices.Equal(got, moves) {
		t.Errorf("port map = %v", got)
	}
}

// A service shared from main keeps no port of its own, and one shared from a dock reaches the port and the host that
// dock publishes it on.
func TestMovedReachesASourceDock(t *testing.T) {
	c := parse(t, `{"services": {
		"web": {"ports": [{"target": 3000, "published": "13000", "protocol": "tcp"}]},
		"db": {"ports": [{"target": 5432, "published": "15432", "protocol": "tcp"}]},
		"cache": {"ports": [{"target": 6379, "published": "16379", "protocol": "tcp"}]}}}`)
	// The source publishes db on a port of its own files, not main's port moved by its offset.
	o := c.Moved(30, []string{"db", "cache"}, map[string]Source{"db": {Host: "feat-api.shop.localhost",
		Ports: []Port{{Service: "db", Target: 5432, Published: "15452", Protocol: "tcp"}}}})
	env, err := o.Env()
	if err != nil {
		t.Fatal(err)
	}
	if want := []Var{{"BAY_PORT_WEB_3000", "13030"}, {"BAY_PORT_DB_5432", "15452"}}; !slices.Equal(env, want) {
		t.Errorf("env = %v, want %v", env, want)
	}
	tcp := []TCPPort{{"web", 3000, "13030", ""}, {"db", 5432, "15452", "feat-api.shop.localhost"}}
	if got := o.TCPPorts(); !slices.Equal(got, tcp) {
		t.Errorf("tcp ports = %v, want %v", got, tcp)
	}
	if got, want := o.PortMap(), []Move{{"13000", "13030", ""}, {"15432", "15452", "feat-api.shop.localhost"}}; !slices.Equal(got, want) {
		t.Errorf("port map = %v, want %v", got, want)
	}
}

// Two ports of one container port meet the two of the source in order, and a range moves only onto a range as long.
func TestMovedMatchesTheSourcePortsInOrder(t *testing.T) {
	c := parse(t, `{"services": {
		"db": {"ports": [{"target": 5432, "published": "5432", "protocol": "tcp"}, {"target": 5432, "published": "5433", "protocol": "tcp"}]},
		"web": {"ports": [{"target": 80, "published": "8000-8002", "protocol": "tcp"}]}}}`)
	o := c.Moved(10, []string{"db", "web"}, map[string]Source{
		"db":  {Ports: []Port{{Target: 5432, Published: "15452", Protocol: "tcp"}, {Target: 5432, Published: "15453", Protocol: "tcp"}}},
		"web": {Ports: []Port{{Target: 80, Published: "9000", Protocol: "tcp"}}},
	})
	if got, want := o.PortMap(), []Move{{"5432", "15452", ""}, {"5433", "15453", ""}}; !slices.Equal(got, want) {
		t.Errorf("port map = %v, want %v", got, want)
	}
}

func TestEnvRefusesTwoValuesForOneVariable(t *testing.T) {
	c := parse(t, `{"services": {"web": {"ports": [{"target": 80, "published": "8080", "protocol": "tcp"},
		{"target": 80, "published": "8081", "protocol": "udp"}]}}}`)
	_, err := c.Moved(0, nil, nil).Env()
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
	sourced := src.Moved(0, []string{"db"}, map[string]Source{"db": {Host: "feat-api.shop.localhost",
		Ports: []Port{{Target: 5432, Published: "70000", Protocol: "tcp"}}}})
	if err := sourced.CheckPorts(); err == nil || err.Error() != "db publishes 5432 on 70000, outside 1 to 65535. It comes from "+
		"the dock at feat-api.shop.localhost: undock that dock and dock it again for a smaller offset" {
		t.Errorf("CheckPorts of a source = %v", err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := parse(t, `{"services": {"web": {"ports": [{"target": 80, "published": "`+tc.published+`", "protocol": "tcp"}]}}}`)
			o := c.Moved(20000, nil, nil)
			if _, err := o.Env(); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Errorf("Env = %v, want %s", err, tc.want)
			}
			if err := o.CheckPorts(); err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Errorf("CheckPorts = %v, want %s", err, tc.want)
			}
		})
	}
	if err := parse(t, `{"services": {"web": {"ports": [{"target": 80, "published": "45535", "protocol": "tcp"}]}}}`).
		Moved(20000, nil, nil).CheckPorts(); err != nil {
		t.Errorf("CheckPorts of 65535 = %v", err)
	}
}

func TestPorts(t *testing.T) {
	if got := Shift("13000", 30); got != "13030" {
		t.Errorf("Shift = %q", got)
	}
	if got := Shift("8000-8002", 30); got != "8030-8032" {
		t.Errorf("Shift range = %q", got)
	}
	if got := Numbers("8000-8002"); !slices.Equal(got, []int{8000, 8001, 8002}) {
		t.Errorf("Numbers = %v", got)
	}
	if got := Moves([]string{"x", "80", "80"}, 1); !slices.Equal(got, []Move{{"80", "81", ""}}) {
		t.Errorf("Moves = %v", got)
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	files := Files{Dir: dir}
	if files.File() != "" || files.Override() != "" {
		t.Errorf("empty dir = %q, %q", files.File(), files.Override())
	}
	write := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("services: {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("docker-compose.yml")
	if files.File() != "docker-compose.yml" || files.Override() != "docker-compose.override.yml" {
		t.Errorf("docker-compose.yml = %q, %q", files.File(), files.Override())
	}
	write("compose.yaml")
	if files.File() != "compose.yaml" || files.Override() != "compose.override.yaml" {
		t.Errorf("compose.yaml = %q, %q", files.File(), files.Override())
	}
}
