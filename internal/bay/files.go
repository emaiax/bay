package bay

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
)

// File is one file the cargo brings into the dock, and what bay dock does with it. With files: [.tool-versions] in
// mode share, and a pair {source: .env.example, target: .env.local} in mode copy:
//
//	File{ID: "tools", Name: ".tool-versions", From: "/src/shop/.tool-versions", Verb: "share"}
//	File{ID: "env", Name: ".env.local", Source: ".env.example", From: "/src/shop/.env.example", Verb: "copy"}
type File struct {
	// ID is the cargo item, and Name the path in the worktree
	ID, Name string
	// Source is the name a pair reads, when it differs from Name. From is the path bay reads, "" when nothing has it
	Source, From string
	// Verb is share, copy, keep or skip. Reason says why it keeps or skips, and is "" when it shares or copies
	Verb, Reason string
}

// ModeChange is a file of the worktree whose item moves between share and copy, which bay reset removes so that bay
// dock brings it again in the new mode
type ModeChange struct {
	File
	Was, Now string
}

// Label is the name of the file, with the source of a pair: ".env.local (from .env.example)"
func (file File) Label() string {
	if file.Source != "" {
		return file.Name + " (from " + file.Source + ")"
	}

	return file.Name
}

// Files returns each file the cargo brings, in the order of the config, dotenv files aside. Under --dry-run SourcePath
// is the preview of the ref
func (loaded Cargo) Files(ctx context.Context) ([]File, error) {
	var files []File
	main := loaded.Hangar.Repo.MainPath
	// Names an earlier entry places, so a later entry of the same path keeps it, as it would once the first is placed
	placing := map[string]bool{}

	for _, item := range loaded.Cargo("files") {
		if item.Dotenv {
			continue
		}

		for index, name := range item.Names {
			if item.Paired(index) {
				file, err := loaded.pairFile(ctx, item, index)
				if err != nil {
					return nil, err
				}

				files = append(files, loaded.placed(item, file, placing))
				continue
			}

			names, err := cargo.Files(main, name)
			if err != nil {
				return nil, err
			}

			if len(names) == 0 {
				reason := "not in main"
				if cargo.IsGlob(name) {
					reason = "no match in main"
				}
				files = append(files, File{ID: item.ID, Name: name, Verb: "skip", Reason: reason})
			}

			for _, name := range names {
				files = append(files, loaded.placed(item, File{ID: item.ID, Name: name, From: filepath.Join(main, name)}, placing))
			}
		}
	}

	return files, nil
}

// placed gives file the verb its mode, the worktree and its source decide, and records in placing a file the worktree
// will have. A pair with no source skips
func (loaded Cargo) placed(item Item, file File, placing map[string]bool) File {
	if file.From == "" {
		file.Verb, file.Reason = "skip", "not in main"
		if item.Mode == "copy" {
			file.Reason = "not in the worktree or main"
		}

		return file
	}

	_, target := os.Stat(file.From)
	there := placing[file.Name] || lexists(filepath.Join(loaded.SourcePath(), file.Name))
	file.Verb, file.Reason = cargo.Placement(item.Mode, there, target == nil)
	if file.Verb != "skip" {
		placing[file.Name] = true
	}

	return file
}

// pairFile gives the file at index of an item that changes its name. copy reads the source of the worktree when it
// has one, so a tracked source comes from the branch; share links to the one of main
func (loaded Cargo) pairFile(ctx context.Context, item Item, index int) (File, error) {
	file := File{ID: item.ID, Name: item.Names[index], Source: item.Sources[index]}
	if err := loaded.CheckPairTarget(ctx, file.Name); err != nil {
		return File{}, err
	}

	dirs := []string{loaded.Hangar.Repo.MainPath}
	if item.Mode == "copy" {
		dirs = []string{loaded.SourcePath(), loaded.Hangar.Repo.MainPath}
	}

	var err error
	file.From, err = cargo.Source(file.Source, dirs...)

	return file, err
}

// FilesChangingMode returns the files of the worktree whose item goes between share and copy in modes, when bay dock
// can bring them again in the new mode. A new item, a move to or from skip, and a file whose source the new mode
// cannot read keep the file
func (loaded Cargo) FilesChangingMode(ctx context.Context, modes Modes) ([]ModeChange, error) {
	files, err := loaded.Files(ctx)
	if err != nil {
		return nil, err
	}

	var changes []ModeChange
	// Two entries of one path give one file to remove, as bay reset removes it once
	listed := map[string]bool{}
	for _, file := range files {
		was, _ := loaded.Dock.Modes.Get(file.ID)
		now, _ := modes.Get(file.ID)
		if listed[file.Name] || was == now || !placedMode(was) || !placedMode(now) || !lexists(filepath.Join(loaded.Dock.Path, file.Name)) {
			continue
		}

		ok, err := loaded.brings(file, now)
		if err != nil {
			return nil, err
		}

		if ok {
			changes = append(changes, ModeChange{File: file, Was: was, Now: now})
			listed[file.Name] = true
		}
	}

	return changes, nil
}

func placedMode(mode string) bool { return mode == "share" || mode == "copy" }

// brings says whether bay dock finds the source of file in mode: main for share, and the worktree first for the source
// of a pair in copy
func (loaded Cargo) brings(file File, mode string) (bool, error) {
	main := loaded.Hangar.Repo.MainPath
	if file.Source == "" {
		return lexists(filepath.Join(main, file.Name)), nil
	}

	dirs := []string{main}
	if mode == "copy" {
		dirs = []string{loaded.Dock.Path, main}
	}

	from, err := cargo.Source(file.Source, dirs...)

	return from != "", err
}

// CheckPairTarget stops bay on a target it cannot write: a directory of the worktree, or a file that git could commit,
// which would block bay undock
func (loaded Cargo) CheckPairTarget(ctx context.Context, name string) error {
	if info, err := os.Stat(filepath.Join(loaded.SourcePath(), name)); err == nil && info.IsDir() {
		return config.Error{Message: "files: " + name + " is a directory in the worktree. Name one file"}
	}

	return loaded.CheckIgnored(ctx, name)
}

// CheckIgnored stops bay on a file git does not ignore, since bay writes only those. Before the worktree exists, as
// under bay dock --dry-run, main answers
func (loaded Cargo) CheckIgnored(ctx context.Context, name string) error {
	dock := loaded.Dock
	if info, err := os.Stat(dock.Path); err != nil || !info.IsDir() {
		main, err := loaded.Hangar.Repo.MainDock(ctx)
		if err != nil {
			return err
		}
		dock = main
	}

	ok, err := loaded.Hangar.Repo.In(dock.Path).Ignored(ctx, name)
	if err != nil {
		return Exit1(err)
	}

	if !ok {
		return config.Error{Message: "files: git does not ignore " + name + ", and bay writes only files that git ignores"}
	}

	return nil
}

// Unsaved is what removing the worktree loses, by kind and list: a changed tracked file, an untracked file not as the
// cargo brought it, then a commit since the base that no remote has, unless merged says bay prune found the branch
// merged. kind is "" when nothing is lost
func (loaded Cargo) Unsaved(ctx context.Context, merged bool) (kind, list string, err error) {
	dock := loaded.Dock
	untracked, changed, err := loaded.Hangar.Repo.In(dock.Path).Files(ctx)
	if err != nil {
		return "", "", err
	}

	if len(untracked) > 0 {
		files, err := loaded.Files(ctx)
		if err != nil {
			return "", "", err
		}

		from := map[string]string{}
		for _, file := range files {
			if file.From != "" {
				from[file.Name] = file.From
			}
		}

		override := loaded.Hangar.Repo.ComposeFiles().Override()
		for _, name := range untracked {
			if name == override {
				continue
			}

			asBrought, err := brought(dock.Path, name, from[name], dock.Brought[name])
			if err != nil {
				return "", "", err
			}
			if !asBrought {
				changed = append(changed, name)
			}
		}
	}

	if len(changed) > 0 {
		return "uncommitted changes", strings.Join(changed, "\n"), nil
	}

	if merged {
		return "", "", nil
	}

	var unpushed string
	if dock.Base != "" {
		unpushed, err = loaded.Hangar.Repo.In(dock.Path).UnpushedSince(ctx, dock.Base)
	} else {
		unpushed, err = loaded.Hangar.Repo.In(dock.Path).Unpushed(ctx)
	}

	if err != nil || unpushed == "" {
		return "", "", err
	}

	return "commits on no remote", unpushed, nil
}

// brought says whether the file name of the worktree is as the cargo brought it: a link to source, a copy with the
// hash bay dock recorded, or the same bytes as source, which main may hold now. A file with none of them is the user's
func brought(worktree, name, source, hash string) (bool, error) {
	var asBrought bool
	err := inWorktree(worktree, name, func(root *os.Root) error {
		info, err := root.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}

		if info.Mode()&fs.ModeSymlink != 0 {
			link, err := root.Readlink(name)
			asBrought = err == nil && source != "" && link == source
			return nil
		}

		if hash != "" {
			if got, err := hashIn(root, name); err == nil && got == hash {
				asBrought = true
				return nil
			}
		}

		if source == "" {
			return nil
		}

		// A file that does not read is the user's, as one with other bytes
		if got, err := root.ReadFile(name); err == nil {
			want, err := os.ReadFile(source)
			asBrought = err == nil && bytes.Equal(got, want)
		}

		return nil
	})

	return asBrought, err
}

func lexists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// DropFile removes the file of change from the dock, so Bring brings it again in its new mode
func (loaded Cargo) DropFile(change ModeChange) error {
	return inWorktree(loaded.Dock.Path, change.Name, func(root *os.Root) error { return root.Remove(change.Name) })
}
