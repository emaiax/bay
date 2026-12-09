package workflow

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/git"
	"github.com/emaiax/bay/internal/workflow/run"
)

func TestDockRemoveDryRunChangesNothing(t *testing.T) {
	state, fake, lines := built(t)
	state.DryRun, state.Worktree.Remove = true, true
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if changes := mutations(fake.Calls); len(changes) != 0 {
		t.Errorf("mutating calls under --dry-run: %v", changes)
	}
	path := state.Cargo.Dock.Path
	want := []string{"dry run: nothing removed", "[cargo run before undock] skip: no before command",
		"would run docker compose -p shop-feat-x down --remove-orphans",
		"would remove volume shop-feat-x_cache", "would remove volume renamed",
		"would disconnect shop-db-1 from shop-feat-x_bay", "would remove network shop-feat-x_bay if it exists",
		"[cargo run after undock] skip: no after command", "would remove the state file and docker-compose.override.yml of " + path, "would remove worktree " + path,
		"would delete branch feat/x with git branch -D"}
	if !slices.Equal(lines.lines, want) {
		t.Errorf("plan:\n%s\nwant\n%s", strings.Join(lines.lines, "\n"), strings.Join(want, "\n"))
	}
	if _, err := os.Stat(filepath.Join(path, "docker-compose.override.yml")); err != nil {
		t.Error(err)
	}
}

func TestDockRemove(t *testing.T) {
	state, fake, lines := built(t)
	state.Worktree.Keep = true
	path := state.Cargo.Dock.Path
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	want := []string{"ComposeDown shop-feat-x " + path, "RemoveVolume shop-feat-x_cache", "RemoveVolume renamed",
		"Disconnect shop-feat-x_bay shop-db-1", "Disconnect shop-feat-x_bay shop-feat-x-web-1", "RemoveNetwork shop-feat-x_bay"}
	if changes := mutations(fake.Calls); !slices.Equal(changes, want) {
		t.Errorf("calls = %v\nwant %v", changes, want)
	}
	if _, err := os.Stat(filepath.Join(path, "docker-compose.override.yml")); !os.IsNotExist(err) {
		t.Errorf("the override stays: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("bay undock --keep-worktree removed the worktree: %v", err)
	}
	docks, err := state.Hangar.Repo.Docks(t.Context())
	if err != nil || len(docks) != 0 {
		t.Errorf("worktrees = %v, %v", docks, err)
	}
	if !lines.has("[dock release] state file and override of " + filepath.Base(path)) {
		t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
	}

	released, found, err := state.Hangar.Repo.Released(t.Context(), "feat-x")
	if err != nil || !found {
		t.Fatalf("Released = %v, %v", found, err)
	}
	again := &run.State{Hangar: state.Hangar, Console: state.Console, Cargo: state.Hangar.Load(released), Worktree: run.Worktree{Remove: true}}
	if err := DockRemoveReleased.Run(t.Context(), again); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("the worktree stays: %v", err)
	}
	if out, _ := exec.Command("git", "-C", state.Hangar.Repo.MainPath, "branch", "--list", "feat/x").Output(); len(out) != 0 {
		t.Errorf("the branch stays: %s", out)
	}
}

func TestDockRemoveChecks(t *testing.T) {
	state, fake, _ := built(t)
	if err := os.WriteFile(filepath.Join(state.Cargo.Dock.Path, "dirty.txt"), nil, 0o666); err != nil {
		t.Fatal(err)
	}
	state.Worktree.Remove = true
	err := DockRemove.Run(t.Context(), state)
	if err == nil || err.Error() != "feat/x has uncommitted changes:\ndirty.txt" {
		t.Errorf("err = %q", err)
	}
	if len(fake.Calls) != 0 {
		t.Errorf("calls after a refused check: %v", fake.Calls)
	}
	main, err := state.Hangar.Repo.MainDock(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	state.Cargo = state.Hangar.Load(main)
	if err := DockRemove.Run(t.Context(), state); err == nil || err.Error() != "bay undock never removes main" {
		t.Errorf("err = %v", err)
	}
}

// bay undock removes the worktree that bay dock created and the branch it created, and keeps what was there before.
func TestDockRemoveRemovesWhatDockCreated(t *testing.T) {
	runGit := func(t *testing.T, dir string, args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	cases := []struct {
		name                     string
		before                   func(t *testing.T, main string)
		owns                     bay.Owns
		keepWorktree, keepBranch bool
	}{
		{"a new branch", func(*testing.T, string) {}, bay.Owns{Worktree: true, Branch: true}, false, false},
		{"a branch of origin", func(t *testing.T, main string) {
			runGit(t, main, "branch", "feat/x")
			runGit(t, main, "push", "-q", "origin", "feat/x")
			runGit(t, main, "branch", "-D", "feat/x")
		}, bay.Owns{Worktree: true, Branch: true}, false, false},
		{"a local branch", func(t *testing.T, main string) { runGit(t, main, "branch", "feat/x") },
			bay.Owns{Worktree: true}, false, true},
		{"a worktree", func(t *testing.T, main string) {
			runGit(t, main, "worktree", "add", "-q", "-b", "feat/x", filepath.Join(main, ".worktrees", "mine"))
		}, bay.Owns{}, true, true},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			state, fake, _ := shop(t)
			main := state.Hangar.Repo.MainPath
			test.before(t, main)
			state, _, lines := builtFrom(t, state, fake)
			if got := state.Cargo.Dock.Owns; got == nil || *got != test.owns {
				t.Fatalf("owns = %+v, want %+v", got, test.owns)
			}
			path := state.Cargo.Dock.Path
			if err := DockRemove.Run(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); os.IsNotExist(err) == test.keepWorktree {
				t.Errorf("worktree kept = %v, want %v\n%s", !os.IsNotExist(err), test.keepWorktree, strings.Join(lines.lines, "\n"))
			}
			out, _ := exec.Command("git", "-C", main, "branch", "--list", "feat/x").Output()
			if kept := len(out) != 0; kept != test.keepBranch {
				t.Errorf("branch kept = %v, want %v\n%s", kept, test.keepBranch, strings.Join(lines.lines, "\n"))
			}
		})
	}
}

// A worktree bay dock created stays when it holds work, with the command that removes it, and so does one whose state
// file does not say who created it.
func TestDockRemoveKeepsWork(t *testing.T) {
	state, _, lines := built(t)
	path := state.Cargo.Dock.Path
	if err := os.WriteFile(filepath.Join(path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the worktree with work went: %v", err)
	}
	want := "warn: feat/x keeps its worktree, which has uncommitted changes. Once that work is safe, run " +
		"bay undock feat/x --remove-worktree"
	if !lines.has(want) {
		t.Errorf("log lacks %q:\n%s", want, strings.Join(lines.lines, "\n"))
	}

	state, _, _ = built(t)
	path = state.Cargo.Dock.Path
	stateFile, err := bay.StateFileOf(t.Context(), git.In(path))
	if err != nil {
		t.Fatal(err)
	}
	data, err := stateFile.Read()
	if err != nil {
		t.Fatal(err)
	}
	data.Owns = nil
	if err := stateFile.Write(*data); err != nil {
		t.Fatal(err)
	}
	state.Cargo.Dock.Owns = nil
	if err := DockRemove.Run(t.Context(), state); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("a worktree of a state file from before owns went: %v", err)
	}
}

// With neither flag, bay undock keeps what is not bay's: a branch the user switched to, which it never deletes. It takes
// the files the cargo brought and the commits main had before the dock as no work, and --force takes the worktree with
// its work.
func TestDockRemoveOwnedEdges(t *testing.T) {
	branches := func(t *testing.T, main string) string {
		out, _ := exec.Command("git", "-C", main, "branch", "--list", "feat/x", "feat/y").Output()
		return strings.Join(strings.Fields(string(out)), " ")
	}
	t.Run("a branch switched to", func(t *testing.T) {
		state, _, lines := built(t)
		path, main := state.Cargo.Dock.Path, state.Hangar.Repo.MainPath
		if out, err := exec.Command("git", "-C", path, "switch", "-q", "-c", "feat/y").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		state.Cargo.Dock.Branch = "feat/y"
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v", err)
		}
		if got := branches(t, main); got != "feat/x feat/y" {
			t.Errorf("branches = %q, want both kept", got)
		}
		if !lines.has("warn: kept branch feat/x, which bay dock created: the worktree was on feat/y. Delete it with git branch -d feat/x") {
			t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
		}
		if !lines.has("[worktree remove] [kept] branch feat/y: bay dock created feat/x, not it") {
			t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("a detached HEAD", func(t *testing.T) {
		state, _, lines := built(t)
		path, main := state.Cargo.Dock.Path, state.Hangar.Repo.MainPath
		if out, err := exec.Command("git", "-C", path, "checkout", "-q", "--detach").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		state.Cargo.Dock.Detached, state.Cargo.Dock.Commit = true, "abc1234"
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v", err)
		}
		if got := branches(t, main); got != "feat/x" {
			t.Errorf("branches = %q, want feat/x kept", got)
		}
		if !lines.has("warn: kept branch feat/x, which bay dock created: the worktree was on a detached HEAD. Delete it with " +
			"git branch -d feat/x") {
			t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("kept for its work on a branch switched to", func(t *testing.T) {
		state, _, lines := built(t)
		path := state.Cargo.Dock.Path
		if out, err := exec.Command("git", "-C", path, "switch", "-q", "-c", "feat/y").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		state.Cargo.Dock.Branch = "feat/y"
		if err := os.WriteFile(filepath.Join(path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if !lines.has("warn: kept branch feat/x, which bay dock created: the worktree was on feat/y. Delete it with " +
			"git branch -d feat/x") {
			t.Errorf("log:\n%s", strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("commits of main before the dock", func(t *testing.T) {
		state, fake, _ := shop(t)
		main := state.Hangar.Repo.MainPath
		if out, err := exec.Command("git", "-C", main, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q",
			"--allow-empty", "-m", "local").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		state, _, lines := builtFrom(t, state, fake)
		path := state.Cargo.Dock.Path
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v\n%s", err, strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("a file the cargo brought", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		state, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "tools\n"})
		state, _, lines := builtFrom(t, state, fake)
		path := state.Cargo.Dock.Path
		if _, err := os.Stat(filepath.Join(path, "tools.txt")); err != nil {
			t.Fatalf("the cargo brought no tools.txt: %v", err)
		}
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v\n%s", err, strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("a file the cargo brought, whose source in main changed after", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		state, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "node 20\n"})
		state, _, lines := builtFrom(t, state, fake)
		path := state.Cargo.Dock.Path
		if err := os.WriteFile(filepath.Join(state.Hangar.Repo.MainPath, "tools.txt"), []byte("node 22\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v\n%s", err, strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("a file the cargo brought, kept by bay reset --keep-volumes, whose source in main changed after", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		state, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "node 20\n"})
		state, _, _ = builtFrom(t, state, fake)
		path := state.Cargo.Dock.Path
		state.Hooks.Answers = fixed(state.Cargo.Dock.Modes)
		if err := DockResetKeepVolumes.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(state.Hangar.Repo.MainPath, "tools.txt"), []byte("node 22\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		dock, err := state.Hangar.Dock(t.Context(), "feat/x", state.Hangar.Repo.MainPath)
		if err != nil {
			t.Fatal(err)
		}
		if dock.Brought["tools.txt"] == "" {
			t.Fatalf("the reset dropped the hash: %v", dock.Brought)
		}
		lines := &log{}
		state.Console = lines
		if err := DockRemove.Run(t.Context(), &run.State{Hangar: state.Hangar, Console: state.Console, Cargo: state.Hangar.Load(dock)}); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v\n%s", err, strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("a tracked file the cargo lists, edited", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		state, fake, _ := shopWith(t, cfg, map[string]string{"tools.txt": "tools\n"}, nil)
		state, _, lines := builtFrom(t, state, fake)
		path := state.Cargo.Dock.Path
		if err := os.WriteFile(filepath.Join(path, "tools.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(filepath.Join(path, "tools.txt")); err != nil || string(data) != "mine\n" {
			t.Errorf("the edit went: %q, %v\n%s", data, err, strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("a file of the cargo that the user made or edited", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n    notes: {name: notes.txt, mode: copy}\n  services:", 1)
		for name, body := range map[string]string{"tools.txt": "edited\n", "notes.txt": "mine\n"} {
			state, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "tools\n"})
			state, _, lines := builtFrom(t, state, fake)
			path := state.Cargo.Dock.Path
			if err := os.WriteFile(filepath.Join(path, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := DockRemove.Run(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(filepath.Join(path, name)); err != nil || string(data) != body {
				t.Errorf("%s went: %q, %v\n%s", name, data, err, strings.Join(lines.lines, "\n"))
			}
		}
	})
	t.Run("kept for its work, then removed as the warning says", func(t *testing.T) {
		cfg := strings.Replace(shopConfig, "  services:", "    tools: {name: tools.txt, mode: copy}\n  services:", 1)
		state, fake, _ := shopWith(t, cfg, nil, map[string]string{"tools.txt": "tools\n"})
		state, _, lines := builtFrom(t, state, fake)
		path := state.Cargo.Dock.Path
		notes := filepath.Join(path, "notes.txt")
		if err := os.WriteFile(notes, []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if !lines.has("warn: feat/x keeps its worktree, which has uncommitted changes. Once that work is safe, run " +
			"bay undock feat/x --remove-worktree") {
			t.Fatalf("log:\n%s", strings.Join(lines.lines, "\n"))
		}
		if err := os.Remove(notes); err != nil {
			t.Fatal(err)
		}
		// main moves on while the worktree waits: the hash of the dock still tells the copy from work.
		if err := os.WriteFile(filepath.Join(state.Hangar.Repo.MainPath, "tools.txt"), []byte("tools 2\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		released, found, err := state.Hangar.Repo.Released(t.Context(), "feat-x")
		if err != nil || !found {
			t.Fatalf("Released = %v, %v", found, err)
		}
		again := &run.State{Hangar: state.Hangar, Console: state.Console, Cargo: state.Hangar.Load(released), Worktree: run.Worktree{Remove: true}}
		if err := DockRemoveReleased.Run(t.Context(), again); err != nil {
			t.Fatalf("the files of the cargo block the removal: %v", err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays: %v", err)
		}
	})
	t.Run("kept for its work on a branch that was there before", func(t *testing.T) {
		state, _, lines := built(t)
		state.Cargo.Dock.Owns = &bay.Owns{Worktree: true}
		if err := os.WriteFile(filepath.Join(state.Cargo.Dock.Path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		want := "Once that work is safe, run git worktree remove --force "
		if !slices.ContainsFunc(lines.lines, func(line string) bool { return strings.Contains(line, want) }) {
			t.Errorf("log lacks %q:\n%s", want, strings.Join(lines.lines, "\n"))
		}
	})
	t.Run("--force alone keeps work, with --remove-worktree it goes", func(t *testing.T) {
		state, _, _ := built(t)
		path := state.Cargo.Dock.Path
		if err := os.WriteFile(filepath.Join(path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		state.Force = true
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(path, "notes.txt")); err != nil {
			t.Errorf("--force alone took the work: %v", err)
		}
		state, _, _ = built(t)
		path = state.Cargo.Dock.Path
		if err := os.WriteFile(filepath.Join(path, "notes.txt"), []byte("mine\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		state.Force, state.Worktree.Remove = true, true
		if err := DockRemove.Run(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the worktree stays under --remove-worktree --force: %v", err)
		}
	})
	t.Run("a branch that was there before, under --remove-worktree and prune", func(t *testing.T) {
		for _, merged := range []bool{false, true} {
			state, _, lines := built(t)
			main := state.Hangar.Repo.MainPath
			state.Cargo.Dock.Owns = &bay.Owns{Worktree: true}
			state.Worktree.Remove, state.Worktree.Merged = true, merged
			if err := DockRemove.Run(t.Context(), state); err != nil {
				t.Fatal(err)
			}
			if got := branches(t, main); got != "feat/x" {
				t.Errorf("merged %v: branches = %q, want feat/x kept\n%s", merged, got, strings.Join(lines.lines, "\n"))
			}
		}
	})
}
