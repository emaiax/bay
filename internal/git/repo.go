package git

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Repo is the repo of a worktree: the directory of main, and the git operations on what every worktree shares.
type Repo struct {
	MainPath string

	common string   // the git dir all worktrees share, which holds info/exclude
	env    []string // the environment of bay as KEY=value, which every git of the repo runs with
}

// Env is the environment every git of the repo runs with, as KEY=value
func (repo Repo) Env() []string { return repo.env }

// In returns the Worktree at dir, whose git runs with the environment of the repo
func (repo Repo) In(dir string) Worktree { return Worktree{Path: dir, environ: repo.env} }

// Own gives worktree, built by hand or read elsewhere, whose git now runs with the environment of the repo
func (repo Repo) Own(worktree Worktree) Worktree {
	worktree.environ = repo.env
	return worktree
}

// Find returns the repo that dir is in, from main or a worktree. Its git runs with env, the environment of bay as
// KEY=value
func Find(ctx context.Context, dir string, env []string) (Repo, error) {
	worktree := Repo{env: env}.In(dir)
	result, err := worktree.Capture(ctx, "rev-parse", "--path-format=absolute", "--git-common-dir", "--git-dir")
	if err != nil {
		return Repo{}, err
	}
	if !result.OK {
		return Repo{}, fmt.Errorf("%s is not inside a git repo", dir)
	}
	common, own, _ := strings.Cut(strings.TrimSpace(result.Out), "\n")
	main, err := mainOf(ctx, worktree, common, own)
	if err != nil {
		return Repo{}, err
	}
	return Repo{MainPath: main, common: common, env: env}, nil
}

// mainOf gives the main worktree: the parent of a common dir named .git. A submodule or a separate git dir keeps it
// elsewhere: the top of this worktree when it is main, else the core.worktree of the common dir. A bare repo has no
// main worktree, so it keeps the parent of its git dir, as proj/ for proj/.bare.
func mainOf(ctx context.Context, worktree Worktree, common, own string) (string, error) {
	if filepath.Base(common) == ".git" {
		return filepath.Dir(common), nil
	}
	if own != common {
		worktree = Worktree{Path: common, environ: worktree.environ}
	}
	result, err := worktree.Capture(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	if result.OK {
		return strings.TrimSpace(result.Out), nil
	}
	if bare, err := (Worktree{Path: common, environ: worktree.environ}).Run(ctx, "rev-parse", "--is-bare-repository"); err == nil && strings.TrimSpace(bare) == "true" {
		return filepath.Dir(common), nil
	}
	return "", fmt.Errorf("cannot tell the main worktree of %s. Run bay from it", common)
}

// Toplevel gives the root of the worktree that dir is in, or false when dir is in no worktree. git runs with env
func Toplevel(ctx context.Context, dir string, env []string) (string, bool) {
	result, err := Repo{env: env}.In(dir).Capture(ctx, "rev-parse", "--show-toplevel")
	if err != nil || !result.OK {
		return "", false
	}

	return strings.TrimSpace(result.Out), true
}

// Exclude adds a line to info/exclude once. All worktrees share that file.
func (repo Repo) Exclude(line string) error {
	file := filepath.Join(repo.common, "info", "exclude")
	data, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if slices.Contains(strings.Split(strings.TrimSuffix(string(data), "\n"), "\n"), line) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
		return err
	}
	excludeFile, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o666)
	if err != nil {
		return err
	}
	// A file whose last line has no newline gets one first, so the line stays its own.
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		line = "\n" + line
	}
	if _, err := excludeFile.WriteString(line + "\n"); err != nil {
		excludeFile.Close() //nolint:errcheck // the write error is the one to report
		return err
	}
	return excludeFile.Close()
}

// Current is the root of the worktree that holds dir, with its symlinks resolved as git lists the worktrees, or ""
// outside any worktree. git runs with env
func Current(ctx context.Context, dir string, env []string) string {
	top, ok := Toplevel(ctx, dir, env)
	if !ok {
		return ""
	}
	real, err := filepath.EvalSymlinks(top)
	if err != nil {
		return ""
	}
	return real
}
