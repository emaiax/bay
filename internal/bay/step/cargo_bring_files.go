package step

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/cargo"
)

// CargoBringFiles links (share) or copies (copy) each entry of files from main into the worktree, and a pair from its
// source. CargoRewriteFiles writes the dotenv files.
type CargoBringFiles struct{}

func (CargoBringFiles) Label() string { return "cargo bring files" }

var past = map[string]string{"skip": "skipped", "keep": "kept", "share": "linked", "copy": "copied"}

func (s CargoBringFiles) Run(ctx context.Context, st *bay.State) error {
	return eachFile(ctx, st, func(f bringFile, verb, reason string) error {
		if reason == "" {
			if err := place(st, f, verb); err != nil {
				return err
			}
		} else {
			reason = ": " + reason
		}
		st.Say(s, past[verb]+" "+f.label()+reason)
		return nil
	})
}

func (CargoBringFiles) DryRun(ctx context.Context, st *bay.State) error {
	return eachFile(ctx, st, func(f bringFile, verb, reason string) error {
		if reason != "" {
			reason = ": " + reason
		}
		st.Workspace.Log.Plan("would " + verb + " " + f.label() + reason)
		return nil
	})
}

// bringFile is one file of the item id that the worktree gets as name, read from the path from. source is the name of
// from, when a pair changes it.
type bringFile struct{ id, name, source, from string }

func (f bringFile) label() string {
	if f.source != "" {
		return f.name + " (from " + f.source + ")"
	}
	return f.name
}

// eachFile gives each file with its verdict: share, copy, or skip and keep with the reason. Under --dry-run, the tree
// is the export of the ref.
func eachFile(ctx context.Context, st *bay.State, yield func(f bringFile, verb, reason string) error) error {
	main := st.Workspace.Repo.Main
	for _, item := range st.Stack.Cargo("files") {
		if item.Dotenv {
			continue
		}
		for n, name := range item.Names {
			var files []bringFile
			if item.Paired(n) {
				f, err := pairFile(ctx, st, item, n)
				if err != nil {
					return err
				}
				if f.from == "" {
					reason := "not in main"
					if item.Mode == "copy" {
						reason = "not in the worktree or main"
					}
					if err := yield(f, "skip", reason); err != nil {
						return err
					}
					continue
				}
				files = []bringFile{f}
			} else {
				names, err := cargo.Files(main, name)
				if err != nil {
					return err
				}
				for _, name := range names {
					files = append(files, bringFile{id: item.ID, name: name, from: filepath.Join(main, name)})
				}
			}
			if len(files) == 0 {
				reason := "not in main"
				if cargo.IsGlob(name) {
					reason = "no match in main"
				}
				if err := yield(bringFile{id: item.ID, name: name}, "skip", reason); err != nil {
					return err
				}
			}
			for _, f := range files {
				_, target := os.Stat(f.from)
				verb, reason := cargo.Placement(item.Mode, lexists(filepath.Join(st.Stack.Tree, f.name)), target == nil)
				if err := yield(f, verb, reason); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// pairFile gives the file at index n of an item that changes its name. copy reads the source of the worktree when it
// has one, so a tracked source comes from the branch; share links to the one of main. from is "" when neither has it.
func pairFile(ctx context.Context, st *bay.State, item bay.Item, n int) (bringFile, error) {
	f := bringFile{id: item.ID, name: item.Names[n], source: item.Sources[n]}
	if err := pairTarget(ctx, st, f.name); err != nil {
		return bringFile{}, err
	}
	dirs := []string{st.Workspace.Repo.Main}
	if item.Mode == "copy" {
		dirs = []string{st.Stack.Tree, st.Workspace.Repo.Main}
	}
	var err error
	f.from, err = cargo.Source(f.source, dirs...)
	return f, err
}

func lexists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// inWorktree runs write on the root of the worktree, which refuses a path that leaves it through a link, as a directory
// that the branch versions as a link out of the worktree. The error names the file.
func inWorktree(st *bay.State, name string, write func(root *os.Root) error) error {
	root, err := os.OpenRoot(st.Stack.Path())
	if err != nil {
		return err
	}
	defer root.Close() //nolint:errcheck // the error of the write is the one to report
	if err := write(root); err != nil {
		return fmt.Errorf("files: cannot write %s in the worktree: %w", name, err)
	}
	return nil
}

func place(st *bay.State, f bringFile, mode string) error {
	return inWorktree(st, f.name, func(root *os.Root) error {
		if err := root.MkdirAll(filepath.Dir(f.name), 0o777); err != nil {
			return err
		}
		if mode == "share" {
			return root.Symlink(f.from, f.name)
		}
		return copyFile(root, f.from, f.name)
	})
}

// copyFile copies a file into root with its mode and times, as FileUtils.cp with preserve does. It creates a new file:
// CargoBringFiles keeps one that is already there.
func copyFile(root *os.Root, from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close() //nolint:errcheck // a read-only file
	info, err := src.Stat()
	if err != nil {
		return err
	}
	dst, err := root.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close() //nolint:errcheck // the copy error is the one to report
		return err
	}
	if err := dst.Close(); err != nil {
		return err
	}
	if err := root.Chmod(to, info.Mode().Perm()); err != nil {
		return err
	}
	return root.Chtimes(to, info.ModTime(), info.ModTime())
}
