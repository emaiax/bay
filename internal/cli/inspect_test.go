package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine/enginetest"
)

const shopConfig = `{"name": "shop", "services": {
	"web": {"ports": [{"target": 3000, "published": "13000", "protocol": "tcp"}]},
	"db": {"ports": [{"target": 5432, "published": "15432", "protocol": "tcp"}]}}}`

// shop is a repo with a .bay.yaml, a compose file and the worktree feat/x of bay at dock 1, offset 100.
func shop(t *testing.T) (main, worktree string) {
	t.Helper()
	dir := t.TempDir()
	main, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(main, ".bay.yaml"), "version: 1\nproject: shop\n")
	write(filepath.Join(main, "docker-compose.yml"), "services: {}\n")
	worktree = filepath.Join(main, ".worktrees", "feat-x")
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "."}, {"commit", "-q", "-m", "first"},
		{"worktree", "add", "-q", worktree, "-b", "feat/x"}} {
		cmd := exec.Command("git", append([]string{"-C", main, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write(filepath.Join(main, ".git", "worktrees", "feat-x", "bay"), `{"branch": "feat/x", "dock": 1, "offset": 100, "modes": {}}`)
	return main, worktree
}

func runShop(t *testing.T, cwd string, fake *enginetest.Fake, args ...string) (int, string, string) {
	t.Helper()
	cliDeps, out, errOut := deps(t)
	cliDeps.Cwd, cliDeps.Engine = cwd, fake
	cliDeps.Env["HOME"] = cliDeps.Home
	code := Run(t.Context(), args, cliDeps)
	return code, out.String(), errOut.String()
}

func shopFake() *enginetest.Fake {
	return &enginetest.Fake{
		Configs: map[string]string{"shop": shopConfig, "shop-feat-x": shopConfig},
		Projects: map[string][]enginetest.Container{"shop-feat-x": {
			{Name: "shop-feat-x-web-1", Service: "web", State: "running", Status: "Up 2 minutes"},
			{Name: "shop-feat-x-db-1", Service: "db", State: "exited", Status: "Exited (137) 1 minute ago", OOM: true}}},
	}
}

func TestEnvOfAWorktree(t *testing.T) {
	_, worktree := shop(t)
	code, out, errOut := runShop(t, worktree, shopFake(), "env")
	want := []string{"BAY_NAME=feat-x", "BAY_DOCK=1", "BAY_PROJECT=shop-feat-x", "COMPOSE_PROJECT_NAME=shop-feat-x",
		"BAY_HOST=feat-x.shop.localhost", "BAY_PORT_WEB_3000=13100", "BAY_PORT_DB_5432=15532"}
	for _, line := range want {
		if !strings.Contains(out, line+"\n") {
			t.Errorf("env lacks %s:\n%s", line, out)
		}
	}
	if code != 0 || errOut != "" {
		t.Errorf("code %d, err %q", code, errOut)
	}
}

func TestEnvExportUnsetsStaleVariables(t *testing.T) {
	main, _ := shop(t)
	cliDeps, out, _ := deps(t)
	cliDeps.Cwd, cliDeps.Engine = main, shopFake()
	cliDeps.Env["BAY_NAME"] = "old"
	if code := Run(t.Context(), []string{"env", "feat/x", "--export"}, cliDeps); code != 0 {
		t.Fatalf("code %d", code)
	}
	if text := out.String(); !strings.HasPrefix(text, "export BAY_NAME=feat-x ") || strings.Count(text, "\n") != 1 {
		t.Errorf("export = %q", text)
	}
	cliDeps.Cwd = main
	out.Reset()
	if code := Run(t.Context(), []string{"env", "main", "--export"}, cliDeps); code != 0 || !strings.HasPrefix(out.String(), "unset BAY_NAME; export BAY_DOCK=0 ") {
		t.Errorf("export of main = %d, %q", code, out)
	}
}

func TestPrintURLs(t *testing.T) {
	main, _ := shop(t)
	code, out, _ := runShop(t, main, shopFake(), "print-urls", "feat/x")
	want := "dock: feat/x, host: feat-x.shop.localhost\n\n  web  :3000   http://feat-x.shop.localhost:13100\n" +
		"  db   :5432   http://feat-x.shop.localhost:15532\n"
	if code != 0 || out != want {
		t.Errorf("code %d, out %q, want %q", code, out, want)
	}
	fake := shopFake()
	fake.Configs["shop-feat-x"] = `{"services": {"web": {}}}`
	if code, out, errOut := runShop(t, main, fake, "print-urls", "feat/x"); code != 0 || out != "shop-feat-x publishes no TCP port\n" || errOut != "" {
		t.Errorf("no ports = %d, %q, %q", code, out, errOut)
	}
}

func TestPs(t *testing.T) {
	_, worktree := shop(t)
	code, out, _ := runShop(t, worktree, shopFake(), "ps")
	for _, cell := range []string{"web", "running", "Up 2 minutes", "db", "Exited (137) 1 minute ago"} {
		if !strings.Contains(out, cell) {
			t.Errorf("ps lacks %q:\n%s", cell, out)
		}
	}
	if code != 0 {
		t.Errorf("code %d", code)
	}
	if code, out, _ := runShop(t, worktree, shopFake(), "ps", "main"); code != 0 || out != "shop has no container\n" {
		t.Errorf("ps of main with no container = %d, %q", code, out)
	}
}

func TestLs(t *testing.T) {
	main, worktree := shop(t)
	code, out, errOut := runShop(t, main, shopFake(), "ls")
	if code != 0 || !strings.Contains(out, "feat/x") || !strings.Contains(out, "main") {
		t.Errorf("code %d, out\n%s\nerr %s", code, out, errOut)
	}
	if code, out, _ := runShop(t, main, shopFake(), "ls", "--path"); code != 0 || !strings.Contains(out, ".worktrees/feat-x") {
		t.Errorf("ls --path = %d\n%s", code, out)
	}
	// From a folder inside the worktree, its row is the one with *, and every other row starts with two spaces.
	sub := filepath.Join(worktree, "app")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runShop(t, sub, shopFake(), "ls")
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if code != 0 || len(lines) != 3 || !strings.HasPrefix(lines[0], "  DOCK") || !strings.HasPrefix(lines[1], "  main") ||
		!strings.HasPrefix(lines[2], "* 1 ") {
		t.Errorf("ls from the worktree = %d\n%s", code, out)
	}
	// From main, only the row of main has *.
	if code, out, _ := runShop(t, main, shopFake(), "ls"); code != 0 || strings.Count(out, "* ") != 1 {
		t.Errorf("ls from main marks one row = %d\n%s", code, out)
	}
	// A docked worktree on a detached HEAD keeps the branch bay docked it for, which the commands take.
	if out, err := exec.Command("git", "-C", worktree, "checkout", "-q", "--detach").CombinedOutput(); err != nil {
		t.Fatalf("checkout --detach: %v\n%s", err, out)
	}
	if code, out, _ := runShop(t, main, shopFake(), "ls"); code != 0 || !strings.Contains(out, "1       feat/x (detached ") {
		t.Errorf("ls of a docked worktree on a detached HEAD = %d\n%s", code, out)
	}
}

// bay ls leaves out a worktree bay has no state file for, and --all lists it after the docked ones.
func TestLsUndocked(t *testing.T) {
	main, _ := shop(t)
	for _, args := range [][]string{{"worktree", "add", "-q", filepath.Join(main, ".worktrees", "plain"), "-b", "feat/plain"},
		{"worktree", "add", "-q", "--detach", filepath.Join(main, ".worktrees", "loose")}} {
		if out, err := exec.Command("git", append([]string{"-C", main}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	head, err := exec.Command("git", "-C", main, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	// The row of main starts with *, since bay runs from main. A detached worktree shows its commit and its folder, after
	// the ones with a branch.
	code, out, errOut := runShop(t, main, shopFake(), "ls", "--all", "--path", "--modes")
	want := []string{
		"DOCK    BRANCH        HOST                     CONTAINERS    MODES    PATH",
		"* main    main (main)   shop.localhost           0/0                        " + main,
		"1       feat/x        feat-x.shop.localhost    1/2                        " + filepath.Join(main, ".worktrees", "feat-x"),
		"-       feat/plain    -                        -             -        " + filepath.Join(main, ".worktrees", "plain"),
		"-     (detached " + string(head[:7]) + ") loose  -  -  -  " + filepath.Join(main, ".worktrees", "loose"),
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if code != 0 || len(lines) != len(want) || errOut != "" {
		t.Fatalf("code %d, out\n%s\nerr %s", code, out, errOut)
	}
	for i, wanted := range want {
		if strings.Join(strings.Fields(lines[i]), " ") != strings.Join(strings.Fields(wanted), " ") {
			t.Errorf("line %d = %q, want %q", i, lines[i], wanted)
		}
	}
	if code, out, _ := runShop(t, main, shopFake(), "ls"); code != 0 || strings.Contains(out, "feat/plain") ||
		strings.Contains(out, "(detached") || !strings.Contains(out, "feat/x") {
		t.Errorf("ls = %d\n%s", code, out)
	}
	fake := shopFake()
	fake.Projects["shop-feat-plain"] = []enginetest.Container{enginetest.Running("shop-feat-plain-web-1", "web")}
	if code, _, errOut := runShop(t, main, fake, "ls"); code != 0 ||
		errOut != "bay: feat/plain runs shop-feat-plain but has no state file. Run bay dock feat/plain to adopt it, or docker compose -p shop-feat-plain down -v to remove it\n" {
		t.Errorf("ls with an orphan project = %d, err %q", code, errOut)
	}
	// The branch feat-x of git maps to shop-feat-x, which the docked feat/x owns: no warning.
	for _, args := range [][]string{{"worktree", "add", "-q", filepath.Join(main, ".worktrees", "fx"), "-b", "feat-x"}} {
		if out, err := exec.Command("git", append([]string{"-C", main}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if code, _, errOut := runShop(t, main, shopFake(), "ls"); code != 0 || errOut != "" {
		t.Errorf("ls with a project of a docked worktree = %d, err %q", code, errOut)
	}
}

func TestOutsideARepo(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := runShop(t, dir, shopFake(), "ls")
	if code != 1 || !strings.HasSuffix(errOut, "is not inside a git repo\n") {
		t.Errorf("code %d, err %q", code, errOut)
	}
}

// A dock number reaches the worktree on that dock, and one that is also a branch of a worktree exits 2, undock
// --worktree included, which looks up the worktrees a bay undock released first.
func TestSlotNumber(t *testing.T) {
	main, _ := shop(t)
	if code, out, errOut := runShop(t, main, shopFake(), "env", "1"); code != 0 || !strings.Contains(out, "BAY_NAME=feat-x\n") {
		t.Errorf("env 1 = %d\n%s%s", code, out, errOut)
	}
	if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", filepath.Join(main, ".worktrees", "one"), "-b", "1").CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	want := "bay: 1 is a dock number and also a branch. Run the command from inside its worktree, with no argument\n"
	for _, args := range [][]string{{"env", "1"}, {"undock", "1", "--worktree", "--dry-run"}} {
		if code, _, errOut := runShop(t, main, shopFake(), args...); code != 2 || errOut != want {
			t.Errorf("%v = %d, err %q", args, code, errOut)
		}
	}
}

// shopSharing is shop with db in the cargo, feat/x sharing db from feat/api, which runs it, and feat/m sharing it from
// main.
func shopSharing(t *testing.T) (main string, fake *enginetest.Fake) {
	t.Helper()
	main, _ = shop(t)
	if err := os.WriteFile(filepath.Join(main, ".bay.yaml"), []byte("version: 1\nproject: shop\ncargo:\n  services:\n"+
		"    db: {name: db, mode: share}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, worktree := range []struct{ branch, name, state string }{
		{"feat/api", "feat-api", `{"branch": "feat/api", "dock": 2, "offset": 200, "modes": {"db": "fresh"}}`},
		{"feat/m", "feat-m", `{"branch": "feat/m", "dock": 3, "offset": 300, "modes": {"db": "share"}}`},
	} {
		if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", filepath.Join(main, ".worktrees", worktree.name), "-b",
			worktree.branch).CombinedOutput(); err != nil {
			t.Fatalf("worktree add: %v\n%s", err, out)
		}
		if err := os.WriteFile(filepath.Join(main, ".git", "worktrees", worktree.name, "bay"), []byte(worktree.state), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(main, ".git", "worktrees", "feat-x", "bay"), []byte(`{"branch": "feat/x", "dock": 1,
		"offset": 100, "modes": {"db": "share"}, "sources": {"db": {"from": "feat/api", "via": ["feat/m"]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	fake = shopFake()
	fake.Projects["shop"] = []enginetest.Container{{Name: "shop-db-1", Service: "db", State: "running", Status: "Up 1 hour"}}
	fake.Projects["shop-feat-api"] = []enginetest.Container{
		{Name: "shop-feat-api-db-1", Service: "db", State: "running", Status: "Up 5 minutes"}}
	return main, fake
}

// bay ls shows the sources once a dock shares from another: the item, the dock of its source and the docks its chain
// went through, and how many docks share from a source. With no source, the columns are not there.
func TestLsShowsTheSources(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T) (string, *enginetest.Fake)
		want  []string
	}{
		{"a dock shares from another", shopSharing, []string{
			"DOCK BRANCH HOST CONTAINERS SHARES FROM SHARED BY",
			"* main main (main) shop.localhost 1/1 - -",
			"1 feat/x feat-x.shop.localhost 1/2 db ← 2 via 3 -",
			"2 feat/api feat-api.shop.localhost 1/1 - 1 dock",
			"3 feat/m feat-m.shop.localhost 0/0 - -",
		}},
		{"no source", func(t *testing.T) (string, *enginetest.Fake) { main, _ := shop(t); return main, shopFake() }, nil},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			main, fake := test.setup(t)
			code, out, errOut := runShop(t, main, fake, "ls")
			if code != 0 || errOut != "" {
				t.Fatalf("code %d, out\n%s\nerr %s", code, out, errOut)
			}
			if test.want == nil {
				if strings.Contains(out, "SHARES FROM") {
					t.Errorf("ls with no source has the columns of sources:\n%s", out)
				}
				return
			}
			lines := strings.Split(strings.TrimSpace(out), "\n")
			if len(lines) != len(test.want) {
				t.Fatalf("out\n%s", out)
			}
			for i, wanted := range test.want {
				if got := strings.Join(strings.Fields(lines[i]), " "); got != wanted {
					t.Errorf("line %d = %q, want %q", i, got, wanted)
				}
			}
		})
	}
}

// bay ps --share lists the containers of an item shared from a dock in the project of that dock, and of one shared from
// main in the project of main. A source that no longer runs the item gets a warning and no row.
func TestPsShareListsTheSourceDock(t *testing.T) {
	cases := []struct {
		name, branch, apiState string
		want                   []string
		warn                   string
	}{
		{"from a dock", "feat/x", "", []string{"db shop-feat-api"}, ""},
		{"from main", "feat/m", "", []string{"db shop"}, ""},
		{"from a dock that no longer runs it fresh", "feat/x", `{"branch": "feat/api", "dock": 2, "offset": 200,
			"modes": {"db": "share"}}`, nil,
			"db shares from feat/api, which no longer runs it fresh. Run bay reset with another source for db"},
		{"from a dock no longer docked", "feat/x", "-", nil,
			"db shares from feat/api, which is no longer docked. Run bay reset with another source for db"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			main, fake := shopSharing(t)
			if test.apiState == "-" {
				if err := os.Remove(filepath.Join(main, ".git", "worktrees", "feat-api", "bay")); err != nil {
					t.Fatal(err)
				}
			} else if test.apiState != "" {
				if err := os.WriteFile(filepath.Join(main, ".git", "worktrees", "feat-api", "bay"), []byte(test.apiState),
					0o644); err != nil {
					t.Fatal(err)
				}
			}
			code, out, errOut := runShop(t, main, fake, "ps", test.branch, "--share")
			if code != 0 {
				t.Fatalf("ps %s --share = %d\n%s%s", test.branch, code, out, errOut)
			}
			var rows []string
			for _, line := range strings.Split(strings.TrimSpace(out), "\n")[1:] {
				if fields := strings.Fields(line); !strings.HasSuffix(fields[1], strings.ReplaceAll(test.branch, "/", "-")) {
					rows = append(rows, fields[0]+" "+fields[1])
				}
			}
			if !slices.Equal(rows, test.want) || !strings.Contains(errOut, test.warn) || (test.warn == "" && errOut != "") {
				t.Errorf("shares %v, want %v\nstderr %q, want %q", rows, test.want, errOut, test.warn)
			}
		})
	}
}

// A state file with a dock past the last, and an offset that moves a port of main past 65535, end bay env <branch> and
// bay print-urls <branch> with exit 1 and a message that names the file or the port.
func TestEnvRefusesPortsOffTheHost(t *testing.T) {
	cases := []struct{ name, state, want string }{
		{"a slot past the last dock", `{"branch": "feat/x", "slot": 922337203685477580, "modes": {}}`, "feat-x/bay: "},
		{"an offset that moves a port past 65535", `{"branch": "feat/x", "dock": 1, "offset": 60000, "modes": {}}`,
			"web publishes 3000 on 73000, outside 1 to 65535"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			main, worktree := shop(t)
			if err := os.WriteFile(filepath.Join(main, ".git", "worktrees", "feat-x", "bay"), []byte(test.state), 0o644); err != nil {
				t.Fatal(err)
			}
			for _, command := range []string{"env", "print-urls"} {
				code, out, errOut := runShop(t, worktree, shopFake(), command, "feat/x")
				if code != 1 || !strings.Contains(errOut, test.want) || out != "" {
					t.Errorf("%s: code %d, out %q, err %q, want %s", command, code, out, errOut, test.want)
				}
			}
		})
	}
}

// bay inspect prints what the state file of a worktree holds and what bay derives from it, --json the file itself.
// Main and a worktree with no state file have nothing to inspect.
func TestInspect(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T) string
		args  []string
		code  int
		want  []string
		err   string
	}{
		{"a worktree", func(t *testing.T) string { main, _ := shop(t); return main }, []string{"feat/x"}, 0, []string{
			"branch feat/x", "dock 1", "offset 100", "project shop-feat-x", "host feat-x.shop.localhost",
			"path ~/.worktrees/feat-x", "base -", "state ~/.git/worktrees/feat-x/bay"}, ""},
		{"a share from a dock", func(t *testing.T) string { main, _ := shopSharing(t); return main }, []string{"1"}, 0,
			[]string{"branch feat/x", "dock 1", "offset 100", "project shop-feat-x", "host feat-x.shop.localhost",
				"path ~/.worktrees/feat-x", "base -", "state ~/.git/worktrees/feat-x/bay", "",
				"ITEM MODE FROM", "db share feat/api via feat/m"}, ""},
		{"a state file from before offsets", func(t *testing.T) string {
			main, _ := shop(t)
			writeState(t, main, `{"branch": "feat/x", "slot": 1, "modes": {"web": "fresh", "db": "share"}, "base": "abc1234"}`)
			return main
		}, []string{"feat/x"}, 0, []string{"branch feat/x", "dock 1", "offset none, the ports follow the dock",
			"project shop-feat-x", "host feat-x.shop.localhost", "path ~/.worktrees/feat-x", "base abc1234",
			"state ~/.git/worktrees/feat-x/bay", "", "ITEM MODE FROM", "web fresh", "db share main"}, ""},
		{"json", func(t *testing.T) string { main, _ := shop(t); return main }, []string{"feat/x", "--json"}, 0,
			[]string{`{"branch": "feat/x", "dock": 1, "offset": 100, "modes": {}}`}, ""},
		{"a share from main through a dock", func(t *testing.T) string {
			main, _ := shop(t)
			writeState(t, main, `{"branch": "feat/x", "dock": 1, "offset": 100, "modes": {"db": "share"}, "sources": {"db": {"via": ["feat/m"]}}}`)
			return main
		}, []string{"feat/x"}, 0, []string{"branch feat/x", "dock 1", "offset 100", "project shop-feat-x",
			"host feat-x.shop.localhost", "path ~/.worktrees/feat-x", "base -", "state ~/.git/worktrees/feat-x/bay", "",
			"ITEM MODE FROM", "db share main via feat/m"}, ""},
		{"main", func(t *testing.T) string { main, _ := shop(t); return main }, []string{"main"}, 0, []string{
			"branch main", "dock 0 (main)", "offset none", "project shop", "host shop.localhost", "path ~", "base -",
			"state -"}, ""},
		{"main by its dock, with docks that share from it", func(t *testing.T) string {
			main, _ := shop(t)
			writeState(t, main, `{"branch": "feat/x", "dock": 1, "offset": 100, "modes": {"db": "share", "web": "fresh"}}`)
			return main
		}, []string{"0"}, 0, []string{"branch main", "dock 0 (main)", "offset none", "project shop", "host shop.localhost",
			"path ~", "base -", "state -", "", "ITEM SHARED WITH", "db feat/x"}, ""},
		{"main with a dock that shares through another", func(t *testing.T) string {
			main, _ := shop(t)
			writeState(t, main, `{"branch": "feat/x", "dock": 1, "offset": 100, "modes": {"db": "share", "web": "share"}, `+
				`"sources": {"db": {"via": ["feat/m"]}, "web": {"from": "feat/m"}}}`)
			return main
		}, []string{"main"}, 0, []string{"branch main", "dock 0 (main)", "offset none", "project shop", "host shop.localhost",
			"path ~", "base -", "state -"}, ""},
		{"no state file", func(t *testing.T) string {
			main, _ := shop(t)
			if err := os.Remove(filepath.Join(main, ".git", "worktrees", "feat-x", "bay")); err != nil {
				t.Fatal(err)
			}
			return main
		}, nil, 1, nil, "bay: feat/x has no state file. Run bay dock feat/x to dock it\n"},
		{"no state file, by branch", func(t *testing.T) string {
			main, _ := shop(t)
			if err := os.Remove(filepath.Join(main, ".git", "worktrees", "feat-x", "bay")); err != nil {
				t.Fatal(err)
			}
			return main
		}, []string{"feat/x"}, 1, nil, "bay: feat/x has no state file. Run bay dock feat/x to dock it\n"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			main := test.setup(t)
			cwd := main
			if test.args == nil {
				cwd = filepath.Join(main, ".worktrees", "feat-x")
			}
			cliDeps, out, errOut := deps(t)
			cliDeps.Cwd, cliDeps.Engine, cliDeps.Env["HOME"] = cwd, shopFake(), main
			code := Run(t.Context(), append([]string{"inspect"}, test.args...), cliDeps)
			if code != test.code {
				t.Fatalf("code %d, out %q, err %q", code, out, errOut)
			}
			if test.want == nil {
				if out.Len() != 0 || errOut.String() != test.err {
					t.Errorf("out %q, err %q", out, errOut)
				}
				return
			}
			lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
			if len(lines) != len(test.want) {
				t.Fatalf("out\n%s", out)
			}
			for i, wanted := range test.want {
				if got := strings.Join(strings.Fields(lines[i]), " "); got != wanted {
					t.Errorf("line %d = %q, want %q", i, got, wanted)
				}
			}
		})
	}
}

// bay inspect main --json builds the object of main, since no state file holds it.
func TestInspectMainJSON(t *testing.T) {
	main, _ := shop(t)
	writeState(t, main, `{"branch": "feat/x", "dock": 1, "offset": 100, "modes": {"db": "share"}}`)
	cliDeps, out, errOut := deps(t)
	cliDeps.Cwd, cliDeps.Engine, cliDeps.Env["HOME"] = main, shopFake(), main
	if code := Run(t.Context(), []string{"inspect", "main", "--json"}, cliDeps); code != 0 {
		t.Fatalf("code %d, err %q", code, errOut)
	}
	want := "{\n  \"branch\": \"main\",\n  \"dock\": 0,\n  \"project\": \"shop\",\n  \"host\": \"shop.localhost\",\n" +
		"  \"path\": \"" + main + "\",\n  \"shared\": {\n    \"db\": [\n      \"feat/x\"\n    ]\n  }\n}\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

func writeState(t *testing.T, main, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(main, ".git", "worktrees", "feat-x", "bay"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// On a terminal print-urls paints the branch and the host strong, each :port gray, and each URL blue. Off one,
// TestPrintURLs reads the same bytes as before.
func TestURLLines(t *testing.T) {
	ink := func(color, text string) string { return color + text + reset }
	links := []bay.Link{{Service: "web", Target: 3000, URL: "http://feat-x.shop.localhost:13100"},
		{Service: "web", Target: 3001, URL: "http://feat-x.shop.localhost:13101"}}
	cases := []struct {
		name, branch string
		main         bool
		ink          paint
		want         []string
	}{
		{"color", "feat/x", false, ink, []string{
			gray + "dock: " + reset + bold + "feat/x" + reset + gray + ", host: " + reset + bold + "feat-x.shop.localhost" + reset,
			"",
			"  web  " + gray + ":3000" + reset + "   " + blue + "http://feat-x.shop.localhost:13100" + reset,
			"       " + gray + ":3001" + reset + "   " + blue + "http://feat-x.shop.localhost:13101" + reset,
		}},
		{"main in color", "develop", true, ink, []string{
			gray + "dock: " + reset + bold + "develop (main)" + reset + gray + ", host: " + reset + bold + "feat-x.shop.localhost" + reset,
			"",
			"  web  " + gray + ":3000" + reset + "   " + blue + "http://feat-x.shop.localhost:13100" + reset,
			"       " + gray + ":3001" + reset + "   " + blue + "http://feat-x.shop.localhost:13101" + reset,
		}},
		{"plain", "develop", true, plain, []string{"dock: develop (main), host: feat-x.shop.localhost", "",
			"  web  :3000   http://feat-x.shop.localhost:13100", "       :3001   http://feat-x.shop.localhost:13101"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := urlLines(test.branch, test.main, "feat-x.shop.localhost", links, test.ink)
			if !slices.Equal(got, test.want) {
				t.Errorf("got\n%q\nwant\n%q", got, test.want)
			}
		})
	}
}

// On a terminal bay env paints each KEY blue.
func TestEnvLinesInColor(t *testing.T) {
	ink := func(color, text string) string { return color + text + reset }
	if got := envLines(bay.Vars{{Name: "BAY_DOCK", Value: "1"}}, ink); got != blue+"BAY_DOCK"+reset+"=1\n" {
		t.Errorf("env %q", got)
	}
}
