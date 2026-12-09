package bay

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/git"
)

// Target is where bay dock puts the worktree of a branch: a new Path under .worktrees/, or, with Adopt, the worktree
// that has the branch checked out already
type Target struct {
	Path  string
	Adopt bool
}

// AlreadyDockedError is a branch whose worktree bay docked already, at Path
type AlreadyDockedError struct {
	Branch, Path string
}

func (docked AlreadyDockedError) Error() string {
	return fmt.Sprintf("%s is already docked at %s. Run bay start %s", docked.Branch, docked.Path, docked.Branch)
}

// Target finds where bay dock puts the worktree of branch, or where bay reset rebuilds reset. It fails on no Compose
// file, a bad branch name, a worktree bay docked or with its own override, and a path taken
func (hangar *Hangar) Target(ctx context.Context, branch string, reset *Dock) (Target, error) {
	files := hangar.Repo.ComposeFiles()
	if files.File() == "" {
		return Target{}, config.Error{Message: "no Compose file in " + hangar.Repo.MainPath}
	}

	if reset != nil {
		return Target{Path: reset.Path, Adopt: true}, nil
	}

	valid, err := hangar.Repo.ValidBranch(ctx, branch)
	if err != nil {
		return Target{}, err
	}
	if !valid {
		return Target{}, Error{Message: branch + " is not a valid branch name"}
	}

	holder, err := hangar.Repo.Holder(ctx, branch)
	if err != nil {
		return Target{}, err
	}
	if holder != "" && holder != hangar.Repo.MainPath {
		return adoptable(ctx, branch, hangar.Repo.In(holder), filepath.Join(holder, files.Override()))
	}

	path := filepath.Join(hangar.Repo.MainPath, ".worktrees", hangar.ProjectOf(branch))
	if _, err := os.Stat(path); err == nil {
		return Target{}, Error{Message: fmt.Sprintf("%s exists. Run bay undock %s --remove-worktree, or pick another branch",
			path, branch)}
	}

	return Target{Path: path}, nil
}

// adoptable gives the worktree holder for bay dock to adopt, unless bay docked it already or it has its own override,
// which would win over the one bay writes or make bay write through a symlink into a tracked file
func adoptable(ctx context.Context, branch string, worktree git.Worktree, override string) (Target, error) {
	holder := worktree.Path
	stateFile, err := StateFileOf(ctx, worktree)
	if err != nil {
		return Target{}, err
	}

	data, err := stateFile.Read()
	if err != nil {
		return Target{}, err
	}
	if data != nil {
		return Target{}, AlreadyDockedError{Branch: branch, Path: holder}
	}

	if _, err := os.Lstat(override); !errors.Is(err, fs.ErrNotExist) {
		return Target{}, Error{Message: fmt.Sprintf("%s exists, and bay writes its own. Remove it, then run bay dock %s again",
			override, branch)}
	}

	return Target{Path: holder, Adopt: true}, nil
}

// PickRef gives the ref bay dock checks out for branch at path and what git worktree add makes of it: the local
// branch, then the one of origin, then a new branch from the base. For bay reset, the commit reset has
func (hangar *Hangar) PickRef(ctx context.Context, branch, path string, reset *Dock) (string, git.NewWorktree, error) {
	if reset != nil {
		head, err := reset.Head(ctx)

		return head, git.NewWorktree{}, err
	}

	repo := hangar.Repo
	if ok, err := repo.IsRef(ctx, "refs/heads/"+branch); err != nil || ok {
		return branch, git.NewWorktree{Path: path, Branch: branch}, err
	}

	origin := "origin/" + branch
	if ok, err := repo.IsRef(ctx, "refs/remotes/"+origin); err != nil || ok {
		return origin, git.NewWorktree{Path: path, Branch: branch, Start: origin, Track: true}, err
	}

	base, err := repo.DefaultRef(ctx, hangar.Config.Base)
	if err != nil {
		return "", git.NewWorktree{}, Exit1(err)
	}

	return base, git.NewWorktree{Path: path, Branch: branch, Start: base}, nil
}
