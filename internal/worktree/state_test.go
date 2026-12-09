package worktree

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
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "bay")
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			d, err := State{Path: path}.Read()
			if tc.err != "" {
				if err == nil || !strings.HasPrefix(err.Error(), path+": ") || !strings.Contains(err.Error(), tc.err) {
					t.Errorf("err = %v, want %q", err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			offset := "nil"
			if d.Offset != nil {
				offset = itoa(*d.Offset)
			}
			var modes []string
			for _, m := range d.Modes {
				modes = append(modes, m.ID+"="+m.Mode)
			}
			if got := strings.Join([]string{d.Branch, itoa(d.Dock), offset, strings.Join(modes, ","), d.Base}, " "); got != tc.want {
				t.Errorf("= %q, want %q", got, tc.want)
			}
		})
	}
	if d, err := (State{Path: filepath.Join(t.TempDir(), "none")}).Read(); d != nil || err != nil {
		t.Errorf("missing file = %v, %v", d, err)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// The text of the state file for this data.
func TestStateWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bay")
	offset := 14738
	err := State{Path: path}.Write(StateData{Branch: "feat/x", Dock: 2, Offset: &offset,
		Modes: Modes{{"db", "share"}, {"a<b", "é"}}, Base: "abc"})
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"branch\": \"feat/x\",\n  \"dock\": 2,\n  \"offset\": 14738,\n  \"modes\": {\n    \"db\": \"share\",\n" +
		"    \"a<b\": \"é\"\n  },\n  \"base\": \"abc\"\n}\n"
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("=\n%s\nwant\n%s", got, want)
	}
	if err := (State{Path: path}).Write(StateData{Branch: "a", Dock: 1}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != "{\n  \"branch\": \"a\",\n  \"dock\": 1,\n  \"modes\": {\n  }\n}\n" {
		t.Errorf("no modes = %q", got)
	}
}

// What bay dock created goes last and reads back. A file without it reads as nil, and one with half of it is no state.
func TestStateOwns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bay")
	s := State{Path: path}
	if err := s.Write(StateData{Branch: "a", Dock: 1, Base: "abc", Owns: &Owns{Worktree: true}}); err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"branch\": \"a\",\n  \"dock\": 1,\n  \"modes\": {\n  },\n  \"base\": \"abc\",\n" +
		"  \"owns\": {\n    \"worktree\": true,\n    \"branch\": false\n  }\n}\n"
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("=\n%s\nwant\n%s", got, want)
	}
	if d, err := s.Read(); err != nil || d.Owns == nil || *d.Owns != (Owns{Worktree: true}) {
		t.Errorf("read = %+v, %v", d, err)
	}
	if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if d, err := s.Read(); err != nil || d.Owns != nil {
		t.Errorf("a file from before owns = %+v, %v", d, err)
	}
	if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}, "owns": {"worktree": true}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Read(); err == nil {
		t.Error("owns without branch read as a state")
	}
}

// A state file keeps the hash of each file the cargo copied, and one from before it has none.
func TestStateBrought(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bay")
	s := State{Path: path}
	brought := map[string]string{"b.txt": "sha256:bb", "a.txt": "sha256:aa"}
	if err := s.Write(StateData{Branch: "a", Dock: 1, Brought: brought}); err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"branch\": \"a\",\n  \"dock\": 1,\n  \"modes\": {\n  },\n" +
		"  \"brought\": {\n    \"a.txt\": \"sha256:aa\",\n    \"b.txt\": \"sha256:bb\"\n  }\n}\n"
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("=\n%s\nwant\n%s", got, want)
	}
	if d, err := s.Read(); err != nil || !maps.Equal(d.Brought, brought) {
		t.Errorf("read = %+v, %v", d, err)
	}
	if err := s.Write(StateData{Branch: "a", Dock: 1, Brought: map[string]string{}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); strings.Contains(string(got), "brought") {
		t.Errorf("an empty brought is written:\n%s", got)
	}
	if err := s.KeepBrought(brought); err != nil {
		t.Fatal(err)
	}
	if got := s.KeptBrought(); !maps.Equal(got, brought) {
		t.Errorf("kept = %v", got)
	}
	if err := s.KeepBrought(nil); err != nil {
		t.Fatal(err)
	}
	if got := s.KeptBrought(); got != nil {
		t.Errorf("kept after none = %v", got)
	}
	if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if d, err := s.Read(); err != nil || d.Brought != nil {
		t.Errorf("a file from before brought = %+v, %v", d, err)
	}
	for _, bad := range []string{`["a"]`, `{"a": 1}`, `"a"`} {
		if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}, "brought": `+bad+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Read(); err == nil {
			t.Errorf("brought %s read as a state", bad)
		}
	}
}

// A state file keeps the source of each item shared from a dock, and one from before sources shares from main.
func TestStateSources(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bay")
	data := StateData{Branch: "feat/admin", Dock: 3, Modes: Modes{{"db", "share"}, {"archive", "share"}, {"infra", "share"}},
		Sources: Sources{"db": {From: "feat/api", Via: []string{"feat/megazord"}}, "archive": {From: "feat/files"},
			"infra": {Via: []string{"feat/megazord"}}}}
	if err := (State{Path: path}).Write(data); err != nil {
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
	read, err := State{Path: path}.Read()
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
		if d, err := (State{Path: path}).Read(); err != nil || len(d.Sources) != 0 {
			t.Errorf("%s = %v, %v: want no source", name, d, err)
		}
	}
	for _, body := range []string{`"sources": []`, `"sources": {"db": "feat/api"}`, `"sources": {"db": {"from": 1}}`,
		`"sources": {"db": {"via": "feat/x"}}`} {
		if err := os.WriteFile(path, []byte(`{"branch": "a", "dock": 1, "modes": {}, `+body+`}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := (State{Path: path}).Read(); err == nil || !strings.Contains(err.Error(), "expected") {
			t.Errorf("%s = %v, want it refused", body, err)
		}
	}
}
