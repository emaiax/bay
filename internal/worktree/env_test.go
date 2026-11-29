package worktree

import (
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/config"
)

func TestEnv(t *testing.T) {
	cfg := config.Config{Path: "/repo/.bay.yaml", Project: "orbit"}
	offset := 30
	worktree := Checkout{Path: "/repo/.worktrees/x", Branch: "Feat/X", Dock: 2, Offset: &offset, Modes: Modes{{"db-data", "copy"}}}
	got := Env(worktree, cfg, Vars{{Name: "BAY_PORT_SOL_3000", Value: "13030"}}, "/repo")
	want := Vars{{Name: "BAY_NAME", Value: "feat-x"}, {Name: "BAY_DOCK", Value: "2"}, {Name: "BAY_PROJECT", Value: "orbit-feat-x"},
		{Name: "COMPOSE_PROJECT_NAME", Value: "orbit-feat-x"}, {Name: "BAY_HOST", Value: "feat-x.orbit.localhost"},
		{Name: "BAY_MAIN", Value: "/repo"}, {Name: "BAY_CONFIG_DIR", Value: "/repo"}, {Name: "BAY_INHERIT_DB_DATA", Value: "copy"},
		{Name: "BAY_PORT_SOL_3000", Value: "13030"}}
	if !slices.Equal(got, want) {
		t.Errorf("Env =\n%v\nwant\n%v", got, want)
	}
	main := Env(Checkout{Path: "/repo", Branch: "main", Offset: new(int)}, cfg, nil, "/repo")
	if _, ok := main.Get("BAY_NAME"); ok || main[0].Name != "BAY_DOCK" {
		t.Errorf("main env = %v", main)
	}
	parent := map[string]string{"BAY_NAME": "old", "BAY_OLD": "1", "BAY-BAD": "x", "HOME": "/h", "BAY_DOCK": "9"}
	if stale := Stale(main, parent); !slices.Equal(stale, []string{"BAY_NAME", "BAY_OLD"}) {
		t.Errorf("Stale = %v", stale)
	}
	child := Child(main, parent)
	if last := child[len(child)-1]; last.Name != "BAY_OLD" || !last.Unset || len(child.Shown()) != len(main) {
		t.Errorf("Child = %v", child)
	}
	block := Block(got)
	if len(block) != 3 || block[0].Name != "COMPOSE_PROJECT_NAME" || block[2].Name != "BAY_PORT_SOL_3000" {
		t.Errorf("Block = %v", block)
	}
}

func TestNames(t *testing.T) {
	if Name("Feat/Warp_Drive") != "feat-warp-drive" || Project("orbit", "") != "orbit" || Project("orbit", "x") != "orbit-x" ||
		Host("orbit", "x") != "x.orbit.localhost" || Host("orbit", "") != "orbit.localhost" || Network("orbit-x") != "orbit-x_bay" ||
		EnvKey("db-data.v2") != "DB_DATA_V2" {
		t.Error("a name differs from docs/spec/runtime.md")
	}
}

// Block keeps a stale BAY_PORT_* with no value, and a dotenv file gets it empty.
func TestBlockKeepsStalePorts(t *testing.T) {
	vars := Child(Vars{{Name: "COMPOSE_PROJECT_NAME", Value: "x"}, {Name: "BAY_HOST", Value: "h"}, {Name: "A", Value: "1"}},
		map[string]string{"BAY_PORT_OLD_1": "1", "HOME": "/h"})
	want := Vars{{Name: "COMPOSE_PROJECT_NAME", Value: "x"}, {Name: "BAY_HOST", Value: "h"},
		{Name: "BAY_PORT_OLD_1", Unset: true}}
	if got := Block(vars); !slices.Equal(got, want) {
		t.Errorf("Block = %v, want %v", got, want)
	}
}
