package step

import (
	"cmp"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/cargo"
)

// CargoBringFiles links (share) or copies (copy) each entry of files from main into the worktree, and a pair from its
// source. CargoRewriteFiles writes the dotenv files.
type CargoBringFiles struct{}

func (CargoBringFiles) Label() string { return "cargo bring files" }

var past = map[string]string{"skip": "skipped", "keep": "kept", "share": "linked", "copy": "copied"}

// Run lists each file under the step: linked or copied from the branch of main, kept, or skipped with the reason.
func (s CargoBringFiles) Run(ctx context.Context, st *bay.State) error {
	var lines []string
	branch := ""
	err := eachFile(ctx, st, func(f bringFile, verb, reason string) error {
		line := past[verb] + " " + f.label()
		switch {
		case reason == "":
			if err := place(st, f, verb); err != nil {
				return err
			}
			if branch == "" {
				main, err := st.Workspace.Checkouts().Main(ctx)
				if err != nil {
					return err
				}
				branch = cmp.Or(main.Branch, "main")
			}
			// A copied pair reads its source from the worktree when the branch has it.
			from := branch
			if strings.HasPrefix(f.from, st.Stack.Tree+string(filepath.Separator)) {
				from = "the worktree"
			}
			line += " from " + from
		case verb == "keep":
			line += " in the worktree"
		default:
			line += ": " + reason
		}
		lines = append(lines, line)
		return nil
	})
	if len(lines) > 0 {
		st.Workspace.Log.List(s.Label(), "", "", lines)
	}
	return err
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

func place(st *bay.State, f bringFile, mode string) error {
	to := filepath.Join(st.Stack.Path(), f.name)
	if err := os.MkdirAll(filepath.Dir(to), 0o777); err != nil {
		return err
	}
	if mode == "share" {
		return os.Symlink(f.from, to)
	}
	return copyFile(f.from, to)
}

// copyFile copies a file with its mode and times, as FileUtils.cp with preserve does.
func copyFile(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close() //nolint:errcheck // a read-only file
	info, err := src.Stat()
	if err != nil {
		return err
	}
	dst, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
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
	if err := os.Chmod(to, info.Mode().Perm()); err != nil {
		return err
	}
	return os.Chtimes(to, info.ModTime(), info.ModTime())
}
