package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/git"
)

// shopWithUndocked is shop with a second worktree, feat/y, that has no state file.
func shopWithUndocked(t *testing.T) (main, docked, undocked string) {
	t.Helper()
	main, docked = shop(t)
	undocked = filepath.Join(main, ".worktrees", "feat-y")
	if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", undocked, "-b", "feat/y").CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	return main, docked, undocked
}

func TestSwitchPrintsThePathOfAWorktree(t *testing.T) {
	main, docked, undocked := shopWithUndocked(t)
	type result struct {
		code     int
		out, err string
	}
	cases := []struct {
		name string
		args []string
		want result
	}{
		{"a branch", []string{"switch", "feat/x"}, result{0, docked + "\n", ""}},
		{"a dock", []string{"switch", "1"}, result{0, docked + "\n", ""}},
		{"main as dock 0", []string{"switch", "0"}, result{0, main + "\n", ""}},
		{"an undocked branch", []string{"switch", "feat/y"}, result{0, undocked + "\n", ""}},
		{"--all with a branch", []string{"switch", "--all", "feat/x"}, result{0, docked + "\n", ""}},
		{"no argument and no terminal", []string{"switch"},
			result{2, "", "bay: bay switch needs a branch or a dock when stdin is not a terminal\n"}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			code, out, errOut := runShop(t, main, shopFake(), test.args...)
			if got := (result{code, out, errOut}); got != test.want {
				t.Errorf("bay %v = %+v, want %+v", test.args, got, test.want)
			}
		})
	}
	if code, out, _ := runShop(t, main, shopFake(), "switch", "nope"); code != 1 || out != "" {
		t.Errorf("switch nope = %d, %q: want 1 and nothing on stdout", code, out)
	}
}

// The menu lists main and the docked worktrees, and with --all the undocked ones after them, as bay ls sorts them.
func TestSwitchChoices(t *testing.T) {
	main, docked, undocked := shopWithUndocked(t)
	repo := bay.Repo{Repo: git.Repo{MainPath: main}}
	home := main
	cases := []struct {
		name  string
		all   bool
		paths []string
	}{
		{"docked only", false, []string{main, docked}},
		{"every worktree", true, []string{main, docked, undocked}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			labels, paths, err := switchChoices(t.Context(), repo, test.all, &home)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(paths, test.paths) {
				t.Errorf("paths %v, want %v", paths, test.paths)
			}
			if len(labels) != len(paths) || !strings.HasPrefix(labels[0], "main    main (main)    ~") {
				t.Errorf("labels %q", labels)
			}
		})
	}
	labels, _, err := switchChoices(t.Context(), repo, true, &home)
	if err != nil {
		t.Fatal(err)
	}
	if want := "-       feat/y         ~/.worktrees/feat-y"; labels[2] != want {
		t.Errorf("undocked label %q, want %q", labels[2], want)
	}
}

func TestShellInit(t *testing.T) {
	main, _ := shop(t)
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errOut := runShop(t, main, shopFake(), "shell-init", shell)
		if code != 0 || !strings.Contains(out, "command bay") || errOut != "" {
			t.Errorf("shell-init %s = %d\n%s%s", shell, code, out, errOut)
		}
	}
	want := struct {
		code int
		err  string
	}{2, "bay: shell-init takes one of bash, zsh, fish\n"}
	if code, _, errOut := runShop(t, main, shopFake(), "shell-init", "tcsh"); code != want.code || errOut != want.err {
		t.Errorf("shell-init tcsh = %d %q, want %+v", code, errOut, want)
	}
	if _, out, _ := runShop(t, main, shopFake(), "help"); strings.Contains(out, "shell-init") || !strings.Contains(out, "bay switch") {
		t.Errorf("bay help should list switch and not shell-init:\n%s", out)
	}
}

// The function of each shell changes to the path a fake bay prints for switch, stays put when it fails, and passes
// every other command through.
func TestShellInitFunctionChangesDirectory(t *testing.T) {
	main, _ := shop(t)
	dir := t.TempDir()
	target, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fake := "#!/bin/sh\ncase \"$1 $2\" in\n  'switch 1') echo " + target + " ;;\n  'switch nope') echo 'bay: no' >&2; exit 1 ;;\n" +
		"  *) echo \"ran $*\" ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "bay"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	scripts := map[string]string{
		"bash": `eval "$INIT"; bay switch 1; pwd; cd /; bay switch nope; pwd; bay ls`,
		"zsh":  `eval "$INIT"; bay switch 1; pwd; cd /; bay switch nope; pwd; bay ls`,
		"fish": `echo $INIT | source; bay switch 1; pwd; cd /; bay switch nope; pwd; bay ls`,
	}
	for shell, script := range scripts {
		t.Run(shell, func(t *testing.T) {
			path, err := exec.LookPath(shell)
			if err != nil {
				t.Skip(shell + " is not installed here")
			}
			_, init, _ := runShop(t, main, shopFake(), "shell-init", shell)
			cmd := exec.Command(path, "-c", script)
			cmd.Dir = "/"
			cmd.Env = []string{"PATH=" + dir + ":/usr/bin:/bin", "INIT=" + init, "HOME=" + dir}
			out, _ := cmd.Output()
			want := target + "\n/\nran ls\n"
			if string(out) != want {
				t.Errorf("%s printed %q, want %q", shell, out, want)
			}
		})
	}
}

// After bay undock or bay prune removes the directory the shell is in, the function of each shell cds to the main that
// bay switch 0 printed, runs bay with BAY_SHELL_INIT, and keeps its exit code.
func TestShellInitFunctionLeavesARemovedWorktree(t *testing.T) {
	main, _ := shop(t)
	dir := t.TempDir()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(home, "wt")
	// The shells run with a PATH of /usr/bin:/bin, which the Nix build sandbox leaves without rmdir
	rmdir, err := exec.LookPath("rmdir")
	if err != nil {
		t.Fatal(err)
	}
	fake := "#!/bin/sh\ncase \"$1 $2\" in\n  'switch 0') echo " + home + " ;;\n" +
		"  *) echo \"init=$BAY_SHELL_INIT\"; " + rmdir + " " + gone + " || exit 9; exit 3 ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(dir, "bay"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	scripts := map[string]string{
		"bash": `eval "$INIT"; cd "$GONE"; bay undock; echo $?; pwd`,
		"zsh":  `eval "$INIT"; cd "$GONE"; bay prune --yes; echo $?; pwd`,
		"fish": `echo $INIT | source; cd $GONE; bay undock; echo $status; pwd`,
	}
	for shell, script := range scripts {
		t.Run(shell, func(t *testing.T) {
			path, err := exec.LookPath(shell)
			if err != nil {
				t.Skip(shell + " is not installed here")
			}
			if err := os.MkdirAll(gone, 0o755); err != nil {
				t.Fatal(err)
			}
			_, init, _ := runShop(t, main, shopFake(), "shell-init", shell)
			cmd := exec.Command(path, "-c", script)
			cmd.Dir = "/"
			cmd.Env = []string{"PATH=" + dir + ":/usr/bin:/bin", "INIT=" + init, "HOME=" + dir, "GONE=" + gone}
			out, _ := cmd.Output()
			if want := "init=1\n3\n" + home + "\n"; string(out) != want {
				t.Errorf("%s printed %q, want %q", shell, out, want)
			}
		})
	}
}

// An empty branch names the worktree of cwd, as for every command, never a detached worktree with no branch.
func TestSwitchEmptyArgumentIsNotADetachedWorktree(t *testing.T) {
	main, _, undocked := shopWithUndocked(t)
	if out, err := exec.Command("git", "-C", main, "worktree", "add", "-q", "--detach", filepath.Join(main, ".worktrees", "probe")).CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	if code, out, _ := runShop(t, undocked, shopFake(), "switch", ""); code != 1 || out != "" {
		t.Errorf("switch \"\" from an undocked worktree = %d, %q: want 1 and nothing on stdout", code, out)
	}
}

func TestSwitchCompletesUndockedBranchesAndHidesShellInit(t *testing.T) {
	main, _, _ := shopWithUndocked(t)
	if got := completions(t, main, "switch", ""); !slices.Contains(got, "feat/y") || !slices.Contains(got, "1") {
		t.Errorf("switch completes %v, want feat/y and the docks", got)
	}
	if got := completions(t, main, "undock", ""); slices.Contains(got, "feat/y") {
		t.Errorf("undock completes the undocked feat/y: %v", got)
	}
	for _, line := range [][]string{{""}, {"help", ""}} {
		if got := completions(t, main, line...); slices.Contains(got, "shell-init") || !slices.Contains(got, "switch") {
			t.Errorf("%v completes %v, want switch and no shell-init", line, got)
		}
	}
}

func TestLoadLineFollowsTheShell(t *testing.T) {
	cases := map[string]string{
		"/usr/bin/fish":    "bay shell-init fish | source",
		"/bin/bash":        `eval "$(bay shell-init bash)"`,
		"/bin/zsh":         `eval "$(bay shell-init zsh)"`,
		"":                 `eval "$(bay shell-init zsh)"`,
		"/usr/bin/nushell": `eval "$(bay shell-init zsh)"`,
	}
	for shell, want := range cases {
		if got := loadLine(shell); got != want {
			t.Errorf("loadLine(%q) = %q, want %q", shell, got, want)
		}
	}
}
