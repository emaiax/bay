package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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

func TestFind(t *testing.T) {
	main := gitRepo(t)
	for _, dir := range []string{main, filepath.Join(main, ".worktrees", "x")} {
		repo, err := Find(t.Context(), dir, nil)
		if err != nil || repo.MainPath != main {
			t.Errorf("Find(%s) = %q, %v; want %q", dir, repo.MainPath, err, main)
		}
	}
	outside := t.TempDir()
	if _, err := Find(t.Context(), outside, nil); err == nil || err.Error() != outside+" is not inside a git repo" {
		t.Errorf("FindRepo outside = %v", err)
	}
}

func TestToplevel(t *testing.T) {
	main := gitRepo(t)
	sub := filepath.Join(main, ".worktrees", "x", "a")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, ok := Toplevel(t.Context(), sub, nil); !ok || got != filepath.Join(main, ".worktrees", "x") {
		t.Errorf("Toplevel = %q, %v", got, ok)
	}
	if _, ok := Toplevel(t.Context(), t.TempDir(), nil); ok {
		t.Error("Toplevel outside a repo = ok")
	}
}

func TestExclude(t *testing.T) {
	main := gitRepo(t)
	file := filepath.Join(main, ".git", "info", "exclude")
	if err := os.WriteFile(file, []byte("# git ls-files\n*.log"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := Find(t.Context(), filepath.Join(main, ".worktrees", "x"), nil)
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
	if out, err := In(main).Run(t.Context(), "rev-parse", "--absolute-git-dir"); err != nil ||
		out != filepath.Join(main, ".git")+"\n" {
		t.Errorf("git dir = %q, %v; want the one of %s", out, err, main)
	}
}

func TestFindInASubmoduleAndASeparateGitDir(t *testing.T) {
	sub, super := gitRepo(t), gitRepo(t)
	run(t, super, "submodule", "-q", "add", sub, "sub")
	inner, linked := filepath.Join(super, "sub"), filepath.Join(t.TempDir(), "subwt")
	run(t, inner, "worktree", "add", "-q", "-b", "y", linked)
	for _, dir := range []string{inner, linked} {
		if repo, err := Find(t.Context(), dir, nil); err != nil || repo.MainPath != inner {
			t.Errorf("Find(%s) = %q, %v; want %q", dir, repo.MainPath, err, inner)
		}
	}
	repo, _ := Find(t.Context(), inner, nil)
	if holder, err := repo.Holder(t.Context(), "main"); err != nil || holder != inner {
		t.Errorf("Holder(main) = %q, %v; want %q", holder, err, inner)
	}

	dir, _ := filepath.EvalSymlinks(t.TempDir())
	sep, gitDir := filepath.Join(dir, "sep"), filepath.Join(dir, "sep.git")
	run(t, dir, "init", "-q", "-b", "main", "--separate-git-dir="+gitDir, sep)
	run(t, sep, "commit", "-q", "--allow-empty", "-m", "first")
	run(t, sep, "worktree", "add", "-q", "-b", "y", filepath.Join(dir, "sepwt"))
	if repo, err := Find(t.Context(), sep, nil); err != nil || repo.MainPath != sep {
		t.Errorf("Find(%s) = %q, %v; want %q", sep, repo.MainPath, err, sep)
	}
	// git keeps no path to that main, and its parent may be another repo.
	want := "cannot tell the main worktree of " + gitDir + ". Run bay from it"
	if _, err := Find(t.Context(), filepath.Join(dir, "sepwt"), nil); err == nil || err.Error() != want {
		t.Errorf("Find(sepwt) = %v; want %q", err, want)
	}

	proj := filepath.Join(dir, "proj")
	run(t, dir, "clone", "-q", "--bare", sub, filepath.Join(proj, ".bare"))
	if err := os.WriteFile(filepath.Join(proj, ".git"), []byte("gitdir: ./.bare\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	run(t, proj, "worktree", "add", "-q", "-b", "c", filepath.Join(proj, "c"))
	if repo, err := Find(t.Context(), filepath.Join(proj, "c"), nil); err != nil || repo.MainPath != proj {
		t.Errorf("Find(bare worktree) = %q, %v; want %q", repo.MainPath, err, proj)
	}
}

// A branch of origin with the name of a local one shows once, and origin/HEAD never
func TestBranches(t *testing.T) {
	main := gitRepo(t)
	run(t, main, "update-ref", "refs/remotes/origin/main", "HEAD")
	run(t, main, "update-ref", "refs/remotes/origin/feat/api", "HEAD")
	run(t, main, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	got, err := Repo{MainPath: main}.Branches(t.Context())
	if want := []string{"main", "x", "feat/api"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("Branches = %v, %v; want %v", got, err, want)
	}
}

func TestRepoRunsGitWithItsEnv(t *testing.T) {
	main := gitRepo(t)
	t.Setenv("BAY_PROCESS_ONLY", "process")
	repo, err := Find(t.Context(), main, []string{"BAY_GIVEN=given", "GIT_DIR=/nowhere"})
	if err != nil {
		t.Fatal(err)
	}
	// an alias of the repo prints the variables git sees. git runs it with the env of the repo, which has no PATH, so
	// the alias names env by the path the test finds: the Nix build sandbox has no env in /usr/bin
	env, err := exec.LookPath("env")
	if err != nil {
		t.Fatal(err)
	}
	worktree := repo.In(main)
	if _, err := worktree.Run(t.Context(), "config", "alias.env", "!"+env); err != nil {
		t.Fatal(err)
	}
	out, err := worktree.Run(t.Context(), "env")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "BAY_GIVEN=given") || strings.Contains(out, "BAY_PROCESS_ONLY") || strings.Contains(out, "/nowhere") {
		t.Errorf("git saw:\n%s\nwant BAY_GIVEN and neither BAY_PROCESS_ONLY nor the GIT_DIR of the env", out)
	}
	if built := repo.Own(Worktree{Path: main}); !slices.Equal(built.environ, repo.Env()) {
		t.Errorf("Own gives %v, want the env of the repo", built.environ)
	}
	worktrees, err := repo.Worktrees(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, worktree := range worktrees {
		if !slices.Equal(worktree.environ, repo.Env()) {
			t.Errorf("worktree %s runs git with %v, want the env of the repo", worktree.Path, worktree.environ)
		}
	}
}
