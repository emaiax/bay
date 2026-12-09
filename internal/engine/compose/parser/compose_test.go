package parser

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func orbit(t *testing.T) Compose {
	t.Helper()
	data, err := os.ReadFile("testdata/orbit-config.json")
	if err != nil {
		t.Fatal(err)
	}
	compose, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return compose
}

func parse(t *testing.T, data string) Compose {
	t.Helper()
	compose, err := Parse([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return compose
}

func TestComposeReadsOrbit(t *testing.T) {
	compose := orbit(t)
	var published []Port
	for _, port := range compose.Ports() {
		if port.Published != "" {
			published = append(published, port)
		}
	}
	if len(published) != 31 {
		t.Errorf("published ports = %d, want 31", len(published))
	}
	index := slices.IndexFunc(published, func(port Port) bool { return port.Service == "sol" })
	if port := published[index]; port.Target != 3000 || port.Published != "13000" || port.Protocol != "tcp" {
		t.Errorf("sol port = %+v", port)
	}
	users := compose.VolumeUsers()
	if !slices.Equal(users["sol_bundle"], []string{"fleet", "sol"}) || !slices.Equal(users["terra_data"], []string{"terra"}) {
		t.Errorf("volume users = %v", users)
	}
	if _, ok := users["/repo/db/terra.sql"]; ok {
		t.Error("a bind mount counts as a volume")
	}
}

func TestComposeNetworksAndVolumes(t *testing.T) {
	compose := parse(t, `{"services": {"a": {"networks": {"x": null, "default": null}}, "b": {"network_mode": "host"}, "c": {}},
		"volumes": {"data": {"name": "orbit_data"}}}`)
	if got, ok := compose.Networks("a"); !ok || !slices.Equal(got, []string{"x", "default"}) {
		t.Errorf("networks of a = %v, %v", got, ok)
	}
	if _, ok := compose.Networks("b"); ok {
		t.Error("a service with network_mode has networks")
	}
	if got, _ := compose.Networks("c"); !slices.Equal(got, []string{"default"}) {
		t.Errorf("networks of c = %v", got)
	}
	if name, ok := compose.VolumeName("data"); !ok || name != "orbit_data" {
		t.Errorf("VolumeName = %q, %v", name, ok)
	}
	if _, ok := compose.VolumeName("x"); ok {
		t.Error("VolumeName(x) found a volume the config does not have")
	}
}

func TestComposeKeepsServicesInOrder(t *testing.T) {
	compose := parse(t, `{"services": {"web": {}, "api": {}, "db": {}}}`)
	if got := compose.Services(); !slices.Equal(got, []string{"web", "api", "db"}) {
		t.Errorf("services = %v", got)
	}
	if got := parse(t, `{"name": "x"}`).Services(); len(got) != 0 {
		t.Errorf("services of no services = %v", got)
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
