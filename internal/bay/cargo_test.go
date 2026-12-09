package bay

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/git"
)

// Compose runs docker compose config once while the Compose file and the .env of the dock stay the same, and again
// once a step rewrites the .env
func TestComposeRunsOnceWhileItsFilesStay(t *testing.T) {
	main, dir := t.TempDir(), t.TempDir()
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(main, "compose.yaml"), "services: {}\n")
	write(filepath.Join(dir, "compose.yaml"), "services: {}\n")
	write(filepath.Join(dir, ".env"), "PORT=4030\n")
	hangar := &Hangar{Repo: Repo{git.Repo{MainPath: main}}, Config: config.Config{Project: "shop"}}
	loaded := hangar.Load(Dock{Worktree: git.Worktree{Path: dir, Branch: "feat"}, Slot: 1})
	if loaded.Project() == "shop" {
		t.Fatalf("the dock has the project of main")
	}
	text := `{"name": "shop", "services": {}}`
	fake := &enginetest.Fake{Configs: map[string]string{"shop": text, loaded.Project(): text}}
	hangar.Engine = fake
	runs := func() int {
		return len(slices.DeleteFunc(slices.Clone(fake.Calls), func(call string) bool {
			return !strings.HasPrefix(call, "ComposeConfig "+loaded.Project()+" ")
		}))
	}

	for range 2 {
		if _, err := loaded.Compose(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if got := runs(); got != 1 {
		t.Errorf("compose config of the dock ran %d times for the same files, want 1: %q", got, fake.Calls)
	}

	write(filepath.Join(dir, ".env"), "PORT=4031\n")
	if _, err := loaded.Compose(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := runs(); got != 2 {
		t.Errorf("compose config of the dock ran %d times after the .env changed, want 2: %q", got, fake.Calls)
	}

	hangar.ForgetCompose()
	if _, err := loaded.Compose(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := runs(); got != 3 {
		t.Errorf("compose config of the dock ran %d times after ForgetCompose, want 3: %q", got, fake.Calls)
	}
}

// A hook or bay exec run from a git hook must not reach the repo of that hook.
func TestEnvironDropsTheGitDirOfAHook(t *testing.T) {
	cargo := Cargo{Hangar: &Hangar{Env: map[string]string{"GIT_DIR": "/x/.git", "GIT_INDEX_FILE": "i", "HOME": "/h",
		"GIT_CONFIG_COUNT": "1"}}}
	got := cargo.Environ(Vars{{Name: "BAY_DOCK", Value: "1"}})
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
		c    Dock
		want []string
	}{
		{"worktree", Dock{Worktree: git.Worktree{Path: dir}, Slot: 1}, []string{"PHX_HOST", "PORT", "MULTI", "ONE", "COMPOSE_PROJECT_NAME"}},
		{"main", Dock{Worktree: git.Worktree{Path: dir}, Slot: MainSlot}, nil},
		{"no .env", Dock{Worktree: git.Worktree{Path: t.TempDir()}, Slot: 1}, nil},
	}
	for _, test := range cases {
		if got := (Cargo{Dock: test.c}).DotenvNames(); !slices.Equal(got, test.want) {
			t.Errorf("%s: DotenvNames = %q, want %q", test.name, got, test.want)
		}
	}
	// A hook or bay exec in the worktree gets the same: no PHX_HOST of the shell, and PATH as it was.
	cargo := Cargo{Hangar: &Hangar{Env: map[string]string{"PHX_HOST": "main.localhost", "PATH": "/bin"}},
		Dock: Dock{Worktree: git.Worktree{Path: dir}, Slot: 1}}
	if got, want := cargo.Environ(nil), []string{"PATH=/bin"}; !slices.Equal(got, want) {
		t.Errorf("Environ = %q, want %q", got, want)
	}
	// The dotenv vars that bay expands while it writes that .env still see the shell.
	if got, want := cargo.VarsEnviron(nil), []string{"PATH=/bin", "PHX_HOST=main.localhost"}; !slices.Equal(got, want) {
		t.Errorf("VarsEnviron = %q, want %q", got, want)
	}
}

func TestDockEnv(t *testing.T) {
	cfg := config.Config{Path: "/repo/.bay.yaml", Project: "orbit"}
	offset := 30
	dock := Dock{Worktree: git.Worktree{Path: "/repo/.worktrees/x", Branch: "Feat/X"}, Slot: 2, Offset: &offset,
		Modes: Modes{{ID: "db-data", Mode: "copy"}}}
	got := dockEnv(dock, cfg, Vars{{Name: "BAY_PORT_SOL_3000", Value: "13030"}}, "/repo")
	want := Vars{{Name: "BAY_NAME", Value: "feat-x"}, {Name: "BAY_DOCK", Value: "2"}, {Name: "BAY_PROJECT", Value: "orbit-feat-x"},
		{Name: "COMPOSE_PROJECT_NAME", Value: "orbit-feat-x"}, {Name: "BAY_HOST", Value: "feat-x.orbit.localhost"},
		{Name: "BAY_MAIN", Value: "/repo"}, {Name: "BAY_CONFIG_DIR", Value: "/repo"}, {Name: "BAY_INHERIT_DB_DATA", Value: "copy"},
		{Name: "BAY_PORT_SOL_3000", Value: "13030"}}
	if !slices.Equal(got, want) {
		t.Errorf("dockEnv =\n%v\nwant\n%v", got, want)
	}
	main := dockEnv(Dock{Worktree: git.Worktree{Path: "/repo", Branch: "main"}, Offset: new(int)}, cfg, nil, "/repo")
	if _, ok := main.Get("BAY_NAME"); ok || main[0].Name != "BAY_DOCK" {
		t.Errorf("main env = %v", main)
	}
	parent := map[string]string{"BAY_NAME": "old", "BAY_OLD": "1", "BAY-BAD": "x", "HOME": "/h", "BAY_DOCK": "9"}
	if stale := Stale(main, parent); !slices.Equal(stale, []string{"BAY_NAME", "BAY_OLD"}) {
		t.Errorf("Stale = %v", stale)
	}
	child := child(main, parent)
	if last := child[len(child)-1]; last.Name != "BAY_OLD" || !last.Unset || len(child.Shown()) != len(main) {
		t.Errorf("Child = %v", child)
	}
	block := Block(got)
	if len(block) != 3 || block[0].Name != "COMPOSE_PROJECT_NAME" || block[2].Name != "BAY_PORT_SOL_3000" {
		t.Errorf("Block = %v", block)
	}
}
