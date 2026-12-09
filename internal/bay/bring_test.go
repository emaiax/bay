package bay

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/git"
)

// The branch makes conf a link out of the worktree after bay dock copied conf/users.local: bay refuses to read the
// file through the link, and keeps the one out of the worktree
func TestRecordBroughtRefusesAPathUnderALinkOut(t *testing.T) {
	hangar, main := targetRepo(t)
	path := filepath.Join(main, ".worktrees", "docked")
	leak := filepath.Join(filepath.Dir(main), "leak")
	if err := os.Mkdir(leak, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(leak, "users.local"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(leak, filepath.Join(path, "conf")); err != nil {
		t.Fatal(err)
	}
	loaded := hangar.Load(Dock{Worktree: git.Worktree{Path: path, Branch: "docked"}, Slot: 2,
		Brought: map[string]string{"conf/users.local": "old"}})
	_, err := loaded.RecordBrought(t.Context(), nil, nil)
	if err == nil || !strings.HasPrefix(err.Error(), "files: cannot write conf/users.local in the worktree: ") {
		t.Errorf("RecordBrought err = %v, want one that names conf/users.local", err)
	}
	if got, err := os.ReadFile(filepath.Join(leak, "users.local")); err != nil || string(got) != "mine\n" {
		t.Errorf("the file out of the worktree = %q, %v, want it kept", got, err)
	}
}

// The branch versions conf as a file after bay dock copied conf/users.local: the copy is gone, so its hash goes
func TestRecordBroughtDropsACopyWhoseDirectoryBecameAFile(t *testing.T) {
	hangar, main := targetRepo(t)
	path := filepath.Join(main, ".worktrees", "docked")
	if err := os.WriteFile(filepath.Join(path, "conf"), []byte("a file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded := hangar.Load(Dock{Worktree: git.Worktree{Path: path, Branch: "docked"}, Slot: 2,
		Brought: map[string]string{"conf/users.local": "old"}})
	brought, err := loaded.RecordBrought(t.Context(), map[string]string{"app.env": "new"}, nil)
	if want := map[string]string{"app.env": "new"}; err != nil || !maps.Equal(brought, want) {
		t.Errorf("RecordBrought = %v, %v, want %v", brought, err, want)
	}
}

func TestBringAndRecordBrought(t *testing.T) {
	hangar, main := targetRepo(t)
	path := filepath.Join(main, ".worktrees", "x")
	source := filepath.Join(main, "app.env")
	if err := os.WriteFile(source, []byte("A=1\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	loaded := hangar.Load(Dock{Worktree: git.Worktree{Path: path, Branch: "x"}, Slot: 1,
		Brought: map[string]string{"kept.env": "old", "gone.env": "old", "linked.env": "old"}})

	hash, err := loaded.Bring(File{Name: "config/app.env", From: source, Verb: "copy"})
	if err != nil || hash == "" {
		t.Fatalf("Bring copy = %q, %v, want a hash", hash, err)
	}
	info, err := os.Stat(filepath.Join(path, "config", "app.env"))
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Errorf("the copy = %v, %v, want mode 0640", info, err)
	}
	if linked, err := loaded.Bring(File{Name: "linked.env", From: source, Verb: "share"}); err != nil || linked != "" {
		t.Errorf("Bring share = %q, %v, want no hash", linked, err)
	}
	if target, err := os.Readlink(filepath.Join(path, "linked.env")); err != nil || target != source {
		t.Errorf("the link points at %q, %v, want %q", target, err, source)
	}
	if loaded.FromDock(File{From: source}) || !loaded.FromDock(File{From: filepath.Join(path, ".env")}) {
		t.Error("FromDock tells main from the dock wrong")
	}

	copied := map[string]string{"config/app.env": hash}
	if brought, err := loaded.RecordBrought(t.Context(), copied, nil); brought != nil || err != nil {
		t.Errorf("RecordBrought with no state file = %v, %v, want nothing", brought, err)
	}

	stateFile, err := StateFileOf(t.Context(), git.In(path))
	if err != nil {
		t.Fatal(err)
	}
	if err := stateFile.Write(Record{Slot: 1}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "kept.env"), []byte("B=2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"config/app.env": hash, "kept.env": "old"}
	brought, err := loaded.RecordBrought(t.Context(), copied, nil)
	if err != nil || !maps.Equal(brought, want) {
		t.Errorf("RecordBrought = %v, %v, want %v", brought, err, want)
	}
	if data, err := stateFile.Read(); err != nil || !maps.Equal(data.Brought, want) {
		t.Errorf("the state file holds %v, %v, want %v", data, err, want)
	}

	reset := &Dock{Brought: map[string]string{"kept.env": "reset"}}
	loaded.Dock.Brought = nil
	if brought, err := loaded.RecordBrought(t.Context(), nil, reset); err != nil || brought["kept.env"] != "reset" {
		t.Errorf("RecordBrought after bay reset = %v, %v, want the hash of reset", brought, err)
	}
}
