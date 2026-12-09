package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// completions runs bay __complete in cwd and gives the values it prints, without their descriptions and directive.
func completions(t *testing.T, cwd string, args ...string) []string {
	t.Helper()
	code, out, errOut := runShop(t, cwd, shopFake(), append([]string{"__complete"}, args...)...)
	if code != 0 {
		t.Fatalf("__complete %v = %d\n%s", args, code, errOut)
	}
	var values []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if value, _, _ := strings.Cut(line, "\t"); !strings.HasPrefix(value, ":") {
			values = append(values, value)
		}
	}
	return values
}

// A command that takes [BRANCH | DOCK] completes the branch and the dock of main and of each docked worktree.
func TestCompletesTheCheckouts(t *testing.T) {
	main, _ := shop(t)
	second := filepath.Join(main, ".worktrees", "feat-y")
	if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", second, "-b", "feat/y").CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	state := `{"branch": "feat/y", "dock": 2, "offset": 200, "modes": {}}`
	if err := os.WriteFile(filepath.Join(main, ".git", "worktrees", "feat-y", "bay"), []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	got := completions(t, main, "undock", "")
	for _, want := range []string{"main", "0", "feat/x", "1", "feat/y", "2"} {
		if !slices.Contains(got, want) {
			t.Errorf("undock completes %v, without %s", got, want)
		}
	}
	if got := completions(t, main, "undock", "feat/x", ""); len(got) != 0 {
		t.Errorf("undock after its one argument completes %v", got)
	}
}

func TestCompletesCommandsBranchesAndModes(t *testing.T) {
	main, _ := shop(t)
	cfg := "version: 1\nproject: shop\ncargo:\n  services:\n    db: {mode: share, ask: [share, fresh]}\n"
	if err := os.WriteFile(filepath.Join(main, ".bay.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := completions(t, main, "und"); !slices.Equal(got, []string{"undock"}) {
		t.Errorf("und completes %v", got)
	}
	if got := completions(t, main, "dock", ""); !slices.Contains(got, "main") || !slices.Contains(got, "feat/x") {
		t.Errorf("dock completes %v, want the branches", got)
	}
	if got := completions(t, main, "dock", "--inherit", ""); !slices.Equal(got, []string{"db=share", "db=fresh"}) {
		t.Errorf("--inherit completes %v", got)
	}
	if got := completions(t, main, "run", "--inherits", "x=y,d"); !slices.Equal(got, []string{"x=y,db=share", "x=y,db=fresh"}) {
		t.Errorf("--inherits completes %v", got)
	}
	if got := completions(t, main, "help", ""); !slices.Contains(got, "reset") {
		t.Errorf("help completes %v", got)
	}
}

// bay completion prints the script of a shell, and bay help leaves it out.
func TestCompletionScript(t *testing.T) {
	main, _ := shop(t)
	if code, out, errOut := runShop(t, main, shopFake(), "completion", "zsh"); code != 0 || !strings.HasPrefix(out, "#compdef bay") {
		t.Errorf("completion zsh = %d\n%.80s%s", code, out, errOut)
	}
	if _, out, errOut := runShop(t, main, shopFake(), "help"); strings.Contains(out+errOut, "completion") {
		t.Errorf("bay help lists completion:\n%s%s", out, errOut)
	}
}

// The line to complete reads as a command line: after --yes false the branch is still to complete, --dry_run is a flag,
// after the -- of exec the shell completes files, and each switch shows one form.
func TestCompletionReadsTheLineAsBayDoes(t *testing.T) {
	main, _ := shop(t)
	if got := completions(t, main, "dock", "--yes", "false", ""); !slices.Contains(got, "feat/x") {
		t.Errorf("dock --yes false completes %v", got)
	}
	if got := completions(t, main, "undock", "--dry_run", ""); !slices.Contains(got, "feat/x") {
		t.Errorf("undock --dry_run completes %v", got)
	}
	code, out, _ := runShop(t, main, shopFake(), "__complete", "exec", "feat/x", "--", "l")
	if code != 0 || strings.Contains(out, "feat/x") || !strings.Contains(out, ":0") {
		t.Errorf("exec after -- = %d, %q", code, out)
	}
	if got := completions(t, main, "help", "undock", ""); len(got) != 0 {
		t.Errorf("help after its command completes %v", got)
	}
	got := completions(t, main, "reset", "--")
	for _, form := range []string{"--yes", "--skip-hooks"} {
		if !slices.Contains(got, form) {
			t.Errorf("reset -- completes %v, without %s", got, form)
		}
	}
	for _, form := range []string{"--no-yes", "--skip-yes", "--hooks", "--no-hooks"} {
		if slices.Contains(got, form) {
			t.Errorf("reset -- completes %s", form)
		}
	}
	// --wait follows the config, so both of its forms complete, as the docs name them.
	for _, command := range []string{"run", "start"} {
		got := completions(t, main, command, "--")
		if !slices.Contains(got, "--wait") || !slices.Contains(got, "--no-wait") || slices.Contains(got, "--skip-wait") {
			t.Errorf("%s -- completes %v, want --wait and --no-wait without --skip-wait", command, got)
		}
	}
}

// Completion reads the line as bay runs it: a first word that is an option runs help with every word, a help flag runs
// help, and a line bay refuses, with an unknown option or a -- outside exec, completes nothing, never a file.
func TestCompletionTakesTheCommandBayRuns(t *testing.T) {
	main, _ := shop(t)
	if got := completions(t, main, "--debug", ""); !slices.Contains(got, "dock") || slices.Contains(got, "feat/x") {
		t.Errorf("--debug completes %v", got)
	}
	for _, line := range [][]string{{"--debug", "exec", "main", "--", ""}, {"--debug", "dock", "--dry_run", ""},
		{"--quiet", "undock", ""}, {"-h", ""}, {"dock", "--help", ""}, {"--bogus", ""}, {"-v", ""}, {"--", ""},
		{"undock", "--", ""}, {"help", "dock", "--dry_run", ""}, {"ls", "--yes", ""}, {"dock", "--help", "dock"},
		{"dock", "--bogus", "--ye"}} {
		code, out, _ := runShop(t, main, shopFake(), append([]string{"__complete"}, line...)...)
		if code != 0 || !strings.HasSuffix(strings.TrimSpace(out), ":4") || strings.Contains(out, "feat/x") ||
			strings.Contains(out, "dock\t") {
			t.Errorf("%v = %d, %q", line, code, out)
		}
	}
	if got := completions(t, main, "--version", ""); len(got) != 0 {
		t.Errorf("--version completes %v", got)
	}
}

// A bad shell is a usage error, and --debug on a line to complete writes no .bay.env.
func TestCompletionUsage(t *testing.T) {
	main, _ := shop(t)
	for _, args := range [][]string{{"completion"}, {"completion", "tcsh"}} {
		if code, _, errOut := runShop(t, main, shopFake(), args...); code != 2 || !strings.Contains(errOut, "completion takes one of") {
			t.Errorf("%v = %d, %q", args, code, errOut)
		}
	}
	if code, out, _ := runShop(t, main, shopFake(), "completion", "zsh", "--no-descriptions"); code != 0 || !strings.HasPrefix(out, "#compdef bay") {
		t.Errorf("completion zsh --no-descriptions = %d", code)
	}
	if _, out, _ := runShop(t, main, shopFake(), "__complete", "undock", "--", ""); !strings.HasSuffix(out, ":4\n") {
		t.Errorf("a -- out of exec completes files: %q", out)
	}
	runShop(t, main, shopFake(), "__complete", "dock", "--debug", "")
	if _, err := os.Stat(filepath.Join(main, ".bay.env")); !os.IsNotExist(err) {
		t.Errorf(".bay.env after a completion: %v", err)
	}
}
