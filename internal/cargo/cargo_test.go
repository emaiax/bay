package cargo

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestKeepBlocker(t *testing.T) {
	hooked := []Hook{{On: "fresh", Commands: []string{"just migrate"}}}
	cases := []struct {
		item    Item
		was     string
		had     bool
		now     string
		blocker string
	}{
		{Item{Kind: ServiceCargo, Before: hooked}, "share", true, "fresh", "runs before commands"},
		{Item{Kind: ServiceCargo, After: hooked}, "share", true, "fresh", "runs after commands"},
		{Item{Kind: ServiceCargo, After: hooked}, "fresh", true, "share", ""},
		{Item{Kind: ServiceCargo}, "share", true, "skip", ""},
		{Item{Kind: VolumeCargo}, "copy", true, "share", ""},
		{Item{Kind: VolumeCargo}, "share", true, "fresh", "moves data"},
		{Item{Kind: VolumeCargo}, "", false, "fresh", ""},
		{Item{Kind: VolumeCargo}, "", false, "copy", "moves data"},
		{Item{Kind: FileCargo}, "share", true, "copy", "moves data"},
		{Item{Kind: FileCargo, Dotenv: true}, "share", true, "copy", ""},
		{Item{Kind: ServiceCargo, Before: []Hook{{On: "undock", Commands: []string{"x"}}}}, "share", true, "fresh",
			"runs undock commands"},
		{Item{Kind: ServiceCargo, Before: []Hook{{On: "undock", Commands: []string{"x"}}}}, "skip", true, "share", ""},
		{Item{Kind: ServiceCargo, After: []Hook{{On: "dock", Commands: []string{"x"}}}}, "skip", true, "share",
			"runs dock commands"},
		{Item{Kind: ServiceCargo, After: []Hook{{On: "dock", Commands: []string{"x"}}}}, "", false, "skip", ""},
		{Item{Kind: ServiceCargo, After: []Hook{{On: "dock", Commands: []string{"x"}}}}, "share", true, "fresh", ""},
	}
	for _, tc := range cases {
		if got := tc.item.KeepBlocker(tc.was, tc.had, tc.now); got != tc.blocker {
			t.Errorf("%s %s(%v) to %s = %q, want %q", tc.item.Kind.List, tc.was, tc.had, tc.now, got, tc.blocker)
		}
	}
}

func TestSource(t *testing.T) {
	tree, main := t.TempDir(), t.TempDir()
	for path, body := range map[string]string{filepath.Join(main, "a"): "main", filepath.Join(tree, "b"): "tree",
		filepath.Join(main, "b"): "main"} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A broken link in the tree does not hide the file of main.
	if err := os.Symlink(filepath.Join(tree, "gone"), filepath.Join(tree, "a")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(main, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	// A FIFO would block the read, so only a regular file counts.
	if err := syscall.Mkfifo(filepath.Join(tree, "none"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, want string }{{"a", filepath.Join(main, "a")}, {"b", filepath.Join(tree, "b")},
		{"none", ""}} {
		if got, err := Source(tc.name, tree, main); err != nil || got != tc.want {
			t.Errorf("Source(%s) = %q, %v, want %q", tc.name, got, err, tc.want)
		}
	}
	if _, err := Source("d", tree, main); err == nil || err.Error() != "d is a directory. Name one file" {
		t.Errorf("Source(d) err = %v", err)
	}
}
