package git

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

// The refs and branches of the repo, which every worktree shares.

// Fetch runs git fetch origin, so the branches of origin are there to pick from. prune drops the ones origin deleted.
func (repo Repo) Fetch(ctx context.Context, prune bool) error {
	args := []string{"fetch", "origin"}
	if prune {
		args = []string{"fetch", "--prune", "origin"}
	}
	_, err := repo.In(repo.MainPath).Run(ctx, args...)
	return err
}

// DefaultRef gives the base of a new branch as origin/<name>, from base or origin/HEAD.
func (repo Repo) DefaultRef(ctx context.Context, base string) (string, error) {
	ref := "origin/HEAD"
	if base != "" {
		ref = "origin/" + base
	}
	result, err := repo.In(repo.MainPath).Capture(ctx, "rev-parse", "--abbrev-ref", "--verify", "-q", ref)
	if err != nil {
		return "", err
	}
	if result.OK {
		return strings.TrimSpace(result.Out), nil
	}
	why := ""
	if stderr := strings.TrimSpace(result.Err); stderr != "" {
		why = ": " + stderr
	}
	return "", fmt.Errorf("cannot read %s%s. Set base, or run git remote set-head origin --auto", ref, why)
}

// IsRef says whether ref names a commit.
func (repo Repo) IsRef(ctx context.Context, ref string) (bool, error) {
	return repo.ok(ctx, "rev-parse", "--verify", "-q", ref)
}

// ValidBranch says whether git takes name as the name of a branch.
func (repo Repo) ValidBranch(ctx context.Context, name string) (bool, error) {
	return repo.ok(ctx, "check-ref-format", "--branch", name)
}

// Tracks says whether ref commits file.
func (repo Repo) Tracks(ctx context.Context, ref, file string) (bool, error) {
	out, err := repo.In(repo.MainPath).Read(ctx, "ls-tree", "--name-only", ref, "--", file)
	return out != "", err
}

// Export writes the tracked files of ref to dir/tree through a throwaway index, so the repo stays as it is.
// checkout-index writes every tracked file, where git archive would drop those marked export-ignore.
func (repo Repo) Export(ctx context.Context, ref, dir string) (string, error) {
	tree := filepath.Join(dir, "tree")
	index := repo.In(repo.MainPath)
	index.Env = []string{"GIT_INDEX_FILE=" + filepath.Join(dir, "index")}
	for _, args := range [][]string{{"read-tree", ref}, {"checkout-index", "--all", "--prefix=" + tree + "/"}} {
		if _, err := index.Run(ctx, args...); err != nil {
			return "", err
		}
	}
	return tree, nil
}

// Branches gives the local branches, then those of origin by their name on origin, each name once
func (repo Repo) Branches(ctx context.Context) ([]string, error) {
	refs, err := repo.In(repo.MainPath).Read(ctx, "for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes/origin")
	if err != nil {
		return nil, err
	}
	var out []string
	seen := map[string]bool{"HEAD": true}
	for _, ref := range strings.Fields(refs) {
		name, ok := strings.CutPrefix(ref, "refs/heads/")
		if !ok {
			name = strings.TrimPrefix(ref, "refs/remotes/origin/")
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out, nil
}

func (repo Repo) ok(ctx context.Context, args ...string) (bool, error) {
	result, err := repo.In(repo.MainPath).Capture(ctx, args...)
	return result.OK, err
}

// DeleteBranch runs git branch -d, or -D with force, and returns what git printed. A refusal is an Error.
func (repo Repo) DeleteBranch(ctx context.Context, branch string, force bool) (string, error) {
	flag := "-d"
	if force {
		flag = "-D"
	}

	return repo.In(repo.MainPath).Read(ctx, "branch", flag, branch)
}
