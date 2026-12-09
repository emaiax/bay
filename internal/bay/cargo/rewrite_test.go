package cargo

import (
	"encoding/json"
	"os"
	"regexp"
	"runtime"
	"slices"
	"syscall"
	"testing"
)

// testdata/rewrite.json holds the text render gives for each source.
func TestRenderMatchesTheGoldens(t *testing.T) {
	data, err := os.ReadFile("testdata/rewrite.json")
	if err != nil {
		t.Fatal(err)
	}
	var goldens struct {
		Cases map[string]string
		Want  map[string]struct {
			Text  string
			Swaps []string
			Error string
		}
	}
	if err := json.Unmarshal(data, &goldens); err != nil {
		t.Fatal(err)
	}
	ports := []Port{{"13000", "13030", ""}, {"5432", "5462", ""}, {"8000", "8030", ""}}
	vars := []Var{{"LOG_LEVEL", "debug"}, {"NEW_ONE", "x y"}}
	block := []Var{{"COMPOSE_PROJECT_NAME", "shop-x"}, {"BAY_HOST", "x.shop.localhost"}, {"BAY_PORT_WEB_3000", "13030"}}
	for name, source := range goldens.Cases {
		t.Run(name, func(t *testing.T) {
			want := goldens.Want[name]
			text, swaps, err := Render(source, "apps/"+name+"/.env", ports, vars, block)
			if want.Error != "" {
				if err == nil || err.Error() != want.Error {
					t.Errorf("err = %v, want %q", err, want.Error)
				}
				return
			}
			if err != nil || text != want.Text || !slices.Equal(swaps, want.Swaps) {
				t.Errorf("= %q, %q, %v\nwant %q, %q", text, swaps, err, want.Text, want.Swaps)
			}
		})
	}
}

func TestFiles(t *testing.T) {
	main := t.TempDir()
	for _, name := range []string{"a.env", ".hidden.env", "sub/b.env", "sub/deep/c.env", ".git/x.env", ".worktrees/w/d.env"} {
		if err := os.MkdirAll(main+"/"+dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(main+"/"+name, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("nowhere", main+"/broken.env"); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		want []string
		err  string
	}{
		{"*.env", []string{".hidden.env", "a.env"}, ""},
		{"**/*.env", []string{".hidden.env", "a.env", "sub/b.env", "sub/deep/c.env"}, ""},
		{"sub/{b,x}.env", []string{"sub/b.env"}, ""},
		{"a.env", []string{"a.env"}, ""},
		{"broken.env", []string{"broken.env"}, ""},
		{"none.env", nil, ""},
		{"sub", nil, "sub is a directory in main. Name its files, such as sub/**/*"},
	}
	for _, test := range cases {
		got, err := Files(main, test.name)
		if test.err != "" {
			if err == nil || err.Error() != test.err {
				t.Errorf("Files(%q) err = %v", test.name, err)
			}
			continue
		}
		if err != nil || !slices.Equal(got, test.want) {
			t.Errorf("Files(%q) = %q, %v; want %q", test.name, got, err, test.want)
		}
	}
	if err := os.WriteFile(main+"/docker-compose.override.yml", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Files(main, "*.yml"); err == nil || err.Error() != "*.yml matches docker-compose.override.yml, the Compose override that bay writes" {
		t.Errorf("override match err = %v", err)
	}
}

func dir(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[:i]
		}
	}
	return "."
}

func TestPlacement(t *testing.T) {
	cases := []struct {
		mode          string
		there, target bool
		verb, reason  string
	}{
		{"share", true, true, "keep", "already in the worktree"},
		{"copy", false, false, "skip", "a broken symlink in main"},
		{"share", false, false, "share", ""},
		{"copy", false, true, "copy", ""},
	}
	for _, test := range cases {
		if verb, reason := Placement(test.mode, test.there, test.target); verb != test.verb || reason != test.reason {
			t.Errorf("Placement(%s, %v, %v) = %s, %s", test.mode, test.there, test.target, verb, reason)
		}
	}
}

func TestShell(t *testing.T) {
	shell := Shell{Env: []string{"PATH=/usr/bin:/bin", "BAY_PORT_APP_4000=14000"}, Dir: t.TempDir()}
	if got, err := shell.Expand(t.Context(), `$((BAY_PORT_APP_4000 + 1)) "q" \x`); err != nil || got != `14001 "q" \x` {
		t.Errorf("Expand = %q, %v", got, err)
	}
	err := shell.Run(t.Context(), "db before fresh", []string{"true", "exit 3", "touch never"})
	if err == nil || !regexpMatch(`^db before fresh failed with pid \d+ exit 3: exit 3$`, err.Error()) {
		t.Errorf("Run = %v", err)
	}
	if _, err := os.Stat(shell.Dir + "/never"); err == nil {
		t.Error("a command ran after the one that failed")
	}
}

func regexpMatch(pattern, text string) bool { return regexp.MustCompile(pattern).MatchString(text) }

// A no-break space is no blank, so the line is no blank line.
func TestRenderRefusesALineOfUnicodeSpace(t *testing.T) {
	if _, _, err := Render("A=1\n \n", ".env", nil, nil, nil); err == nil {
		t.Error("a line of U+00A0 passed as blank")
	}
	if _, _, err := Render("A=1\n \x00\v\n\x00# c\n\vB=2\n", ".env", nil, nil, nil); err != nil {
		t.Errorf("a line of ASCII space and NUL: %v", err)
	}
}

func TestFilesCleansTheName(t *testing.T) {
	main := t.TempDir()
	if err := os.MkdirAll(main+"/config", 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main+"/config/a.env", nil, 0o666); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"./config/*.env", "config//*.env", "config/../config/*.env"} {
		if got, err := Files(main, name); err != nil || !slices.Equal(got, []string{"config/a.env"}) {
			t.Errorf("Files(%q) = %q, %v", name, got, err)
		}
	}
}

// The names of signals, with none for SIGSTKFLT of Linux.
func TestSignalName(t *testing.T) {
	if got := signalName(syscall.SIGKILL) + " " + signalName(syscall.SIGWINCH); got != "KILL WINCH" {
		t.Errorf("signalName = %q", got)
	}
	if runtime.GOOS == "linux" && signalName(syscall.Signal(16)) != "STKFLT" {
		t.Errorf("signalName(16) = %q, want STKFLT", signalName(syscall.Signal(16)))
	}
	if got := signalName(syscall.Signal(200)); got != "" {
		t.Errorf("signalName(200) = %q, want none", got)
	}
}

// The status of a process killed by a signal: pid N SIGKILL (signal 9).
func TestShellStatusOfASignal(t *testing.T) {
	shell := Shell{Env: []string{"PATH=/usr/bin:/bin"}, Dir: t.TempDir()}
	err := shell.Run(t.Context(), "db after copy", []string{"kill -9 $$"})
	if err == nil || !regexpMatch(`^db after copy failed with pid \d+ SIGKILL \(signal 9\): kill -9 \$\$$`, err.Error()) {
		t.Errorf("Run = %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	if err := shell.Run(t.Context(), "x", []string{"true"}); err == nil || err.Error() != "bash not found in PATH" {
		t.Errorf("Run without bash = %v", err)
	}
}

// A port with a host moves localhost to that host in an http or websocket URL only: any other URL, a bare host:port
// and any other host keep theirs.
func TestRenderMovesTheHostOfAWebURL(t *testing.T) {
	ports := []Port{{"8080", "19915", "x.orbit.localhost"}, {"5432", "15462", "x.orbit.localhost"}, {"9000", "19000", ""}}
	cases := []struct{ in, out, swap string }{
		{"A=http://localhost:8080/login", "A=http://x.orbit.localhost:19915/login", "localhost:8080 -> x.orbit.localhost:19915"},
		{"A=HTTPS://u:p@localhost:8080", "A=HTTPS://u:p@x.orbit.localhost:19915", "localhost:8080 -> x.orbit.localhost:19915"},
		{"A=ws://localhost:8080", "A=ws://x.orbit.localhost:19915", "localhost:8080 -> x.orbit.localhost:19915"},
		{"A=postgres://localhost:5432/db", "A=postgres://localhost:15462/db", "localhost:5432 -> localhost:15462"},
		{"A=localhost:8080", "A=localhost:19915", "localhost:8080 -> localhost:19915"},
		{"A=http://127.0.0.1:8080", "A=http://127.0.0.1:19915", "127.0.0.1:8080 -> 127.0.0.1:19915"},
		{"A=http://localhost:9000", "A=http://localhost:19000", "localhost:9000 -> localhost:19000"},
		{"A=http://localhost:7000", "A=http://localhost:7000", ""},
		{"A=http://a.example?n=me@localhost:8080", "A=http://a.example?n=me@localhost:19915", "localhost:8080 -> localhost:19915"},
	}
	for _, test := range cases {
		text, swaps, err := Render(test.in+"\n", ".env", ports, nil, nil)
		var want []string
		if test.swap != "" {
			want = []string{test.swap}
		}
		if err != nil || text != test.out+"\n# bay:begin\n# bay:end\n" || !slices.Equal(swaps, want) {
			t.Errorf("Render(%q) = %q, %q, %v", test.in, text, swaps, err)
		}
	}
}

// A swap a file makes several times is listed once, in the order it first came, with how many times it came.
func TestRenderListsEachSwapOnce(t *testing.T) {
	ports := []Port{{"3000", "15913", ""}, {"4000", "15914", ""}}
	input := "A=localhost:3000\nB=localhost:4000\nC=localhost:3000/x\nD=localhost:3000\n"
	_, swaps, err := Render(input, ".env", ports, nil, nil)
	want := []string{"localhost:3000 -> localhost:15913 ×3", "localhost:4000 -> localhost:15914"}
	if err != nil || !slices.Equal(swaps, want) {
		t.Errorf("swaps = %q, %v, want %q", swaps, err, want)
	}
}
