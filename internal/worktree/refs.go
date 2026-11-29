package worktree

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// The git operations of bay dock on the whole repo: refs, fetch, and the worktree it adds.

// Fetch runs git fetch origin, so the branches of origin are there to pick from. prune drops the ones origin deleted.
func (r Repo) Fetch(ctx context.Context, prune bool) error {
	args := []string{"fetch", "origin"}
	if prune {
		args = []string{"fetch", "--prune", "origin"}
	}
	_, err := NewGit(r.Main).Run(ctx, args...)
	return err
}

// DefaultRef gives the base of a new branch as origin/<name>, from base or origin/HEAD.
func (r Repo) DefaultRef(ctx context.Context, base string) (string, error) {
	ref := "origin/HEAD"
	if base != "" {
		ref = "origin/" + base
	}
	res, err := NewGit(r.Main).Capture(ctx, nil, "rev-parse", "--abbrev-ref", "--verify", "-q", ref)
	if err != nil {
		return "", err
	}
	if res.OK {
		return strings.TrimSpace(res.Out), nil
	}
	why := ""
	if msg := strings.TrimSpace(res.Err); msg != "" {
		why = ": " + msg
	}
	return "", fmt.Errorf("cannot read %s%s. Set base, or run git remote set-head origin --auto", ref, why)
}

// IsRef says whether ref names a commit.
func (r Repo) IsRef(ctx context.Context, ref string) (bool, error) {
	return r.ok(ctx, "rev-parse", "--verify", "-q", ref)
}

// ValidBranch says whether git takes name as the name of a branch.
func (r Repo) ValidBranch(ctx context.Context, name string) (bool, error) {
	return r.ok(ctx, "check-ref-format", "--branch", name)
}

// Tracks says whether ref commits file.
func (r Repo) Tracks(ctx context.Context, ref, file string) (bool, error) {
	out, err := NewGit(r.Main).Read(ctx, "ls-tree", "--name-only", ref, "--", file)
	return out != "", err
}

// AddWorktree runs git worktree add -q with args.
func (r Repo) AddWorktree(ctx context.Context, args ...string) error {
	_, err := NewGit(r.Main).Run(ctx, append([]string{"worktree", "add", "-q"}, args...)...)
	return err
}

// Export writes the tracked files of ref to dir/tree through a throwaway index, so the repo stays as it is.
// checkout-index writes every tracked file, where git archive would drop those marked export-ignore.
func (r Repo) Export(ctx context.Context, ref, dir string) (string, error) {
	env := []string{"GIT_INDEX_FILE=" + filepath.Join(dir, "index")}
	tree := filepath.Join(dir, "tree")
	g := NewGit(r.Main)
	for _, args := range [][]string{{"read-tree", ref}, {"checkout-index", "--all", "--prefix=" + tree + "/"}} {
		res, err := g.Capture(ctx, env, args...)
		if err != nil {
			return "", err
		}
		if !res.OK {
			return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), strings.TrimSpace(res.Err))
		}
	}
	return tree, nil
}

func (r Repo) ok(ctx context.Context, args ...string) (bool, error) {
	res, err := NewGit(r.Main).Capture(ctx, nil, args...)
	return res.OK, err
}

// Holder gives the path of the checkout that has branch, main included, bay or not, or "". git worktree add refuses
// such a branch. git names main by its git dir in a submodule, so main is the path bay found.
func (c *Checkouts) Holder(ctx context.Context, branch string) (string, error) {
	blocks, err := c.listed(ctx)
	if err != nil {
		return "", err
	}
	for i, block := range blocks {
		if slices.Contains(strings.Split(block, "\n"), "branch refs/heads/"+branch) {
			if i == 0 {
				return c.main, nil
			}
			if m := worktreeLine.FindStringSubmatch(block); m != nil {
				return m[1], nil
			}
			return "", nil
		}
	}
	return "", nil
}

// Head gives the commit the checkout has checked out.
func (c Checkout) Head(ctx context.Context) (string, error) {
	return NewGit(c.Path).Read(ctx, "rev-parse", "HEAD")
}

// Ignored says whether git ignores name in the checkout. A failure of check-ignore itself is an error.
func (c Checkout) Ignored(ctx context.Context, name string) (bool, error) {
	res, err := NewGit(c.Path).Capture(ctx, nil, "check-ignore", "-q", "--", name)
	if err != nil {
		return false, err
	}
	switch res.Code {
	case 0, 1:
		return res.Code == 0, nil
	}
	return false, fmt.Errorf("git check-ignore %s: %s", name, strings.TrimSpace(res.Err))
}
