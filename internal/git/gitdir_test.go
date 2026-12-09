package git

import (
	"path/filepath"
	"strings"
	"testing"
)

// GitDir reads the git dir from .git and gives what rev-parse --absolute-git-dir gives, in main and in a worktree
func TestGitDirMatchesRevParse(t *testing.T) {
	main := gitRepo(t)
	for _, path := range []string{main, filepath.Join(main, ".worktrees", "x")} {
		worktree := In(path)
		read, ok := worktree.readGitDir()
		if !ok {
			t.Fatalf("readGitDir(%s) read nothing", path)
		}
		want, err := worktree.Read(t.Context(), "rev-parse", "--absolute-git-dir")
		if err != nil {
			t.Fatal(err)
		}
		if read != strings.TrimSpace(want) {
			t.Errorf("readGitDir(%s) = %q, want %q", path, read, want)
		}
	}
	if _, ok := In(filepath.Join(main, "gone")).readGitDir(); ok {
		t.Error("readGitDir of a path with no .git read something")
	}
}
