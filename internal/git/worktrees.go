package git

import (
	"context"
	"regexp"
	"strings"
)

// The worktrees of the repo: the list git keeps, and adding or removing one.

// NewWorktree is what git worktree add checks out at Path: Branch as it is, or, when Start is set, a new Branch
// from Start that tracks it when Track is set
type NewWorktree struct {
	Path   string
	Branch string
	Start  string
	Track  bool
}

// NewBranch says git worktree add creates Branch
func (worktree NewWorktree) NewBranch() bool {
	return worktree.Start != ""
}

// args are the arguments of git worktree add that check out the worktree
func (worktree NewWorktree) args() []string {
	if !worktree.NewBranch() {
		return []string{worktree.Path, worktree.Branch}
	}

	track := "--no-track"
	if worktree.Track {
		track = "--track"
	}

	return []string{track, "-b", worktree.Branch, worktree.Path, worktree.Start}
}

// AddWorktree runs git worktree add -q for worktree
func (repo Repo) AddWorktree(ctx context.Context, worktree NewWorktree) error {
	_, err := repo.In(repo.MainPath).Run(ctx, append([]string{"worktree", "add", "-q"}, worktree.args()...)...)

	return err
}

// RemoveWorktree runs git worktree remove, with --force when force is set.
func (repo Repo) RemoveWorktree(ctx context.Context, path string, force bool) error {
	args := []string{"worktree", "remove", path}
	if force {
		args = []string{"worktree", "remove", "--force", path}
	}

	_, err := repo.In(repo.MainPath).Run(ctx, args...)

	return err
}

// Holder returns the path of the worktree that has branch checked out, main included, or "". git worktree add refuses
// such a branch. In a submodule git names main by its git dir, so main is MainPath.
func (repo Repo) Holder(ctx context.Context, branch string) (string, error) {
	worktrees, err := repo.Worktrees(ctx)
	if err != nil {
		return "", err
	}

	for i, worktree := range worktrees {
		if worktree.Branch != branch {
			continue
		}

		if i == 0 {
			return repo.MainPath, nil
		}

		return worktree.Path, nil
	}

	return "", nil
}

// Worktrees returns the worktrees of the repo, main first.
func (repo Repo) Worktrees(ctx context.Context) ([]Worktree, error) {
	out, err := repo.In(repo.MainPath).Run(ctx, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}

	var worktrees []Worktree
	for _, block := range strings.Split(out, "\n\n") {
		if worktree, ok := parseWorktree(block); ok {
			worktree.environ = repo.env
			worktrees = append(worktrees, worktree)
		}
	}

	return worktrees, nil
}

// The lines of one block of git worktree list --porcelain.
var (
	worktreeLine = regexp.MustCompile(`(?m)^worktree (.+)$`)
	branchLine   = regexp.MustCompile(`(?m)^branch refs/heads/(.+)$`)
	headLine     = regexp.MustCompile(`(?m)^HEAD ([0-9a-f]+)$`)
	detachedLine = regexp.MustCompile(`(?m)^detached$`)
	prunableLine = regexp.MustCompile(`(?m)^prunable`)
)

// parseWorktree reads one porcelain block. A block with no worktree line, such as the empty one at the end, is no
// worktree.
func parseWorktree(block string) (Worktree, bool) {
	match := worktreeLine.FindStringSubmatch(block)
	if match == nil {
		return Worktree{}, false
	}

	return Worktree{
		Path:     match[1],
		Branch:   submatch(branchLine, block),
		Commit:   submatch(headLine, block),
		Detached: detachedLine.MatchString(block),
		Prunable: prunableLine.MatchString(block),
	}, true
}

// submatch returns the first group of pattern in block, or "".
func submatch(pattern *regexp.Regexp, block string) string {
	if match := pattern.FindStringSubmatch(block); match != nil {
		return match[1]
	}

	return ""
}
