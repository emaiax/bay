package bay

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestStateRead(t *testing.T) {
	cases := []struct {
		name, body string
		want       string
		err        string
	}{
		{"reads every field, modes in order", `{"branch": "feat/x", "dock": 2, "offset": 14738, "modes": {"db": "share", "bundle": "copy"}, "base": "abc"}`,
			"feat/x 2 14738 db=share,bundle=copy abc", ""},
		{"reads a file from before offsets", `{"branch": "a", "dock": 1, "modes": {}}`, "a 1 nil  ", ""},
		{"reads slot as the dock", `{"branch": "a", "slot": 3, "modes": {}}`, "a 3 nil  ", ""},
		{"keeps dock over slot", `{"branch": "a", "slot": 3, "dock": 4, "modes": {}}`, "a 4 nil  ", ""},
		{"refuses dock 0", `{"branch": "a", "dock": 0, "modes": {}}`, "", "expected"},
		{"refuses a float dock", `{"branch": "a", "dock": 1.0, "modes": {}}`, "", "expected"},
		{"refuses offset 0", `{"branch": "a", "dock": 1, "offset": 0, "modes": {}}`, "", "expected"},
		{"refuses a dock past the last", `{"branch": "a", "dock": 100, "modes": {}}`, "", "expected"},
		{"refuses a slot past the last dock", `{"branch": "x", "slot": 922337203685477580, "modes": {}}`, "", "expected"},
		{"refuses an offset of the last port", `{"branch": "a", "dock": 1, "offset": 65535, "modes": {}}`, "", "expected"},
		{"keeps the last dock and offset", `{"branch": "a", "dock": 99, "offset": 65534, "modes": {}}`, "a 99 65534  ", ""},
		{"refuses a mode that is no string", `{"branch": "a", "dock": 1, "modes": {"db": 1}}`, "", "expected"},
		{"refuses a list", `[1]`, "", "expected"},
		{"names the parse error", `{"branch":`, "", "unexpected end of JSON input"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "bay")
			if err := os.WriteFile(path, []byte(test.body), 0o644); err != nil {
				t.Fatal(err)
			}
			record, err := StateFile{Path: path}.Read()
			if test.err != "" {
				if err == nil || !strings.HasPrefix(err.Error(), path+": ") || !strings.Contains(err.Error(), test.err) {
					t.Errorf("err = %v, want %q", err, test.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			offset := "nil"
			if record.Offset != nil {
				offset = itoa(*record.Offset)
			}
			var modes []string
			for _, mode := range record.Modes {
				modes = append(modes, mode.ID+"="+mode.Mode)
			}
			if got := strings.Join([]string{record.Branch, itoa(record.Slot), offset, strings.Join(modes, ","), record.Base}, " "); got != test.want {
				t.Errorf("= %q, want %q", got, test.want)
			}
		})
	}
	if record, err := (StateFile{Path: filepath.Join(t.TempDir(), "none")}).Read(); record != nil || err != nil {
		t.Errorf("missing file = %v, %v", record, err)
	}
}

func itoa(number int) string { return strconv.Itoa(number) }

// The text of the state file for this data.
func TestStateWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bay")
	offset := 14738
	err := StateFile{Path: path}.Write(Record{Branch: "feat/x", Slot: 2, Offset: &offset,
		Modes: Modes{{"db", "share"}, {"a<b", "é"}}, Base: "abc"})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"branch\": \"feat/x\",\n  \"dock\": 2,\n  \"offset\": 14738,\n  \"modes\": {\n    \"db\": \"share\",\n" +
		"    \"a<b\": \"é\"\n  },\n  \"base\": \"abc\"\n}\n"
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("=\n%s\nwant\n%s", got, want)
	}
	if err := (StateFile{Path: path}).Write(Record{Branch: "a", Slot: 1}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "{\n  \"branch\": \"a\",\n  \"dock\": 1,\n  \"modes\": {\n  }\n}\n" {
		t.Errorf("no modes = %q", got)
	}
}

// What bay dock created goes last and reads back. A file without it reads as nil, and one with half of it is no state.
func TestStateOwns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bay")
	stateFile := StateFile{Path: path}
	if err := stateFile.Write(Record{Branch: "a", Slot: 1, Base: "abc", Owns: &Owns{Worktree: true}}); err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"branch\": \"a\",\n  \"dock\": 1,\n  \"modes\": {\n  },\n  \"base\": \"abc\",\n" +
		"  \"owns\": {\n    \"worktree\": true,\n    \"branch\": false\n  }\n}\n"
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("=\n%s\nwant\n%s", got, want)
	}
	if record, err := stateFile.Read(); err != nil || record.Owns == nil || *record.Owns != (Owns{Worktree: true}) {
		t.Errorf("read = %+v, %v", record, err)
	}
	if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if record, err := stateFile.Read(); err != nil || record.Owns != nil {
		t.Errorf("a file from before owns = %+v, %v", record, err)
	}
	if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}, "owns": {"worktree": true}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := stateFile.Read(); err == nil {
		t.Error("owns without branch read as a state")
	}
}

// A state file keeps the hash of each file the cargo copied, and one from before it has none.
func TestStateBrought(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bay")
	stateFile := StateFile{Path: path}
	brought := map[string]string{"b.txt": "sha256:bb", "a.txt": "sha256:aa"}
	if err := stateFile.Write(Record{Branch: "a", Slot: 1, Brought: brought}); err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"branch\": \"a\",\n  \"dock\": 1,\n  \"modes\": {\n  },\n" +
		"  \"brought\": {\n    \"a.txt\": \"sha256:aa\",\n    \"b.txt\": \"sha256:bb\"\n  }\n}\n"
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("=\n%s\nwant\n%s", got, want)
	}
	if record, err := stateFile.Read(); err != nil || !maps.Equal(record.Brought, brought) {
		t.Errorf("read = %+v, %v", record, err)
	}
	if err := stateFile.Write(Record{Branch: "a", Slot: 1, Brought: map[string]string{}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); strings.Contains(string(got), "brought") {
		t.Errorf("an empty brought is written:\n%s", got)
	}
	if err := stateFile.KeepBrought(brought); err != nil {
		t.Fatal(err)
	}
	if got := stateFile.keptBrought(); !maps.Equal(got, brought) {
		t.Errorf("kept = %v", got)
	}
	if err := stateFile.KeepBrought(nil); err != nil {
		t.Fatal(err)
	}
	if got := stateFile.keptBrought(); got != nil {
		t.Errorf("kept after none = %v", got)
	}
	if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if record, err := stateFile.Read(); err != nil || record.Brought != nil {
		t.Errorf("a file from before brought = %+v, %v", record, err)
	}
	for _, bad := range []string{`["a"]`, `{"a": 1}`, `"a"`} {
		if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}, "brought": `+bad+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := stateFile.Read(); err == nil {
			t.Errorf("brought %s read as a state", bad)
		}
	}
}

// A state file keeps the source of each item shared from a dock, and one from before sources shares from main.
func TestStateSources(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bay")
	data := Record{Branch: "feat/admin", Slot: 3, Modes: Modes{{"db", "share"}, {"archive", "share"}, {"infra", "share"}},
		Sources: Sources{"db": {From: "feat/api", Via: []string{"feat/megazord"}}, "archive": {From: "feat/files"},
			"infra": {Via: []string{"feat/megazord"}}}}
	if err := (StateFile{Path: path}).Write(data); err != nil {
		t.Fatal(err)
	}
	want := `{
  "branch": "feat/admin",
  "dock": 3,
  "modes": {
    "db": "share",
    "archive": "share",
    "infra": "share"
  },
  "sources": {
    "db": {
      "from": "feat/api",
      "via": ["feat/megazord"]
    },
    "archive": {
      "from": "feat/files"
    },
    "infra": {
      "via": ["feat/megazord"]
    }
  }
}
`
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("=\n%s\nwant\n%s", got, want)
	}
	read, err := StateFile{Path: path}.Read()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(read.Sources, data.Sources) {
		t.Errorf("read back %v, want %v", read.Sources, data.Sources)
	}
	cases := map[string]string{
		"no sources":     `{"branch": "a", "dock": 1, "modes": {"db": "share"}}`,
		"null sources":   `{"branch": "a", "dock": 1, "modes": {"db": "share"}, "sources": null}`,
		"an empty entry": `{"branch": "a", "dock": 1, "modes": {"db": "share"}, "sources": {"db": {}}}`,
	}
	for name, body := range cases {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if record, err := (StateFile{Path: path}).Read(); err != nil || len(record.Sources) != 0 {
			t.Errorf("%s = %v, %v: want no source", name, record, err)
		}
	}
	for _, body := range []string{`"sources": []`, `"sources": {"db": "feat/api"}`, `"sources": {"db": {"from": 1}}`,
		`"sources": {"db": {"via": "feat/x"}}`} {
		if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}, `+body+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := (StateFile{Path: path}).Read(); err == nil || !strings.Contains(err.Error(), "expected") {
			t.Errorf("%s = %v, want it refused", body, err)
		}
	}
}
