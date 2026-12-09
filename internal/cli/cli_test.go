package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/spf13/pflag"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
)

func deps(t *testing.T) (Deps, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var out, err bytes.Buffer
	return Deps{Cwd: t.TempDir(), Home: t.TempDir(), Env: map[string]string{}, In: strings.NewReader(""), Out: &out, Err: &err,
		Width: func() int { return 80 }, Revision: "4f0782a"}, &out, &err
}

// The arguments of each case of testdata/golden.
var goldenCases = map[string][]string{
	"help": {"help"}, "noargs": {}, "nope": {"nope"}, "p": {"p"}, "version": {"version"}, "dashversion": {"--version"},
	"dock-help": {"dock", "--help"}, "help-nope": {"help", "nope"}, "empty": {""}, "help-empty": {"help", ""},
	"empty-branch": {"", "feat/x"}, "empty-help": {"", "--help"}, "docknoarg": {"dock"}, "docktwo": {"dock", "a", "b"},
	"badflag": {"ls", "--nope"}, "dashdash": {"ls", "--", "x"}, "execnodash": {"exec"}, "verbose-help": {"--verbose", "help"},
	"lsextra": {"ls", "a"}, "undocktwo": {"undock", "a", "b"}, "verboseonly": {"--verbose"}, "dash-h": {"-h"}, "dashhelp": {"--help"},
	"dock-h": {"dock", "-h"}, "versionextra": {"version", "x"}, "helpextra": {"help", "dock", "x"}, "undockyes": {"undock", "--yes"},
	"noverbose": {"version", "--no-verbose", "--skip-quiet"}, "execdash": {"exec", "a", "--"},
	"dockdashhelp": {"dock", "a", "--", "--help"}, "versionverbose": {"version", "--verbose"}, "vdock": {"--verbose", "dock"},
	"rootnope": {"--nope"}, "rootx": {"-x"}, "vdocka": {"--verbose", "dock", "a"}, "runnoarg": {"run"},
	"urlstwo": {"print-urls", "a", "b"}, "helpD": {"-D"}, "dockq": {"dock", "a", "-?"}, "twounknown": {"ls", "--a", "--b"},
	"shortunk": {"ls", "-x"}, "helphelp": {"help", "help", "x"}, "versionflagextra": {"--version", "x"},
	"nf": {"dock", "a", "--force"},
}

var update = flag.Bool("update", false, "write the goldens from what bay prints")

// TestRunMatchesTheGoldens runs each case of goldenCases and compares it with testdata/golden, or writes it there
// with -update.
func TestRunMatchesTheGoldens(t *testing.T) {
	for _, spec := range specs() {
		goldenCases["help-"+spec.name] = []string{"help", spec.name}
	}
	for _, typo := range []string{"rn", "run_bay", "stat", "lnk", "hepl", "versio", "e"} {
		goldenCases["typo-"+typo] = []string{typo}
	}
	goldenCases["typo-help-stat"] = []string{"help", "stat"}
	for name, argv := range goldenCases {
		t.Run(name, func(t *testing.T) {
			read := func(ext string) string {
				data, err := os.ReadFile(filepath.Join("testdata/golden", name+"."+ext))
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			cliDeps, out, errOut := deps(t)
			code := Run(t.Context(), argv, cliDeps)
			if *update {
				for ext, body := range map[string]string{"out": out.String(), "err": errOut.String(), "code": strconv.Itoa(code) + "\n"} {
					if err := os.WriteFile(filepath.Join("testdata/golden", name+"."+ext), []byte(body), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				return
			}
			want, _ := strconv.Atoi(strings.TrimSpace(read("code")))
			if code != want || out.String() != read("out") || errOut.String() != read("err") {
				t.Errorf("bay %v\ncode %d, want %d\nout:\n%s\nwant:\n%s\nerr:\n%s\nwant:\n%s", argv, code, want, out, read("out"),
					errOut, read("err"))
			}
		})
	}
}

func TestRunKeepsTheCommandOfExec(t *testing.T) {
	cliDeps, _, _ := deps(t)
	runner := &runner{deps: cliDeps, log: newLog(cliDeps.Out, cliDeps.Err, "info", false, false)}
	if err := runner.dispatch(t.Context(), []string{"exec", "feat/x", "--", "sh", "-c", "echo -- --help"}); err == nil {
		t.Fatal("exec ran outside a repo")
	}
	if got := strings.Join(runner.command, " "); got != "sh -c echo -- --help" {
		t.Errorf("command = %q", got)
	}
}

func TestRunWritesTheDebugFile(t *testing.T) {
	cliDeps, out, errOut := deps(t)
	if code := Run(t.Context(), []string{"version", "--debug"}, cliDeps); code != 0 || out.String() != "v0.0.0+4f0782a\n" {
		t.Fatalf("code %d, out %q", code, out)
	}
	path := filepath.Join(cliDeps.Cwd, ".bay.env")
	if errOut.String() != "[debug] wrote "+path+"\n" {
		t.Errorf("err = %q", errOut)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := regexp.MustCompile(`^BAY_DEBUG_COMMAND="bay version --debug"\nBAY_DEBUG_EXIT=0\nBAY_DEBUG_AT=\S+\n$`)
	if !want.Match(data) {
		t.Errorf(".bay.env = %q", data)
	}
}

// --debug that cannot write .bay.env, as a link out of the worktree, fails a command that passed
func TestRunFailsWhenTheDebugFileIsALinkOut(t *testing.T) {
	cliDeps, _, errOut := deps(t)
	if err := os.Symlink("../elsewhere", filepath.Join(cliDeps.Cwd, ".bay.env")); err != nil {
		t.Fatal(err)
	}
	code := Run(t.Context(), []string{"version", "--debug"}, cliDeps)
	if code != 1 || !strings.Contains(errOut.String(), "cannot write "+filepath.Join(cliDeps.Cwd, ".bay.env")+": ") {
		t.Errorf("code %d, err %q", code, errOut)
	}
}

func TestRunReadsUnderscoresAsDashes(t *testing.T) {
	cliDeps, _, errOut := deps(t)
	if code := Run(t.Context(), []string{"undock", "--dry_run", "--no-force"}, cliDeps); code != 1 || !strings.Contains(errOut.String(), "is not inside a git repo") {
		t.Errorf("code %d, err %q", code, errOut)
	}
}

// --remove-worktree and --keep-worktree, or their old forms --worktree and --no-worktree, contradict each other: exit 2
// before bay looks for a repo. One of them alone gets as far as the repo.
func TestUndockWorktreeFlags(t *testing.T) {
	for _, args := range [][]string{{"--remove-worktree", "--keep-worktree"}, {"--worktree", "--keep-worktree"},
		{"--remove-worktree", "--no-worktree"}, {"--no-remove-worktree", "--worktree"}, {"--no-keep-worktree", "--no-remove-worktree"}} {
		cliDeps, _, errOut := deps(t)
		if code := Run(t.Context(), append([]string{"undock"}, args...), cliDeps); code != 2 ||
			!strings.Contains(errOut.String(), "--remove-worktree and --keep-worktree say opposite things") {
			t.Errorf("%v: code %d, err %q", args, code, errOut)
		}
	}
	for _, flagName := range []string{"--remove-worktree", "--keep-worktree", "--worktree", "--no-worktree"} {
		cliDeps, _, errOut := deps(t)
		if code := Run(t.Context(), []string{"undock", flagName}, cliDeps); code != 1 || !strings.Contains(errOut.String(), "is not inside a git repo") {
			t.Errorf("%s: code %d, err %q", flagName, code, errOut)
		}
	}
}

func TestTableCutsToTheWidth(t *testing.T) {
	rows := [][2]string{{"bay a", "# 1234567890"}}
	cases := []struct {
		width int
		want  string
	}{
		{0, "  bay a  # 1234567890\n"},
		{19, "  bay a  # 1234567890\n"}, // 19 chars fit the width, so the row stays, indent and all
		{18, "  bay a  # 1234...\n"},    // cut to 18 - 3 - 2 runes, then the dots
	}
	for _, test := range cases {
		var builder strings.Builder
		table(&builder, rows, test.width, 0)
		if builder.String() != test.want {
			t.Errorf("width %d: %q, want %q", test.width, builder.String(), test.want)
		}
	}
}

// closedPipe fails every write as stdout does once its reader is gone.
type closedPipe struct{}

func (closedPipe) Write([]byte) (int, error) {
	return 0, &os.PathError{Op: "write", Path: "/dev/stdout", Err: syscall.EPIPE}
}

func TestRunFailsQuietlyOnAClosedStdout(t *testing.T) {
	cliDeps, _, errOut := deps(t)
	cliDeps.Out = closedPipe{}
	if code := Run(t.Context(), []string{"help"}, cliDeps); code != 1 || errOut.Len() != 0 {
		t.Errorf("code %d, err %q; want 1 and nothing", code, errOut)
	}
}

func TestRunRejectsBadOptionValues(t *testing.T) {
	cases := map[string][]string{
		"bay: No value provided for option '--inherit'\n":                {"dock", "a", "--inherit"},
		"bay: Expected true or false for option '--export', got \"x\"\n": {"env", "--export=x"},
	}
	for want, argv := range cases {
		cliDeps, _, errOut := deps(t)
		if code := Run(t.Context(), argv, cliDeps); code != 2 || errOut.String() != want {
			t.Errorf("bay %v: code %d, err %q; want 2, %q", argv, code, errOut, want)
		}
	}
}

func TestBoolValues(t *testing.T) {
	opts := append(slices.Clone(globalOptions), option{name: "yes"}, option{name: "inherit", banner: "ID=MODE"})
	got := boolValues([]string{"--yes", "false", "a", "--no-yes", "t", "--inherit", "true", "--quiet", "x"}, opts)
	want := []string{"--yes=false", "a", "--yes=t", "--inherit", "true", "--quiet", "x"}
	if !slices.Equal(got, want) {
		t.Errorf("boolValues = %v, want %v", got, want)
	}
}

func TestRunTakesTheValueOfABooleanSwitch(t *testing.T) {
	cliDeps, out, _ := deps(t)
	if code := Run(t.Context(), []string{"version", "--verbose", "false"}, cliDeps); code != 0 || out.String() != "v0.0.0+4f0782a\n" {
		t.Errorf("code %d, out %q", code, out)
	}
}

// Whether --debug is on for each set of arguments, after ls.
func TestDebugReadsTheLastSwitch(t *testing.T) {
	cases := map[string]bool{"--debug": true, "--debug=true": true, "--debug t": true, "--debug TRUE": true,
		"--no-debug --debug": true, "--debug=x": true, "--debug x": true, "--debug=": true, "--debug --no-debug": false,
		"--debug --skip-debug": false, "--debug=false": false, "--debug F": false, "--debug FALSE": false,
		"-- --debug": false, "--debug --no_debug": false, "--no_debug": false, "--no-debug true": true,
		"--no-debug=true": true, "--skip-debug=t": true, "--skip_debug=t": true, "--debug=f": false,
		"--debug --verbose": true, "--no-debug x": false, "--debug -- --no-debug": true, "--Debug": false}
	for flags, want := range cases {
		if got := debugOn(append([]string{"ls"}, strings.Fields(flags)...)); got != want {
			t.Errorf("debugOn(ls %s) = %v, want %v", flags, got, want)
		}
	}
}

func TestRunRefusesAnArgumentThatIsNotUTF8(t *testing.T) {
	cliDeps, out, errOut := deps(t)
	code := Run(t.Context(), []string{"dock", "feat/\xff", "--debug"}, cliDeps)
	if code != 2 || out.Len() != 0 || errOut.String() != "bay: argument 2 is not valid UTF-8\n" {
		t.Errorf("code %d, out %q, err %q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(cliDeps.Cwd, ".bay.env")); !os.IsNotExist(err) {
		t.Errorf(".bay.env: %v", err)
	}
	if bad := badArgument([]string{"exec", "feat/a", "--", "true", "\xff"}); bad != -1 {
		t.Errorf("badArgument of the command of exec = %d", bad)
	}
}

// A value after = is the value of the option, in the --no- form too.
func TestRunTakesTheValueOfANegatedSwitch(t *testing.T) {
	opts := options{}
	flags := pflag.NewFlagSet("x", pflag.ContinueOnError)
	addOption(flags, option{name: "yes"}, &opts)
	for argv, want := range map[string]bool{"--no-yes=true": true, "--yes=f": false, "--skip-yes": false, "--yes": true} {
		if err := flags.Parse([]string{argv}); err != nil || opts.bools["yes"] != want {
			t.Errorf("%s: yes = %v, %v; want %v", argv, opts.bools["yes"], err, want)
		}
	}
	if err := flags.Parse([]string{"--yes=1"}); err == nil {
		t.Error("--yes=1 was taken, only true, t, false and f are values")
	}
}

// The groups share one column, also when the terminal cuts the rows, and a group with no command is left out.
func TestRootHelpGroups(t *testing.T) {
	commands := []spec{{name: "dock", usage: "dock BRANCH", desc: "Create it"},
		{name: "exec", usage: "exec -- COMMAND...", desc: "Run COMMAND in the worktree", group: engineCommands}}
	var out strings.Builder
	if err := rootHelp(&out, commands, 30); err != nil {
		t.Fatal(err)
	}
	want := "Bay commands:\n  bay dock BRANCH         #...\n\nEngine commands:\n  bay exec -- COMMAND...  #...\n"
	if got := out.String(); !strings.HasPrefix(got, want) {
		t.Errorf("got\n%s\nwant a start of\n%s", got, want)
	}
	out.Reset()
	if err := rootHelp(&out, commands[:1], 0); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); strings.Contains(got, "Engine commands") {
		t.Errorf("an empty group is listed:\n%s", got)
	}
}

func TestExitCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, 0},
		{"bay error", bay.Error{Message: "failed"}, 1},
		{"usage error", usageError{message: "unknown flag"}, 2},
		{"config error", config.Error{Message: "bad"}, 2},
		{"context canceled", context.Canceled, 130},
		{"wrapped context canceled", fmt.Errorf("docker compose up: %w", context.Canceled), 130},
		{"prompt aborted", abortedError{message: "db: no answer"}, 130},
		{"wrapped prompt aborted", fmt.Errorf("prompt: %w", abortedError{message: "db: no answer"}), 130},
		{"generic error", errors.New("boom"), 1},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := exitCodeOf(test.err); got != test.want {
				t.Errorf("ExitCode(%v) = %d, want %d", test.err, got, test.want)
			}
		})
	}
}

// hooks is on by default, and --skip-hooks, --no-hooks or --hooks=f turn it off.
func TestHooksIsOnByDefault(t *testing.T) {
	for argv, want := range map[string]bool{"": true, "--hooks": true, "--skip-hooks": false, "--no-hooks": false, "--hooks=f": false} {
		opts := options{}
		flags := pflag.NewFlagSet("x", pflag.ContinueOnError)
		addOption(flags, option{name: "hooks"}, &opts)
		var args []string
		if argv != "" {
			args = []string{argv}
		}
		if err := flags.Parse(args); err != nil || on(&opts, "hooks") != want {
			t.Errorf("%q: on = %v, %v; want %v", argv, on(&opts, "hooks"), err, want)
		}
	}
}

func TestVersionNamesTheReleaseAndTheCommit(t *testing.T) {
	for _, test := range []struct{ release, revision, want string }{
		{"v0.1.0", "4f0782a", "v0.1.0+4f0782a"},
		{"v0.1.0", "", "v0.1.0"},
		{"", "4f0782a-dirty", "v0.0.0+4f0782a-dirty"},
		{"", "", "v0.0.0"},
	} {
		if got := version(test.release, test.revision); got != test.want {
			t.Errorf("Version(%q, %q) = %q, want %q", test.release, test.revision, got, test.want)
		}
	}
}

// bay undock run from inside the worktree it removes says where main is, unless the function of shell-init, which cds
// there itself, runs it.
func TestUndockFromInsideTheWorktree(t *testing.T) {
	for _, wrapped := range []bool{false, true} {
		main, worktree := shop(t)
		cliDeps, out, errOut := deps(t)
		cliDeps.Cwd, cliDeps.Engine = worktree, shopFake()
		cliDeps.Env["HOME"] = cliDeps.Home
		if wrapped {
			cliDeps.Env["BAY_SHELL_INIT"] = "1"
		}
		if code := Run(t.Context(), []string{"undock", "--remove-worktree", "--force"}, cliDeps); code != 0 {
			t.Fatalf("code %d\n%s", code, errOut)
		}
		hint := "the shell is in the worktree bay removed. Run cd " + main
		if got := strings.Contains(errOut.String(), hint); got == wrapped {
			t.Errorf("wrapped %v: hint shown %v\nstdout:\n%s\nstderr:\n%s", wrapped, got, out, errOut)
		}
	}
}
