package git

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Worktree is main or a linked worktree, as git calls them, and runs git there as git -C Path. No other code runs git.
// Repo.Worktrees fills Branch, Commit, Detached and Prunable, as git worktree list showed them. Repo.In and Repo.Own
// give the environment of the repo to its git: In alone sets only Path, and its git runs with no variables
type Worktree struct {
	Path     string   // the directory git runs in
	Env      []string // KEY=value variables for this git only, such as GIT_INDEX_FILE
	Branch   string   // "" on a detached HEAD
	Commit   string   // the full commit of HEAD
	Detached bool
	Prunable bool // deleted by hand: git keeps its entry until git worktree prune

	environ []string // the environment of bay as KEY=value, from Repo.In, Find, Toplevel or Current
}

// DetachedAt returns the short commit of a detached HEAD, as bay ls shows it, and "" on a branch
func (worktree Worktree) DetachedAt() string {
	if !worktree.Detached {
		return ""
	}

	return worktree.Commit[:min(len(worktree.Commit), 7)]
}

// In returns the Worktree at dir.
func In(dir string) Worktree { return Worktree{Path: dir} }

// Read runs git and returns its output, trimmed.
func (worktree Worktree) Read(ctx context.Context, args ...string) (string, error) {
	out, err := worktree.Run(ctx, args...)

	return strings.TrimSpace(out), err
}

// Run runs git and returns its output. A git that fails returns an Error.
func (worktree Worktree) Run(ctx context.Context, args ...string) (string, error) {
	result, err := worktree.Capture(ctx, args...)
	if err != nil {
		return "", err
	}

	if !result.OK {
		return "", Error{Args: args, Result: result}
	}

	return result.Out, nil
}

// Capture runs git and returns a Result, also when git fails, for callers that read the failure themselves.
// The error is for a git that did not run to the end.
func (worktree Worktree) Capture(ctx context.Context, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", worktree.Path}, args...)...)
	// Never nil: a nil Env would hand git the environment of the process instead of the one it was given
	cmd.Env = append(withoutLocalEnv(slices.Clone(worktree.environ)), worktree.Env...)
	if cmd.Env == nil {
		cmd.Env = []string{}
	}

	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr

	if err := notRun(ctx, cmd.Run(), args); err != nil {
		return Result{}, err
	}

	code := cmd.ProcessState.ExitCode()

	return Result{Out: out.String(), Err: stderr.String(), OK: code == 0, Code: code}, nil
}

// The state of the worktree: its HEAD, its changes, and whether its branch holds work no remote has.

// Head returns the commit HEAD points at.
func (worktree Worktree) Head(ctx context.Context) (string, error) {
	return worktree.Read(ctx, "rev-parse", "HEAD")
}

// IsDetached says HEAD names no branch. A path where git finds no HEAD counts as detached too: no branch to switch to
func (worktree Worktree) IsDetached(ctx context.Context) bool {
	_, err := worktree.Run(ctx, "symbolic-ref", "-q", "HEAD")

	return err != nil
}

// CurrentBranch asks git for the branch checked out now, "" on a detached HEAD.
func (worktree Worktree) CurrentBranch(ctx context.Context) (string, error) {
	return worktree.Read(ctx, "branch", "--show-current")
}

// GitDir returns the git dir of the worktree, which is its own for a linked worktree.
func (worktree Worktree) GitDir(ctx context.Context) (string, error) {
	if dir, ok := worktree.readGitDir(); ok {
		return dir, nil
	}

	result, err := worktree.Capture(ctx, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}

	if !result.OK {
		return "", fmt.Errorf("%s: %s", worktree.Path, strings.TrimSpace(result.Err))
	}

	return strings.TrimSpace(result.Out), nil
}

// readGitDir reads the git dir from .git with no process: the directory itself in main, or the gitdir line of the file
// in a linked worktree. It resolves links as rev-parse --absolute-git-dir does, and says false when git must answer
func (worktree Worktree) readGitDir() (string, bool) {
	dotGit := filepath.Join(worktree.Path, ".git")
	info, err := os.Lstat(dotGit)
	if err != nil {
		return "", false
	}

	dir := dotGit
	if !info.IsDir() {
		data, err := os.ReadFile(dotGit)
		line, found := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir: ")
		if err != nil || !found || strings.Contains(line, "\n") {
			return "", false
		}
		dir = line
		if !filepath.IsAbs(dir) {
			// git resolves a relative gitdir from the real worktree, before any .. of it
			base, err := filepath.EvalSymlinks(worktree.Path)
			if err != nil {
				return "", false
			}
			dir = filepath.Join(base, dir)
		}
	}

	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", false
	}

	return real, true
}

// Ignored reports whether git ignores name in the worktree. A failure of check-ignore itself is an error.
func (worktree Worktree) Ignored(ctx context.Context, name string) (bool, error) {
	result, err := worktree.Capture(ctx, "check-ignore", "-q", "--", name)
	if err != nil {
		return false, err
	}

	switch result.Code {
	case 0, 1:
		return result.Code == 0, nil
	}

	return false, fmt.Errorf("git check-ignore %s: %s", name, strings.TrimSpace(result.Err))
}

// Changes returns the output of git status --porcelain, empty when the worktree is clean.
func (worktree Worktree) Changes(ctx context.Context) (string, error) {
	return worktree.Run(ctx, "status", "--porcelain")
}

// Files returns the paths git status lists: each untracked file, and each tracked file that changed. git ends each
// path with NUL and writes it as it is, so no name needs unquoting.
func (worktree Worktree) Files(ctx context.Context) (untracked, changed []string, err error) {
	result, err := worktree.Capture(ctx, "status", "--porcelain", "-z", "--untracked-files=all", "--no-renames")
	if err != nil {
		return nil, nil, err
	}

	if !result.OK {
		return nil, nil, fmt.Errorf("git status in %s: %s", worktree.Path, strings.TrimSpace(result.Err))
	}

	for _, entry := range strings.Split(result.Out, "\x00") {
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

// Unpushed returns the commits of HEAD that no remote has, one line each.
func (worktree Worktree) Unpushed(ctx context.Context) (string, error) {
	return worktree.UnpushedSince(ctx, "")
}

// UnpushedSince returns the commits of HEAD since base that no remote has, one line each. With a base, it lists the
// commits of the branch alone, even in a repo with no remote.
func (worktree Worktree) UnpushedSince(ctx context.Context, base string) (string, error) {
	head, err := worktree.Head(ctx)
	if err != nil {
		return "", err
	}

	args := []string{"log", "--oneline", head, "--not", "--remotes"}
	if base != "" {
		args = append(args, base)
	}

	return worktree.Run(ctx, args...)
}

// MergedInto reports whether ref, the default branch, holds the work of branch, which started at base. Either the
// branch was pushed to its own upstream and merged, or it was squash merged: its upstream is gone, and every file one
// of its commits touched is as in ref.
func (worktree Worktree) MergedInto(ctx context.Context, ref, branch, base string) (bool, error) {
	if branch == "" {
		return false, nil
	}

	// One for-each-ref gives both: the upstream, and [gone] once the remote deleted it
	tracking, err := worktree.Read(ctx, "for-each-ref", "--format=%(upstream:short)%09%(upstream:track)", "refs/heads/"+branch)
	if err != nil {
		return false, err
	}
	upstream, track, _ := strings.Cut(tracking, "\t")
	// A branch with no upstream is no merged one, even with no commit yet: HEAD is read only past that point
	if upstream == "" {
		return false, nil
	}

	head, err := worktree.Head(ctx)
	if err != nil {
		return false, err
	}

	if ok, err := worktree.merged(ctx, ref, upstream, base, head); ok || err != nil {
		return ok, err
	}

	if track != "[gone]" {
		return false, nil
	}

	return worktree.squashed(ctx, ref, head)
}

// merged reports whether ref holds head, for a branch with commits since base that has an upstream other than ref
func (worktree Worktree) merged(ctx context.Context, ref, upstream, base, head string) (bool, error) {
	if base == "" || upstream == "" || upstream == ref {
		return false, nil
	}

	if count, err := worktree.Read(ctx, "rev-list", "--count", base+".."+head); count == "0" || err != nil {
		return false, err
	}

	result, err := worktree.Capture(ctx, "merge-base", "--is-ancestor", head, ref)

	return result.OK, err
}

// squashed reports whether every file a commit of head touched since it forked from ref is as in ref
func (worktree Worktree) squashed(ctx context.Context, ref, head string) (bool, error) {
	fork, err := worktree.Capture(ctx, "merge-base", head, ref)
	if err != nil || !fork.OK {
		return false, err
	}

	// Every path a commit touched, not the net diff: a file added, squash merged, then deleted nets to nothing, yet
	// the deletion is not in ref. --no-renames lists both sides.
	out, err := worktree.Run(ctx, "log", "--no-renames", "--name-only", "-z", "--format=", strings.TrimSpace(fork.Out)+".."+head)
	if err != nil {
		return false, err
	}

	var files []string
	seen := map[string]bool{}
	for file := range strings.SplitSeq(out, "\x00") {
		if file = strings.TrimPrefix(file, "\n"); file != "" && !seen[file] {
			seen[file] = true
			files = append(files, file)
		}
	}

	if len(files) == 0 {
		return true, nil
	}

	result, err := worktree.Capture(ctx, append([]string{"diff", "--quiet", head, ref, "--"}, files...)...)

	return result.OK, err
}
