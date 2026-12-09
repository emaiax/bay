// Package git runs git for bay: the repo, its refs and branches, and the state of each worktree. It
// knows nothing of bay: no state file, no dock, no config.
package git

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

// What every git call shares: its Result, its Error, and the environment it runs with.

// Result is what git printed and how it exited.
type Result struct {
	Out, Err string
	OK       bool
	Code     int
}

// Error is a git that ran and failed. Read Result for its exit code and stderr.
type Error struct {
	Args   []string
	Result Result
}

func (gitErr Error) Error() string { return commandLine(gitErr.Args) + ": " + gitErr.Stderr() }

// Stderr returns what git printed to stderr, trimmed.
func (gitErr Error) Stderr() string { return strings.TrimSpace(gitErr.Result.Err) }

// notRun returns an error when git was cancelled, is missing, or did not start. A non-zero exit returns nil.
func notRun(ctx context.Context, err error, args []string) error {
	var exit *exec.ExitError

	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		// Ctrl-C killed git: say so, its stderr is empty.
		return ctx.Err()
	case errors.Is(err, exec.ErrNotFound):
		return errors.New("git not found in PATH")
	case !errors.As(err, &exit):
		return fmt.Errorf("%s: %w", commandLine(args), err)
	}

	return nil
}

// LocalEnv lists the variables of git rev-parse --local-env-vars that point git at a repo. A git hook exports some of
// them, and they win over -C. bay exec and the hooks of bay drop them too. The config variables stay: they are user
// settings.
var LocalEnv = []string{
	"GIT_ALTERNATE_OBJECT_DIRECTORIES",
	"GIT_COMMON_DIR",
	"GIT_DIR",
	"GIT_GRAFT_FILE",
	"GIT_IMPLICIT_WORK_TREE",
	"GIT_INDEX_FILE",
	"GIT_NO_REPLACE_OBJECTS",
	"GIT_OBJECT_DIRECTORY",
	"GIT_PREFIX",
	"GIT_REPLACE_REF_BASE",
	"GIT_SHALLOW_FILE",
	"GIT_WORK_TREE",
}

// withoutLocalEnv removes the LocalEnv variables from environ.
func withoutLocalEnv(environ []string) []string {
	return slices.DeleteFunc(environ, func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(LocalEnv, name)
	})
}

// commandLine returns git and its args as one string, for errors.
func commandLine(args []string) string { return "git " + strings.Join(args, " ") }
