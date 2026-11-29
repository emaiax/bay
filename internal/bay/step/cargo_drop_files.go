package step

import (
	"context"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/cargo"
)

// CargoDropFiles removes, for bay reset, the files of the worktree whose item changes mode, so CargoBringFiles brings
// them again in the new mode: a link of share becomes a copy, and the other way round. It reads the stack before the
// reset, whose modes placed them. Dotenv files are left to CargoRewriteFiles.
type CargoDropFiles struct{}

func (CargoDropFiles) Label() string { return "cargo drop files" }

func (s CargoDropFiles) Run(ctx context.Context, st *bay.State) error {
	return eachChangedFile(ctx, st, func(_, name, why string) error {
		if err := inWorktree(st, name, func(root *os.Root) error { return root.Remove(name) }); err != nil {
			return err
		}
		st.Say(s, name+": "+why)
		return nil
	})
}

func (CargoDropFiles) DryRun(ctx context.Context, st *bay.State) error {
	return eachChangedFile(ctx, st, func(_, name, why string) error {
		st.Workspace.Log.Plan("would remove " + name + ": " + why)
		return nil
	})
}

// eachChangedFile gives each file in the worktree of an item that moves between share and copy, with the move, when
// CargoBringFiles brings it again in the new mode. A new item, a move to or from skip, and a file whose source the new
// mode cannot read keep the file.
func eachChangedFile(ctx context.Context, st *bay.State, yield func(path, name, why string) error) error {
	return eachFile(ctx, st, func(f bringFile, _, _ string) error {
		was, _ := st.Stack.Checkout.Modes.Get(f.id)
		now, _ := st.Modes.Get(f.id)
		path := filepath.Join(st.Stack.Path(), f.name)
		if was == now || !placed(was) || !placed(now) || !lexists(path) {
			return nil
		}
		ok, err := brings(st, f, now)
		if err != nil || !ok {
			return err
		}
		return yield(path, f.name, f.id+" goes from "+was+" to "+now)
	})
}

func placed(mode string) bool { return mode == "share" || mode == "copy" }

// brings says whether CargoBringFiles finds the source of f in mode: main for share, and the worktree first for the
// source of a pair in copy.
func brings(st *bay.State, f bringFile, mode string) (bool, error) {
	main := st.Workspace.Repo.Main
	if f.source == "" {
		return lexists(filepath.Join(main, f.name)), nil
	}
	dirs := []string{main}
	if mode == "copy" {
		dirs = []string{st.Stack.Path(), main}
	}
	from, err := cargo.Source(f.source, dirs...)
	return from != "", err
}
