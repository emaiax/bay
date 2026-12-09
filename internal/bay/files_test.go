package bay

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/git"
)

// A link compares its target, and a copy is bay's with the hash of the dock or the bytes of its source.
func TestBrought(t *testing.T) {
	dir := t.TempDir()
	worktree, leak := filepath.Join(dir, "worktree"), filepath.Join(dir, "leak")
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	source := write("source", "node 22\n")
	copied := write("worktree/copy", "node 20\n")
	outside := write("leak/copy", "node 20\n")
	if err := os.Symlink(source, filepath.Join(worktree, "link")); err != nil {
		t.Fatal(err)
	}
	// The branch made conf a link out of the worktree
	if err := os.Symlink(leak, filepath.Join(worktree, "conf")); err != nil {
		t.Fatal(err)
	}
	hash, err := cargo.Hash(copied)
	if err != nil {
		t.Fatal(err)
	}
	same, _ := cargo.Hash(source)
	cases := []struct {
		name, file, source, hash string
		want                     bool
		err                      string
	}{
		{"a link to its source", "link", source, "", true, ""},
		{"a link to another file", "link", copied, "", false, ""},
		{"a link with a hash", "link", source, hash, true, ""},
		{"a copy with its hash, whose source changed", "copy", source, hash, true, ""},
		{"a copy with its hash and no source", "copy", "", hash, true, ""},
		{"a copy with another hash that holds what its source holds", "copy", copied, same, true, ""},
		{"a copy with another hash, not as its source", "copy", source, same, false, ""},
		{"a copy with no hash, as its source", "copy", copied, "", true, ""},
		{"a copy with no hash, not as its source", "copy", source, "", false, ""},
		{"a file with neither", "copy", "", "", false, ""},
		{"a file under a link out of the worktree", "conf/copy", outside, hash, false,
			"files: cannot write conf/copy in the worktree: "},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := brought(worktree, test.file, test.source, test.hash)
			if got != test.want || (err == nil) != (test.err == "") || (err != nil && !strings.HasPrefix(err.Error(), test.err)) {
				t.Errorf("= %v, %v, want %v, %q", got, err, test.want, test.err)
			}
		})
	}
}

// Two entries of the same path: the first places it, so the second keeps it, as the worktree has it by then
func TestFilesKeepsASecondEntryOfAPath(t *testing.T) {
	main, dock := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(main, ".envrc"), []byte("use nix\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := config.CargoManifest{
		{Kind: cargo.FileCargo, ID: "env", Names: []string{".env*"}},
		{Kind: cargo.FileCargo, ID: "direnv", Names: []string{".envrc"}},
	}
	hangar := &Hangar{Repo: Repo{git.Repo{MainPath: main}}, Config: config.Config{Cargo: manifest}}
	modes := Modes{{ID: "env", Mode: "share"}, {ID: "direnv", Mode: "copy"}}
	files, err := hangar.Load(Dock{Worktree: git.Worktree{Path: dock}, Modes: modes}).Files(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var verbs []string
	for _, file := range files {
		verbs = append(verbs, file.ID+" "+file.Verb)
	}
	if want := []string{"env share", "direnv keep"}; !reflect.DeepEqual(verbs, want) {
		t.Errorf("verbs %v, want %v", verbs, want)
	}
}

// Two entries of one path that both change mode give one file to remove: bay reset would fail on the second remove
func TestFilesChangingModeListsAPathOnce(t *testing.T) {
	main, dock := t.TempDir(), t.TempDir()
	for _, dir := range []string{main, dock} {
		if err := os.WriteFile(filepath.Join(dir, ".envrc"), []byte("use nix\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	manifest := config.CargoManifest{
		{Kind: cargo.FileCargo, ID: "env", Names: []string{".env*"}},
		{Kind: cargo.FileCargo, ID: "direnv", Names: []string{".envrc"}},
	}
	hangar := &Hangar{Repo: Repo{git.Repo{MainPath: main}}, Config: config.Config{Cargo: manifest}}
	was := Modes{{ID: "env", Mode: "share"}, {ID: "direnv", Mode: "copy"}}
	now := Modes{{ID: "env", Mode: "copy"}, {ID: "direnv", Mode: "share"}}
	changes, err := hangar.Load(Dock{Worktree: git.Worktree{Path: dock}, Modes: was}).FilesChangingMode(t.Context(), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0].Name != ".envrc" {
		t.Errorf("changes %v, want .envrc once", changes)
	}
}

// A target that is a directory of the worktree stops bay with a message that names it
func TestCheckPairTargetRefusesADirectory(t *testing.T) {
	dock := t.TempDir()
	if err := os.Mkdir(filepath.Join(dock, "seed"), 0o755); err != nil {
		t.Fatal(err)
	}
	hangar := &Hangar{Repo: Repo{git.Repo{MainPath: t.TempDir()}}}
	err := hangar.Load(Dock{Worktree: git.Worktree{Path: dock}, Slot: 1}).CheckPairTarget(t.Context(), "seed")
	if want := "files: seed is a directory in the worktree. Name one file"; err == nil || err.Error() != want {
		t.Errorf("CheckPairTarget = %v, want %q", err, want)
	}
}
