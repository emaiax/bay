package worktree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The git operations of bay undock and bay prune: the work a checkout holds, whether its branch is merged, and the removal.

// RemoveWorktree runs git worktree remove, with --force when force is set.
func (r Repo) RemoveWorktree(ctx context.Context, path string, force bool) error {
	args := []string{"worktree", "remove", path}
	if force {
		args = []string{"worktree", "remove", "--force", path}
	}
	_, err := NewGit(r.Main).Run(ctx, args...)
	return err
}

// DeleteBranch runs git branch -d, or -D with force, for the caller to read a refusal.
func (r Repo) DeleteBranch(ctx context.Context, branch string, force bool) (Result, error) {
	flag := "-d"
	if force {
		flag = "-D"
	}
	return NewGit(r.Main).Capture(ctx, nil, "branch", flag, branch)
}

// Changes gives the output of git status --porcelain, empty when the checkout is clean.
func (c Checkout) Changes(ctx context.Context) (string, error) {
	return NewGit(c.Path).Run(ctx, "status", "--porcelain")
}

// Files gives the files git status lists by their path in the checkout: the untracked ones one by one, and the tracked
// ones that changed. git writes each path as it is, NUL ended, so no name needs unquoting.
func (c Checkout) Files(ctx context.Context) (untracked, changed []string, err error) {
	r, err := NewGit(c.Path).Capture(ctx, nil, "status", "--porcelain", "-z", "--untracked-files=all", "--no-renames")
	if err != nil {
		return nil, nil, err
	}
	if !r.OK {
		return nil, nil, fmt.Errorf("git status in %s: %s", c.Path, strings.TrimSpace(r.Err))
	}
	for _, entry := range strings.Split(r.Out, "\x00") {
		switch {
		case len(entry) < 4:
		case entry[:2] == "??":
			untracked = append(untracked, entry[3:])
		default:
			changed = append(changed, entry[3:])
		}
	}
	return untracked, changed, nil
}

// UnpushedSince gives the commits since base that no remote has, one line each: the commits of the branch alone, even
// in a repo with no remote.
func (c Checkout) UnpushedSince(ctx context.Context, base string) (string, error) {
	head, err := c.Head(ctx)
	if err != nil {
		return "", err
	}
	return NewGit(c.Path).Run(ctx, "log", "--oneline", head, "--not", "--remotes", base)
}

// Unpushed gives the commits no remote has, one line each.
func (c Checkout) Unpushed(ctx context.Context) (string, error) {
	head, err := c.Head(ctx)
	if err != nil {
		return "", err
	}
	return NewGit(c.Path).Run(ctx, "log", "--oneline", head, "--not", "--remotes")
}

// MergedInto says whether ref, the default branch, holds the work of the branch: merged past its base once pushed to
// its own upstream, or squash merged, with its upstream gone and every file a commit of it touched as in ref.
func (c Checkout) MergedInto(ctx context.Context, ref string) (bool, error) {
	if ok, err := c.merged(ctx, ref); ok || err != nil {
		return ok, err
	}
	if gone, err := c.upstreamGone(ctx); !gone || err != nil {
		return false, err
	}
	return c.squashed(ctx, ref)
}

func (c Checkout) merged(ctx context.Context, ref string) (bool, error) {
	if c.Branch == "" || c.Base == "" {
		return false, nil
	}
	git := NewGit(c.Path)
	upstream, err := git.Read(ctx, "for-each-ref", "--format=%(upstream:short)", "refs/heads/"+c.Branch)
	if err != nil || upstream == "" || upstream == ref {
		return false, err
	}
	head, err := c.Head(ctx)
	if err != nil {
		return false, err
	}
	if count, err := git.Read(ctx, "rev-list", "--count", c.Base+".."+head); count == "0" || err != nil {
		return false, err
	}
	res, err := git.Capture(ctx, nil, "merge-base", "--is-ancestor", head, ref)
	return res.OK, err
}

func (c Checkout) upstreamGone(ctx context.Context) (bool, error) {
	if c.Branch == "" {
		return false, nil
	}
	track, err := NewGit(c.Path).Read(ctx, "for-each-ref", "--format=%(upstream:track)", "refs/heads/"+c.Branch)
	return track == "[gone]", err
}

func (c Checkout) squashed(ctx context.Context, ref string) (bool, error) {
	git := NewGit(c.Path)
	head, err := c.Head(ctx)
	if err != nil {
		return false, err
	}
	fork, err := git.Capture(ctx, nil, "merge-base", head, ref)
	if err != nil || !fork.OK {
		return false, err
	}
	// Every path a commit touched, not the net diff: a file added, squash merged, then deleted nets to nothing, yet
	// the deletion is not in ref. --no-renames lists both sides.
	out, err := git.Run(ctx, "log", "--no-renames", "--name-only", "-z", "--format=", strings.TrimSpace(fork.Out)+".."+head)
	if err != nil {
		return false, err
	}
	var files []string
	for f := range strings.SplitSeq(out, "\x00") {
		if f = strings.TrimPrefix(f, "\n"); f != "" && !slices.Contains(files, f) {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		return true, nil
	}
	res, err := git.Capture(ctx, nil, append([]string{"diff", "--quiet", head, ref, "--"}, files...)...)
	return res.OK, err
}

// Released finds the worktree under .worktrees/ that bay undock left, with no state file, by its branch or name.
func (c *Checkouts) Released(ctx context.Context, arg string) (Checkout, bool, error) {
	blocks, err := c.listed(ctx)
	if err != nil {
		return Checkout{}, false, err
	}
	for _, block := range blocks {
		m, b := worktreeLine.FindStringSubmatch(block), branchLine.FindStringSubmatch(block)
		if m == nil || b == nil || !strings.HasPrefix(m[1], filepath.Join(c.main, ".worktrees")+"/") {
			continue
		}
		if info, err := os.Stat(m[1]); err != nil || !info.IsDir() || prunableLine.MatchString(block) {
			continue
		}
		state, err := StateOf(ctx, m[1])
		if err != nil {
			continue
		}
		if data, err := state.Read(); err != nil || data != nil {
			continue
		}
		checkout := Checkout{Path: m[1], Branch: b[1], Created: b[1], Dock: NoDock, Brought: state.KeptBrought()}
		if checkout.Is(arg) {
			return checkout, true, nil
		}
	}
	return Checkout{}, false, ctx.Err()
}
