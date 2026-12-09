package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// mergedRepo gives a clone of a bare origin with one commit on main, and a run that runs git in a dir of it
func mergedRepo(t *testing.T) (clone string, run func(dir string, args ...string) string) {
	t.Helper()
	root := t.TempDir()
	run = func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	origin, clone := filepath.Join(root, "origin"), filepath.Join(root, "clone")
	run(root, "init", "-q", "--bare", "-b", "main", origin)
	run(root, "clone", "-q", origin, clone)
	run(clone, "commit", "-q", "--allow-empty", "-m", "init")
	run(clone, "push", "-q", "-u", "origin", "HEAD:main")
	return clone, run
}

// commitFile commits name in dir and pushes the branch
func commitFile(t *testing.T, run func(dir string, args ...string) string, dir, name, branch string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(name+"\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	run(dir, "add", name)
	run(dir, "commit", "-q", "-m", name)
	run(dir, "push", "-q", "-u", "origin", branch)
}

func TestMergedInto(t *testing.T) {
	clone, run := mergedRepo(t)
	base := run(clone, "rev-parse", "HEAD")
	merge, squash := filepath.Join(clone, "..", "merge"), filepath.Join(clone, "..", "squash")
	run(clone, "worktree", "add", "-q", "-b", "feat", merge, "origin/main")
	run(clone, "worktree", "add", "-q", "-b", "sq", squash, "origin/main")
	commitFile(t, run, merge, "a.txt", "feat")
	commitFile(t, run, squash, "b.txt", "sq")

	repo, err := Find(t.Context(), clone, nil)
	if err != nil {
		t.Fatal(err)
	}
	mergedInto := func(dir, branch string) bool {
		t.Helper()
		merged, err := repo.In(dir).MergedInto(t.Context(), "origin/main", branch, base)
		if err != nil {
			t.Fatal(err)
		}
		return merged
	}

	if mergedInto(merge, "feat") || mergedInto(squash, "sq") {
		t.Fatal("a branch nobody merged counts as merged")
	}

	run(clone, "push", "-q", "origin", "feat:main")
	run(clone, "fetch", "-q")
	if !mergedInto(merge, "feat") {
		t.Error("a branch pushed to main is not merged")
	}

	run(clone, "merge", "-q", "--ff-only", "origin/main")
	run(clone, "merge", "-q", "--squash", "origin/sq")
	run(clone, "commit", "-q", "-m", "squash sq")
	run(clone, "push", "-q", "origin", "HEAD:main")
	if mergedInto(squash, "sq") {
		t.Error("a squash merged branch whose upstream stays counts as merged")
	}

	run(clone, "push", "-q", "origin", "--delete", "sq")
	run(clone, "fetch", "-q", "--prune")
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	shim, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	script := "#!/bin/sh\necho \"$*\" >> " + calls + "\nexec " + real + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(shim, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shim+string(os.PathListSeparator)+filepath.Dir(real))
	if !mergedInto(squash, "sq") {
		t.Error("a squash merged branch whose upstream is gone is not merged")
	}
	data, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	// HEAD, the upstream and its track, the commits since base, the ancestor check, the fork, its files, their diff
	if lines := strings.Split(strings.TrimSpace(string(data)), "\n"); len(lines) != 7 {
		t.Errorf("MergedInto ran git %d times, want 7:\n%s", len(lines), data)
	}
}
