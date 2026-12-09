package bay

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
)

const answersConfig = `version: 1
project: shop
cargo:
  files:
    env: {name: .env, mode: copy}
  volumes:
    data: {name: db_data, ask: [copy, fresh], mode: copy}
    cache: {name: cache, mode: fresh}
  services:
    db: {name: db, ask: [share, fresh], mode: share}
`

func manifest(t *testing.T) config.CargoManifest {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".bay.yaml")
	if err := os.WriteFile(path, []byte(answersConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Cargo
}

func modesText(modes Modes) string {
	text := ""
	for _, mode := range modes {
		text += mode.ID + "=" + mode.Mode + " "
	}
	return text
}

func TestAnswers(t *testing.T) {
	users := map[string][]string{"db_data": {"db"}, "cache": {"web"}}
	var asked []string
	pick := func(item cargo.Item) (string, error) {
		asked = append(asked, item.ID)
		return item.Mode, nil
	}
	cases := []struct {
		name     string
		inherit  []string
		inherits []string
		kept     map[string]string
		want     string
		asked    string
		err      string
	}{
		{"asks the services first, then skips a volume only main uses", nil, nil, nil, "env=copy data=skip cache=fresh db=share ", "db ", ""},
		{"asks the volume once its service starts here", []string{"db=fresh"}, nil, nil, "env=copy data=copy cache=fresh db=fresh ", "data ", ""},
		{"takes a kept mode over the question", nil, nil, map[string]string{"db": "fresh", "data": "copy"}, "env=copy data=copy cache=fresh db=fresh ", "", ""},
		{"ignores a kept mode the item cannot take", nil, nil, map[string]string{"db": "skip"}, "env=copy data=skip cache=fresh db=share ", "db ", ""},
		{"refuses --inherit with no mode", []string{"db"}, nil, nil, "", "", "--inherit db: use <id>=<mode>"},
		{"refuses an unknown id", []string{"nope=x"}, nil, nil, "", "", "--inherit nope=x: no item has the id nope"},
		{"refuses a mode the item cannot take", []string{"db=skip"}, nil, nil, "", "", "--inherit db=skip: use one of share, fresh"},
		{"splits --inherits at commas", nil, []string{"db=fresh,data=fresh"}, nil, "env=copy data=fresh cache=fresh db=fresh ", "", ""},
		{"merges --inherit and --inherits", []string{"db=fresh"}, []string{"data=fresh", "cache=fresh"}, nil, "env=copy data=fresh cache=fresh db=fresh ", "", ""},
		{"refuses an item set twice in --inherit", []string{"db=fresh", "db=share"}, nil, nil, "", "", "db is set twice: fresh in --inherit and share in --inherit"},
		{"refuses an item set in both flags", []string{"db=fresh"}, []string{"data=copy,db=fresh"}, nil, "", "", "db is set twice: fresh in --inherit and fresh in --inherits"},
		{"refuses an empty item of --inherits", nil, []string{"db=fresh,,data=copy"}, nil, "", "", "--inherits db=fresh,,data=copy: an empty item, use <id>=<mode>[,<id>=<mode>...]"},
		{"refuses an item of --inherits with no mode", nil, []string{"db=fresh,data"}, nil, "", "", "--inherits data: use <id>=<mode>"},
		{"trims the space after a comma", nil, []string{"db=fresh, data=fresh"}, nil, "env=copy data=fresh cache=fresh db=fresh ", "", ""},
		{"names --inherits in the error of a mode", nil, []string{"db=skip"}, nil, "", "", "--inherits db=skip: use one of share, fresh"},
		{"refuses a mode for a volume bay skips", []string{"data=fresh"}, nil, nil, "", "", "--inherit data: only services in mode share or skip use db_data, so bay skips it"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			asked = nil
			answers, err := NewAnswers(manifest(t), test.inherit, test.inherits, pick, test.kept)
			var modes Modes
			if err == nil {
				modes, err = answers.Modes(users)
			}
			if test.err != "" {
				if err == nil || err.Error() != test.err {
					t.Errorf("err = %v, want %q", err, test.err)
				}
				return
			}
			if err != nil || modesText(modes) != test.want || joined(asked) != test.asked {
				t.Errorf("= %q (asked %v), %v; want %q (asked %q)", modesText(modes), asked, err, test.want, test.asked)
			}
		})
	}
}

func joined(list []string) string {
	text := ""
	for _, item := range list {
		text += item + " "
	}
	return text
}

// share@<dock> sets the mode share and names the dock, only on a service item.
func TestAnswersShareFromADock(t *testing.T) {
	pick := func(item cargo.Item) (string, error) { return item.Mode, nil }
	answers, err := NewAnswers(manifest(t), []string{"db=share@feat/api"}, nil, pick, nil)
	if err != nil {
		t.Fatal(err)
	}
	modes, err := answers.Modes(nil)
	if err != nil {
		t.Fatal(err)
	}
	if mode, _ := modes.Get("db"); mode != "share" || answers.Named()["db"] != "feat/api" {
		t.Errorf("db = %s from %q, want share from feat/api", mode, answers.Named()["db"])
	}
	if answers, _ := NewAnswers(manifest(t), nil, []string{"db=share@2"}, pick, nil); answers.Named()["db"] != "2" {
		t.Errorf("--inherits db=share@2 names %q", answers.Named()["db"])
	}
	refused := map[string]string{
		"db=share@":        "--inherit db=share@: use db=share@<branch> or db=share@<dock>",
		"data=share@x":     "--inherit data=share@x: share@ takes a service item: volumes and files share from main",
		"env=share@feat/a": "--inherit env=share@feat/a: share@ takes a service item: volumes and files share from main",
	}
	if _, err := NewAnswers(manifest(t), []string{"db=share@feat/api"}, []string{"db=share@feat/api"}, pick, nil); err == nil ||
		err.Error() != "db is set twice: share@feat/api in --inherit and share@feat/api in --inherits" {
		t.Errorf("set twice: err = %v", err)
	}
	for value, want := range refused {
		if _, err := NewAnswers(manifest(t), []string{value}, nil, pick, nil); err == nil || err.Error() != want {
			t.Errorf("%s: err = %v, want %q", value, err, want)
		}
	}
}

// A dock picked in the question becomes the named source of share, as --inherit db=share@<dock>, share from main names
// main, and a plain share from --yes or no terminal names nothing, so bay reset keeps the recorded source.
func TestAnswersSharePickedFromADock(t *testing.T) {
	cases := []struct {
		picked, dock string
		named        bool
	}{{"share@4", "4", true}, {"share@", "", true}, {"share", "", false}}
	for _, test := range cases {
		answers, err := NewAnswers(manifest(t), nil, nil, func(item cargo.Item) (string, error) {
			if item.ID == "db" {
				return test.picked, nil
			}
			return item.Mode, nil
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		modes, err := answers.Modes(nil)
		if mode, _ := modes.Get("db"); err != nil || mode != "share" {
			t.Fatalf("%s: db = %q, %v", test.picked, mode, err)
		}
		if dock, named := answers.Named()["db"]; named != test.named || dock != test.dock {
			t.Errorf("%s: named %q, %v, want %q, %v", test.picked, dock, named, test.dock, test.named)
		}
	}
}
