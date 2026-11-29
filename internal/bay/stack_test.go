package bay

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/worktree"
)

// A hook or bay exec run from a git hook must not reach the repo of that hook.
func TestEnvironDropsTheGitDirOfAHook(t *testing.T) {
	s := Stack{Workspace: &Workspace{Env: map[string]string{"GIT_DIR": "/x/.git", "GIT_INDEX_FILE": "i", "HOME": "/h",
		"GIT_CONFIG_COUNT": "1"}}}
	got := s.Environ(worktree.Vars{{Name: "BAY_DOCK", Value: "1"}})
	if want := []string{"BAY_DOCK=1", "GIT_CONFIG_COUNT=1", "HOME=/h"}; !slices.Equal(got, want) {
		t.Errorf("Environ = %q, want %q", got, want)
	}
}

// Compose in a worktree reads what its .env sets from the file, not from a shell that bay inherits from main. Main
// keeps the shell, as a docker compose run there by hand does, and docker keeps what it reads only from its own.
func TestDotenvNames(t *testing.T) {
	dir := t.TempDir()
	text := "# c\nexport PHX_HOST=x.localhost\n\nPORT=4030\nMULTI=\"a\\\"\nLANG=x\\\" y\nTZ=z\"\nPATH=/x\nONE='b'\nDOCKER_HOST=unix:///s\n" +
		"HOME=/h\nhttps_proxy=p\n# bay:begin\nCOMPOSE_PROJECT_NAME=shop-x\n# bay:end\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		c    worktree.Checkout
		want []string
	}{
		{"worktree", worktree.Checkout{Path: dir, Dock: 1}, []string{"PHX_HOST", "PORT", "MULTI", "ONE", "COMPOSE_PROJECT_NAME"}},
		{"main", worktree.Checkout{Path: dir, Dock: worktree.MainDock}, nil},
		{"no .env", worktree.Checkout{Path: t.TempDir(), Dock: 1}, nil},
	}
	for _, tc := range cases {
		if got := (Stack{Checkout: tc.c}).DotenvNames(); !slices.Equal(got, tc.want) {
			t.Errorf("%s: DotenvNames = %q, want %q", tc.name, got, tc.want)
		}
	}
	// A hook or bay exec in the worktree gets the same: no PHX_HOST of the shell, and PATH as it was.
	s := Stack{Workspace: &Workspace{Env: map[string]string{"PHX_HOST": "main.localhost", "PATH": "/bin"}},
		Checkout: worktree.Checkout{Path: dir, Dock: 1}}
	if got, want := s.Environ(nil), []string{"PATH=/bin"}; !slices.Equal(got, want) {
		t.Errorf("Environ = %q, want %q", got, want)
	}
	// The dotenv vars that bay expands while it writes that .env still see the shell.
	if got, want := s.VarsEnviron(nil), []string{"PATH=/bin", "PHX_HOST=main.localhost"}; !slices.Equal(got, want) {
		t.Errorf("VarsEnviron = %q, want %q", got, want)
	}
}
