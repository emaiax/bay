package bay

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay/dock"
	"github.com/emaiax/bay/internal/git"
)

// The branch versions the override as a link out of the worktree: bay refuses to write through it
func TestWriteOverrideRefusesALinkOut(t *testing.T) {
	hangar, main := targetRepo(t)
	path := filepath.Join(main, ".worktrees", "docked")
	outside := filepath.Join(filepath.Dir(main), "override.yaml")
	if err := os.WriteFile(outside, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../../override.yaml", filepath.Join(path, "compose.override.yaml")); err != nil {
		t.Fatal(err)
	}
	loaded := hangar.Load(Dock{Worktree: git.Worktree{Path: path, Branch: "docked"}, Slot: 2})
	_, err := loaded.WriteOverride(dock.Override{})
	if err == nil || !strings.HasPrefix(err.Error(), "files: cannot write compose.override.yaml in the worktree: ") {
		t.Errorf("WriteOverride err = %v, want one that names compose.override.yaml", err)
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "mine\n" {
		t.Errorf("the file out of the worktree = %q, %v, want it kept", got, err)
	}
}

func TestReleaseAndWriteState(t *testing.T) {
	hangar, main := targetRepo(t)
	path := filepath.Join(main, ".worktrees", "x")
	head, err := git.In(path).Head(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	offset := 30
	docked := Dock{Worktree: git.Worktree{Path: path, Branch: "x"}, Created: "x", Slot: 3, Offset: &offset}
	loaded := hangar.Load(docked)
	reset := &Dock{Base: "base", Owns: &Owns{Worktree: true}, Brought: map[string]string{".env": "h"}}
	cases := []struct {
		name    string
		docking Docking
		want    Record
	}{
		{"a worktree and a branch bay made", Docking{NewBranch: true},
			Record{Branch: "x", Slot: 3, Offset: &offset, Base: head, Owns: &Owns{Worktree: true, Branch: true}}},
		{"an adopted worktree", Docking{Adopt: true}, Record{Branch: "x", Slot: 3, Offset: &offset, Base: head, Owns: &Owns{}}},
		{"bay reset", Docking{Reset: reset, Adopt: true}, Record{Branch: "x", Slot: 3, Offset: &offset, Base: "base",
			Owns: reset.Owns, Brought: reset.Brought}},
	}
	stateFile, err := StateFileOf(t.Context(), git.In(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if err := loaded.WriteState(t.Context(), test.docking); err != nil {
				t.Fatal(err)
			}
			got, err := stateFile.Read()
			if err != nil || got == nil {
				t.Fatalf("Read = %v, %v", got, err)
			}
			got.Modes, got.Sources = nil, nil
			if !reflect.DeepEqual(*got, test.want) {
				t.Errorf("record = %+v, want %+v", *got, test.want)
			}
		})
	}

	override := filepath.Join(path, "compose.override.yaml")
	if err := os.WriteFile(override, []byte("services: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	released, err := loaded.Release(t.Context())
	if err != nil || released != (Released{StateFile: stateFile.Path, Override: "compose.override.yaml"}) {
		t.Errorf("Release = %+v, %v, want the state file and the override", released, err)
	}
	if _, err := os.Stat(override); !os.IsNotExist(err) {
		t.Errorf("the override stays after Release: %v", err)
	}
	if data, err := stateFile.Read(); data != nil || err != nil {
		t.Errorf("the state file stays after Release: %v, %v", data, err)
	}

	kept := hangar.Load(Dock{Worktree: docked.Worktree, Created: "x", Slot: 3, Offset: &offset,
		Modes: Modes{{ID: "db", Mode: "fresh"}}})
	if err := kept.WriteState(t.Context(), Docking{Reset: &Dock{}}); err != nil {
		t.Fatal(err)
	}
	if err := kept.WriteState(t.Context(), Docking{KeepVolumes: true}); err != nil {
		t.Fatal(err)
	}
	if got, err := stateFile.Read(); err != nil || got.Base != head || len(got.Modes) != 1 || got.Owns != nil {
		t.Errorf("record under --keep-volumes after a reset with no base = %+v, %v, want the head and the modes", got, err)
	}
	if _, err := loaded.Release(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := loaded.WriteState(t.Context(), Docking{KeepVolumes: true}); err == nil ||
		err.Error() != path+" has no state file" {
		t.Errorf("WriteState with --keep-volumes and no state file err = %v", err)
	}
	if released, err := loaded.Release(t.Context()); err != nil || released.Override != "" {
		t.Errorf("Release with no override = %+v, %v, want no override", released, err)
	}
}
