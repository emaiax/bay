package dock

import (
	"os"
	"strings"
	"testing"
)

// The goldens of testdata hold the override of each plan on the same config.
var plans = map[string]Plan{
	"override-share": {Project: "orbit-feat-x", Offset: 8524, MainServices: []string{"terra", "proxima", "customs"},
		Skip: []string{"fleet-monitor"}, Share: []Volume{{"sol_bundle", "orbit_sol_bundle"}}, Network: "orbit-feat-x_bay"},
	"override-isolated": {Project: "orbit-feat-y", Offset: 30, Network: "orbit-feat-y_bay"},
}

func golden(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestOverrideYAMLMatchesTheGoldens(t *testing.T) {
	compose := orbit(t)
	for name, plan := range plans {
		if got, want := NewOverride(compose, plan).YAML(), golden(t, name+".yml"); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, want)
		}
	}
}

func TestOverrideProblemsMatchTheGoldens(t *testing.T) {
	compose := orbit(t)
	override := NewOverride(compose, plans["override-share"])
	if got, want := strings.Join(override.Problems(compose), "\n")+"\n", golden(t, "problems.txt"); got != want {
		t.Errorf("problems against main:\n%s\nwant\n%s", got, want)
	}
	missing := override.Problems(parse(t, `{"name": "x", "services": {}}`))
	if got, want := strings.Join(missing[:3], "\n")+"\n", golden(t, "problems-empty.txt"); got != want {
		t.Errorf("problems against no service:\n%s\nwant\n%s", got, want)
	}
}

func TestOverrideReadByComposeHasNoProblem(t *testing.T) {
	compose := parse(t, `{"name": "shop", "services": {"web": {"ports": [{"target": 80, "published": "8080", "protocol": "tcp"}]},
		"db": {}}}`)
	override := NewOverride(compose, Plan{Project: "shop-x", Offset: 10, MainServices: []string{"db"}, Network: "shop-x_bay"})
	after := parse(t, `{"name": "shop-x", "services": {"web": {"ports": [{"target": 80, "published": "8090", "protocol": "tcp"}],
		"networks": {"default": null, "bay": null}}, "db": {"scale": 0}}}`)
	if problems := override.Problems(after); len(problems) != 0 {
		t.Errorf("problems = %v", problems)
	}
	want := "name: \"shop-x\"\nservices:\n  \"web\":\n    ports: !override\n" +
		"      - {\"target\":80,\"published\":\"8090\",\"protocol\":\"tcp\"}\n    networks: [\"default\",\"bay\"]\n" +
		"  \"db\":\n    scale: 0\n    deploy: {\"replicas\": 0}\nnetworks:\n  bay: {\"external\":true,\"name\":\"shop-x_bay\"}\n"
	if got := override.YAML(); got != want {
		t.Errorf("YAML =\n%s\nwant\n%s", got, want)
	}
}
