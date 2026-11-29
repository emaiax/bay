package worktree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Repo is the repo of a checkout: the directory of main, and the git operations bay runs on the whole repo.
type Repo struct {
	Main string
	// common is the git dir all checkouts share, which holds info/exclude.
	common string
}

// FindRepo gives the repo that dir is in, main or a worktree.
func FindRepo(ctx context.Context, dir string) (Repo, error) {
	git := NewGit(dir)
	r, err := git.Capture(ctx, nil, "rev-parse", "--path-format=absolute", "--git-common-dir", "--git-dir")
	if err != nil {
		return Repo{}, err
	}
	if !r.OK {
		return Repo{}, fmt.Errorf("%s is not inside a git repo", dir)
	}
	common, own, _ := strings.Cut(strings.TrimSpace(r.Out), "\n")
	main, err := mainOf(ctx, git, common, own)
	if err != nil {
		return Repo{}, err
	}
	return Repo{Main: main, common: common}, nil
}

// mainOf gives the main checkout: the parent of a common dir named .git. A submodule or a separate git dir keeps it
// elsewhere: the top of this checkout when it is main, else the core.worktree of the common dir. A bare repo has no
// main checkout, so it keeps the parent of its git dir, as proj/ for proj/.bare.
func mainOf(ctx context.Context, git Git, common, own string) (string, error) {
	if filepath.Base(common) == ".git" {
		return filepath.Dir(common), nil
	}
	if own != common {
		git = NewGit(common)
	}
	r, err := git.Capture(ctx, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	if r.OK {
		return strings.TrimSpace(r.Out), nil
	}
	if bare, err := NewGit(common).Run(ctx, "rev-parse", "--is-bare-repository"); err == nil && strings.TrimSpace(bare) == "true" {
		return filepath.Dir(common), nil
	}
	return "", fmt.Errorf("cannot tell the main checkout of %s. Run bay from it", common)
}

// Toplevel gives the root of the checkout that dir is in, or false when dir is in no checkout.
func Toplevel(ctx context.Context, dir string) (string, bool) {
	r, err := NewGit(dir).Capture(ctx, nil, "rev-parse", "--show-toplevel")
	if err != nil || !r.OK {
		return "", false
	}
	return strings.TrimSpace(r.Out), true
}

// Exclude adds a line to info/exclude once. All checkouts share that file.
func (r Repo) Exclude(line string) error {
	file := filepath.Join(r.common, "info", "exclude")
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
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o666)
	if err != nil {
		return err
	}
	// A file whose last line has no newline gets one first, so the line stays its own.
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		line = "\n" + line
	}
	if _, err := f.WriteString(line + "\n"); err != nil {
		f.Close() //nolint:errcheck // the write error is the one to report
		return err
	}
	return f.Close()
}

// Current is the root of the checkout that holds dir, with its symlinks resolved as git lists the worktrees, or ""
// outside any checkout.
func Current(ctx context.Context, dir string) string {
	top, ok := Toplevel(ctx, dir)
	if !ok {
		return ""
	}
	real, err := filepath.EvalSymlinks(top)
	if err != nil {
		return ""
	}
	return real
}
