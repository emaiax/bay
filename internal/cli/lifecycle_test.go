package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/engine/enginetest"
)

// runTarget is a command that starts containers, the options it takes, and the project it starts.
type runTarget struct {
	command, project string
	options          []string
	// setup readies the repo of shop for the command and gives its argument and the worktree it starts.
	setup func(t *testing.T, main, worktree string, fake *enginetest.Fake) (arg, path string)
}

// runTargets are bay start on the worktree of shop, and bay run on a new branch, which needs an origin and a Compose
// config that reads the override.
var runTargets = []runTarget{
	{"start", "shop-feat-x", nil, func(_ *testing.T, _, worktree string, _ *enginetest.Fake) (string, string) { return "feat/x", worktree }},
	{"run", "shop-feat-y", []string{"--yes"}, func(t *testing.T, main, _ string, fake *enginetest.Fake) (string, string) {
		origin := filepath.Join(t.TempDir(), "origin.git")
		for _, args := range [][]string{{"init", "-q", "--bare", origin}, {"-C", main, "remote", "add", "origin", origin},
			{"-C", main, "push", "-q", "origin", "main"}} {
			if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		fake.Configs["shop-feat-y"] = shopConfig
		fake.Configs[""] = `{"name": "shop-feat-y", "services": {
			"web": {"ports": [{"target": 3000, "published": "13020", "protocol": "tcp"}]},
			"db": {"ports": [{"target": 5432, "published": "15452", "protocol": "tcp"}]}}}`
		return "feat/y", filepath.Join(main, ".worktrees", "shop-feat-y")
	}},
}

// bay run and bay start wait for the containers unless --no-wait, or containers.wait: false with no --wait, says
// otherwise. The flag wins over the config.
func TestRunAndStartWaitAsTheFlagThenTheConfigSay(t *testing.T) {
	cases := []struct {
		name   string
		config string
		flag   string
		up     string
	}{
		{"no key, no flag", "", "", "ComposeUp"},
		{"wait true, no flag", "containers: {wait: true}\n", "", "ComposeUp"},
		{"wait false, no flag", "containers: {wait: false}\n", "", "ComposeUpNoWait"},
		{"no key, --no-wait", "", "--no-wait", "ComposeUpNoWait"},
		{"wait true, --no-wait", "containers: {wait: true}\n", "--no-wait", "ComposeUpNoWait"},
		{"wait false, --wait", "containers: {wait: false}\n", "--wait", "ComposeUp"},
		{"wait false, --no-wait", "containers: {wait: false}\n", "--no-wait", "ComposeUpNoWait"},
		{"wait true, --skip-wait", "containers: {wait: true}\n", "--skip-wait", "ComposeUpNoWait"},
	}
	for _, target := range runTargets {
		for _, test := range cases {
			t.Run(target.command+" "+test.name, func(t *testing.T) {
				main, worktree := shop(t)
				cfg := "version: 1\nproject: shop\nbase: main\nports: {offset: step, step: 10}\n" + test.config
				if err := os.WriteFile(filepath.Join(main, ".bay.yaml"), []byte(cfg), 0o644); err != nil {
					t.Fatal(err)
				}
				fake := shopFake()
				arg, path := target.setup(t, main, worktree, fake)
				args := append([]string{target.command, arg}, target.options...)
				if test.flag != "" {
					args = append(args, test.flag)
				}
				code, _, errOut := runShop(t, main, fake, args...)
				var ups []string
				for _, call := range fake.Calls {
					if name, _, _ := strings.Cut(call, " "); strings.HasPrefix(name, "ComposeUp") {
						ups = append(ups, call)
					}
				}
				want := test.up + " " + target.project + " " + path
				if code != 0 || len(ups) != 1 || ups[0] != want {
					t.Errorf("code %d, err %q, ups %q, want [%q]", code, errOut, ups, want)
				}
			})
		}
	}
}

// containers.wait takes true or false only: a quoted "no" is a config error, which exits 2 before anything starts.
func TestStartRefusesAWaitThatIsNoBoolean(t *testing.T) {
	main, _ := shop(t)
	if err := os.WriteFile(filepath.Join(main, ".bay.yaml"), []byte("version: 1\nproject: shop\ncontainers: {wait: \"no\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := shopFake()
	code, _, errOut := runShop(t, main, fake, "start", "feat/x")
	want := struct {
		code int
		err  string
	}{2, "bay: " + filepath.Join(main, ".bay.yaml") + ": containers.wait must be true or false\n"}
	if got := (struct {
		code int
		err  string
	}{code, errOut}); got != want || len(fake.Calls) != 0 {
		t.Errorf("got %+v, calls %q; want %+v and no call", got, fake.Calls, want)
	}
}
