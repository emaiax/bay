package step

import (
	"bytes"
	"cmp"
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
)

// WorktreeCheckSafe keeps bay undock off main and refuses, under --remove-worktree, a worktree with work. It marks for
// removal a worktree bay dock created, and keeps any branch bay dock did not create.
type WorktreeCheckSafe struct{ pipeline.ReadOnly }

func (WorktreeCheckSafe) Label() string { return "worktree check safe" }

func (WorktreeCheckSafe) Run(ctx context.Context, st *bay.State) error {
	checkout := st.Stack.Checkout
	if checkout.Main() {
		return bay.Error{Message: "bay undock never removes main"}
	}
	if owns := checkout.Owns; owns != nil {
		switch {
		case !owns.Branch:
			st.KeepBranch = "it was there before bay dock"
		case checkout.Branch != checkout.Created:
			st.KeepBranch = "bay dock created " + checkout.Created + ", not it"
		}
		// Without a flag, WorktreeRemove checks for work once the hooks and the containers wrote theirs, --force or not.
		st.Owned = !st.Worktree && !st.Keep && owns.Worktree

	}
	if st.Worktree && !st.Force || st.Owned {
		// A config the check cannot read stops bay here, before anything changes.
		kind, list, err := work(ctx, st)
		if err != nil {
			return err
		}
		if kind != "" && !st.Owned {
			return bay.Errorf("%s has %s:\n%s", cmp.Or(checkedOut(checkout), "the worktree on a detached HEAD"), kind, list)
		}
	}
	if st.DryRun {
		st.Workspace.Log.Plan("dry run: nothing removed")
	}
	return nil
}

// work is what removing the worktree loses, by kind and list: a changed tracked file, an untracked file not as the cargo
// brought it, then a commit since the base that no remote has, unless prune found the branch merged.
func work(ctx context.Context, st *bay.State) (kind, list string, err error) {
	checkout := st.Stack.Checkout
	untracked, changed, err := checkout.Files(ctx)
	if err != nil {
		return "", "", err
	}
	if len(untracked) > 0 {
		from := map[string]string{}
		err := eachFile(ctx, st, func(f bringFile, _, _ string) error {
			if f.from != "" {
				from[f.name] = f.from
			}
			return nil
		})
		if err != nil {
			return "", "", err
		}
		override := st.Workspace.ComposeFiles().Override()
		for _, name := range untracked {
			if name != override && !brought(filepath.Join(checkout.Path, name), from[name], checkout.Brought[name]) {
				changed = append(changed, name)
			}
		}
	}
	if len(changed) > 0 {
		return "uncommitted changes", strings.Join(changed, "\n"), nil
	}
	if st.Merged {
		return "", "", nil
	}
	var unpushed string
	if checkout.Base != "" {
		unpushed, err = checkout.UnpushedSince(ctx, checkout.Base)
	} else {
		unpushed, err = checkout.Unpushed(ctx)
	}
	if err != nil || unpushed == "" {
		return "", "", err
	}
	return "commits on no remote", unpushed, nil
}

// brought says whether the file at path is as the cargo brought it: a link to source, a copy with the hash bay dock
// recorded, or the same bytes as source, which main may hold now. A file with none of them is the user's.
func brought(path, source, hash string) bool {
	if link, err := os.Readlink(path); err == nil {
		return source != "" && link == source
	}
	if hash != "" {
		if got, err := fileHash(path); err == nil && got == hash {
			return true
		}
	}
	if source == "" {
		return false
	}
	got, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	want, err := os.ReadFile(source)
	return err == nil && bytes.Equal(got, want)
}
