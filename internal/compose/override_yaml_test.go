package compose

import (
	"os"
	"strings"
	"testing"
)

// The goldens of testdata hold the override of each plan on the same config.
var plans = map[string]Plan{
	"override-share": {Project: "orbit-feat-x", Offset: 8524, Main: []string{"terra", "proxima", "customs"},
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
	c := orbit(t)
	for name, plan := range plans {
		if got, want := NewOverride(c, plan).YAML(), golden(t, name+".yml"); got != want {
			t.Errorf("%s:\n%s\nwant\n%s", name, got, want)
		}
	}
}

func TestOverrideProblemsMatchTheGoldens(t *testing.T) {
	c := orbit(t)
	o := NewOverride(c, plans["override-share"])
	if got, want := strings.Join(o.Problems(c), "\n")+"\n", golden(t, "problems.txt"); got != want {
		t.Errorf("problems against main:\n%s\nwant\n%s", got, want)
	}
	missing := o.Problems(parse(t, `{"name": "x", "services": {}}`))
	if got, want := strings.Join(missing[:3], "\n")+"\n", golden(t, "problems-empty.txt"); got != want {
		t.Errorf("problems against no service:\n%s\nwant\n%s", got, want)
	}
}

func TestOverrideReadByComposeHasNoProblem(t *testing.T) {
	c := parse(t, `{"name": "shop", "services": {"web": {"ports": [{"target": 80, "published": "8080", "protocol": "tcp"}]},
		"db": {}}}`)
	o := NewOverride(c, Plan{Project: "shop-x", Offset: 10, Main: []string{"db"}, Network: "shop-x_bay"})
	after := parse(t, `{"name": "shop-x", "services": {"web": {"ports": [{"target": 80, "published": "8090", "protocol": "tcp"}],
		"networks": {"default": null, "bay": null}}, "db": {"scale": 0}}}`)
	if problems := o.Problems(after); len(problems) != 0 {
		t.Errorf("problems = %v", problems)
	}
	want := "name: \"shop-x\"\nservices:\n  \"web\":\n    ports: !override\n" +
		"      - {\"target\":80,\"published\":\"8090\",\"protocol\":\"tcp\"}\n    networks: [\"default\",\"bay\"]\n" +
		"  \"db\":\n    scale: 0\n    deploy: {\"replicas\": 0}\nnetworks:\n  bay: {\"external\":true,\"name\":\"shop-x_bay\"}\n"
	if got := o.YAML(); got != want {
		t.Errorf("YAML =\n%s\nwant\n%s", got, want)
	}
}

// JSONText escapes the quote, the backslash and control characters only.
func TestJSONTextEscapesOnlyWhatJSONNeeds(t *testing.T) {
	cases := map[string]string{
		"a b c":             "\"a b c\"",
		"\x01\x1a\x1f\x7f":  `"\u0001\u001a\u001f` + "\x7f\"",
		"é<>&/":             `"é<>&/"`,
		"q\"b\\s\n\t\r\b\f": `"q\"b\\s\n\t\r\b\f"`,
	}
	for in, want := range cases {
		if got := JSONText(in); got != want {
			t.Errorf("JSONText(%q) = %q, want %q", in, got, want)
		}
	}
}
