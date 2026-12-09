// Command bay creates a git worktree with its own Docker Compose stack and removes both cleanly.
package main

import (
	"context"
	"os"
	"os/signal"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"

	"github.com/emaiax/bay/internal/cli"
	"github.com/emaiax/bay/internal/engine"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

// version is the release bay was built from, set by -ldflags "-X main.version=v<x.y.z>".
var version string

// revision is the short commit bay was built from, set by -ldflags "-X main.revision=<short-sha>".
var revision string

// pseudo matches the end of a pseudo-version, v0.0.0-20261126120000-0123456789ab, which names a commit, not a tag.
var pseudo = regexp.MustCompile(`[0-9]{14}-[0-9a-f]{12}$`)

func main() {
	// Without this, Go kills bay on a write to a closed stdout before cli.Run picks the exit code.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	ctx, stop := context.WithCancel(context.Background())
	groups := engine.NewGroups()
	signals := make(chan os.Signal, 3)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go escalate(signals, stop, groups, os.Exit)
	// The real path, with symlinks resolved: os.Getwd gives $PWD, which may go through a symlink.
	cwd, err := unix.Getwd()
	if err != nil {
		cwd = "."
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	env := map[string]string{}
	for _, entry := range os.Environ() {
		key, value, _ := strings.Cut(entry, "=")
		env[key] = value
	}
	code := cli.Run(ctx, os.Args[1:], cli.Deps{
		Groups: groups,
		Cwd:    cwd, Home: home, Env: env, In: os.Stdin, Out: os.Stdout, Err: os.Stderr,
		Width:    func() int { return width(env) },
		Release:  release(),
		Revision: commit(),
	})
	stop()
	os.Exit(code)
}

// release is main.version, else the module version of a go install at a tag, else "".
func release() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return tagOf(info.Main.Version)
}

// tagOf is version when it names a tag, and "" for (devel), a pseudo-version, or a +dirty build of a checkout.
func tagOf(version string) string {
	if !strings.HasPrefix(version, "v") || strings.Contains(version, "+") || pseudo.MatchString(version) {
		return ""
	}
	return version
}

// commit is main.revision, else the vcs.revision of the build cut to the short form, else "".
func commit() string {
	if revision != "" {
		return revision
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && len(setting.Value) >= 7 {
			return setting.Value[:7]
		}
	}
	return ""
}

// width is the terminal width: COLUMNS, else the terminal of stdin or stdout, and 80 when none gives 10 or more.
func width(env map[string]string) int {
	columns, _ := strconv.Atoi(strings.TrimSpace(env["COLUMNS"]))
	if columns < 10 {
		columns = termWidth(os.Stdin)
	}
	if columns < 10 {
		columns = termWidth(os.Stdout)
	}
	if columns < 10 {
		return 80
	}
	return columns
}

func termWidth(file *os.File) int {
	width, _, err := term.GetSize(int(file.Fd()))
	if err != nil {
		return 0
	}
	return width
}

// escalate takes the signals of bay. The first Ctrl-C or SIGTERM cancels the steps, which interrupts the docker call that
// runs: Compose stops gracefully. The second interrupts it again, which Compose reads as force, or ends bay when none
// runs. The third kills the groups and ends bay. A closed terminal hangs up the groups and ends bay, as it would them.
func escalate(signals <-chan os.Signal, stop func(), groups *engine.Groups, exit func(int)) {
	received := 0
	for sig := range signals {
		received++
		switch {
		case sig == syscall.SIGHUP:
			groups.Signal(syscall.SIGHUP)
			exit(129)
			return
		case received == 1:
			stop()
		case received == 2 && groups.Signal(syscall.SIGINT):
		default:
			groups.Signal(syscall.SIGKILL)
			exit(130)
			return
		}
	}
}
