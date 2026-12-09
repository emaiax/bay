package step

import (
	"cmp"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/worktree"
)

// CargoBringFiles links (share) or copies (copy) each entry of files from main into the worktree, and a pair from its
// source. CargoRewriteFiles writes the dotenv files.
type CargoBringFiles struct{}

func (CargoBringFiles) Label() string { return "cargo bring files" }

var past = map[string]string{"skip": "skipped", "keep": "kept", "share": "linked", "copy": "copied"}

// Run lists each file under the step, tagged with what it got: [linked] or [copied] from main, [kept], or [skipped] with
// the reason. A copied pair that reads its source from the worktree says so.
func (s CargoBringFiles) Run(ctx context.Context, st *bay.State) error {
	var lines []string
	fromMain := false
	hashes := map[string]string{}
	err := eachFile(ctx, st, func(f bringFile, verb, reason string) error {
		line := "[" + past[verb] + "] " + f.label()
		switch {
		case reason == "":
			if err := place(st, f, verb); err != nil {
				return err
			}
			if err := hashed(hashes, st, f.name, verb); err != nil {
				return err
			}
			if strings.HasPrefix(f.from, st.Stack.Tree+string(filepath.Separator)) {
				line += " from the worktree"
			} else if verb != "keep" {
				fromMain = true
			}
		case verb != "keep":
			line += ": " + reason
		}
		lines = append(lines, line)
		return nil
	})
	if len(lines) > 0 {
		// The summary says where the files came from, by the branch of the main checkout, when one came from there.
		summary := ""
		if fromMain {
			branch := "main"
			if main, err := st.Workspace.Checkouts().Main(ctx); err == nil {
				branch = cmp.Or(main.Branch, main.DetachedAt, branch)
			}
			summary = "from " + bay.Name(branch) + " to dock " + bay.Name(st.Stack.Checkout.Name())
		}
		st.Workspace.Log.List(s.Label(), summary, "", lines)
	}
	// The copies placed before a failure keep their hash too.
	if recordErr := recordBrought(ctx, st, hashes); err == nil {
		err = recordErr
	}
	return err
}

// hashed records the hash of a file the cargo copied. A link needs none: bay undock reads its target.
func hashed(hashes map[string]string, st *bay.State, name, verb string) error {
	if verb != "copy" {
		return nil
	}
	h, err := fileHash(filepath.Join(st.Stack.Path(), name))
	if err != nil {
		return bay.Errorf("hash of the copy %s: %v. Run bay reset once it reads", name, err)
	}
	hashes[name] = h
	return nil
}

// recordBrought writes the hashes into the state file, for bay undock to tell a copy the user changed. A file this run
// did not copy keeps the hash it had, from the state file or, after bay reset rewrote it, from the checkout before:
// bay reset keeps a file the worktree has already. A hash of a file that is gone or is now a link goes.
func recordBrought(ctx context.Context, st *bay.State, copied map[string]string) error {
	state, err := worktree.StateOf(ctx, st.Stack.Path())
	if err != nil {
		return err
	}
	data, err := state.Read()
	if err != nil || data == nil {
		return err
	}
	before := st.Stack.Checkout.Brought
	if before == nil && st.Reset != nil {
		before = st.Reset.Brought
	}
	brought := map[string]string{}
	for name, h := range before {
		if info, err := os.Lstat(filepath.Join(st.Stack.Path(), name)); err == nil && info.Mode().IsRegular() {
			brought[name] = h
		}
	}
	maps.Copy(brought, copied)
	data.Brought = brought
	st.Stack.Checkout.Brought = brought
	if err := state.Write(*data); err != nil {
		return bay.Errorf("write the hashes of the copies into %s: %v. bay undock compares them with main instead", state.Path, err)
	}
	return nil
}

// fileHash is the sha256 of a file, as the state file keeps it.
func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close() //nolint:errcheck // a read-only file
	h := sha256.New()
	// A copy can be a dump of gigabytes: it streams.
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("sha256:%x", h.Sum(nil)), nil
}

func (CargoBringFiles) DryRun(ctx context.Context, st *bay.State) error {
	copies := 0
	err := eachFile(ctx, st, func(f bringFile, verb, reason string) error {
		if reason != "" {
			reason = ": " + reason
		} else if verb == "copy" {
			copies++
		}
		st.Workspace.Log.Plan("would " + verb + " " + f.label() + reason)
		return nil
	})
	if err == nil && copies > 0 {
		st.Workspace.Log.Plan("would record the hash of " + bay.Plain(bay.Counted(copies, "copied file")) + " in the state file")
	}
	return err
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
