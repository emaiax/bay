// Package worktree is git for bay: the repo, its checkouts, their state files, and the names that follow from them.
package worktree

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

// Git runs git in one directory, as git -C dir. It is the only code that runs git.
type Git struct{ Dir string }

// NewGit gives the Git of dir.
func NewGit(dir string) Git { return Git{Dir: dir} }

// Result is what a git command printed and whether it succeeded, for a caller that reads a failure itself.
type Result struct {
	Out, Err string
	OK       bool
	Code     int
}

// LocalEnv is the variables of git rev-parse --local-env-vars that point git at a repo. A git hook exports some of
// them, and they would win over -C. Hooks and bay exec drop them too. The config ones stay, as settings of the user.
var LocalEnv = []string{"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_OBJECT_DIRECTORY", "GIT_DIR", "GIT_WORK_TREE",
	"GIT_IMPLICIT_WORK_TREE", "GIT_GRAFT_FILE", "GIT_INDEX_FILE", "GIT_NO_REPLACE_OBJECTS", "GIT_REPLACE_REF_BASE",
	"GIT_PREFIX", "GIT_SHALLOW_FILE", "GIT_COMMON_DIR"}

// Capture runs git and returns its output. env holds variables for git only, such as GIT_INDEX_FILE, as KEY=value.
// The error is only for a git that could not run.
func (g Git) Capture(ctx context.Context, env []string, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", g.Dir}, args...)...)
	cmd.Env = append(slices.DeleteFunc(cmd.Environ(), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.Contains(LocalEnv, name)
	}), env...)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err != nil && ctx.Err() != nil:
		// A git killed by Ctrl-C failed for that reason, not for what its empty stderr would say.
		return Result{}, ctx.Err()
	case errors.Is(err, exec.ErrNotFound):
		return Result{}, errors.New("git not found in PATH")
	case err != nil && !errors.As(err, &exit):
		return Result{}, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return Result{Out: out.String(), Err: stderr.String(), OK: err == nil, Code: cmd.ProcessState.ExitCode()}, nil
}

// Run returns the output of git, or an error with its stderr.
func (g Git) Run(ctx context.Context, args ...string) (string, error) {
	r, err := g.Capture(ctx, nil, args...)
	if err != nil {
		return "", err
	}
	if !r.OK {
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(r.Err))
	}
	return r.Out, nil
}

// Read is Run with the output trimmed.
func (g Git) Read(ctx context.Context, args ...string) (string, error) {
	out, err := g.Run(ctx, args...)
	return strings.TrimSpace(out), err
}
