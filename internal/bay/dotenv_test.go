package bay

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emaiax/bay/internal/git"
)

// WriteDotenv replaces a link to the file of main and never writes through it
func TestWriteDotenvReplacesALink(t *testing.T) {
	hangar, main := targetRepo(t)
	path := filepath.Join(main, ".worktrees", "x")
	ofMain := filepath.Join(main, ".env")
	if err := os.WriteFile(ofMain, []byte("PORT=8080\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(ofMain, filepath.Join(path, ".env")); err != nil {
		t.Fatal(err)
	}
	loaded := hangar.Load(Dock{Worktree: git.Worktree{Path: path}, Slot: 1})

	for _, name := range []string{".env", "apps/web/.env"} {
		if err := loaded.WriteDotenv(Dotenv{Name: name, Text: "PORT=8090\n", Mode: 0o640}); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(filepath.Join(path, name))
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o640 {
			t.Errorf("%s = %v, %v, want a regular file with mode 0640", name, info, err)
		}
		if data, err := os.ReadFile(filepath.Join(path, name)); err != nil || string(data) != "PORT=8090\n" {
			t.Errorf("%s holds %q, %v", name, data, err)
		}
	}
	if data, err := os.ReadFile(ofMain); err != nil || string(data) != "PORT=8080\n" {
		t.Errorf("the .env of main holds %q, %v, want it untouched", data, err)
	}
}
