package worktree

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func gitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "first"},
		{"worktree", "add", "-q", filepath.Join(dir, ".worktrees", "x"), "-b", "x"}} {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func TestFindRepo(t *testing.T) {
	main := gitRepo(t)
	for _, dir := range []string{main, filepath.Join(main, ".worktrees", "x")} {
		repo, err := FindRepo(t.Context(), dir)
		if err != nil || repo.Main != main {
			t.Errorf("FindRepo(%s) = %q, %v; want %q", dir, repo.Main, err, main)
		}
	}
	outside := t.TempDir()
	if _, err := FindRepo(t.Context(), outside); err == nil || err.Error() != outside+" is not inside a git repo" {
		t.Errorf("FindRepo outside = %v", err)
	}
}

func TestToplevel(t *testing.T) {
	main := gitRepo(t)
	sub := filepath.Join(main, ".worktrees", "x", "a")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, ok := Toplevel(t.Context(), sub); !ok || got != filepath.Join(main, ".worktrees", "x") {
		t.Errorf("Toplevel = %q, %v", got, ok)
	}
	if _, ok := Toplevel(t.Context(), t.TempDir()); ok {
		t.Error("Toplevel outside a repo = ok")
	}
}

func TestExclude(t *testing.T) {
	main := gitRepo(t)
	file := filepath.Join(main, ".git", "info", "exclude")
	if err := os.WriteFile(file, []byte("# git ls-files\n*.log"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := FindRepo(t.Context(), filepath.Join(main, ".worktrees", "x"))
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := repo.Exclude("/.bay.env"); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := os.ReadFile(file); string(got) != "# git ls-files\n*.log\n/.bay.env\n" {
		t.Errorf("exclude = %q", got)
	}
}

func run(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t",
		"-c", "protocol.file.allow=always"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestGitRunsInItsDirectoryUnderTheGitDirOfAHook(t *testing.T) {
	main, other := gitRepo(t), gitRepo(t)
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	if out, err := NewGit(main).Run(t.Context(), "rev-parse", "--absolute-git-dir"); err != nil ||
		out != filepath.Join(main, ".git")+"\n" {
		t.Errorf("git dir = %q, %v; want the one of %s", out, err, main)
	}
}

func TestFindRepoInASubmoduleAndASeparateGitDir(t *testing.T) {
	sub, super := gitRepo(t), gitRepo(t)
	run(t, super, "submodule", "-q", "add", sub, "sub")
	inner, linked := filepath.Join(super, "sub"), filepath.Join(t.TempDir(), "subwt")
	run(t, inner, "worktree", "add", "-q", "-b", "y", linked)
	for _, dir := range []string{inner, linked} {
		if repo, err := FindRepo(t.Context(), dir); err != nil || repo.Main != inner {
			t.Errorf("FindRepo(%s) = %q, %v; want %q", dir, repo.Main, err, inner)
		}
	}
	repo, _ := FindRepo(t.Context(), inner)
	if holder, err := repo.Checkouts().Holder(t.Context(), "main"); err != nil || holder != inner {
		t.Errorf("Holder(main) = %q, %v; want %q", holder, err, inner)
	}

	dir, _ := filepath.EvalSymlinks(t.TempDir())
	sep, gitDir := filepath.Join(dir, "sep"), filepath.Join(dir, "sep.git")
	run(t, dir, "init", "-q", "-b", "main", "--separate-git-dir="+gitDir, sep)
	run(t, sep, "commit", "-q", "--allow-empty", "-m", "first")
	run(t, sep, "worktree", "add", "-q", "-b", "y", filepath.Join(dir, "sepwt"))
	if repo, err := FindRepo(t.Context(), sep); err != nil || repo.Main != sep {
		t.Errorf("FindRepo(%s) = %q, %v; want %q", sep, repo.Main, err, sep)
	}
	// git keeps no path to that main, and its parent may be another repo.
	want := "cannot tell the main checkout of " + gitDir + ". Run bay from it"
	if _, err := FindRepo(t.Context(), filepath.Join(dir, "sepwt")); err == nil || err.Error() != want {
		t.Errorf("FindRepo(sepwt) = %v; want %q", err, want)
	}

	proj := filepath.Join(dir, "proj")
	run(t, dir, "clone", "-q", "--bare", sub, filepath.Join(proj, ".bare"))
	if err := os.WriteFile(filepath.Join(proj, ".git"), []byte("gitdir: ./.bare\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	run(t, proj, "worktree", "add", "-q", "-b", "c", filepath.Join(proj, "c"))
	if repo, err := FindRepo(t.Context(), filepath.Join(proj, "c")); err != nil || repo.Main != proj {
		t.Errorf("FindRepo(bare worktree) = %q, %v; want %q", repo.Main, err, proj)
	}
}
