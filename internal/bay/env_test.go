package bay

import (
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/bay/config"
)

func TestNames(t *testing.T) {
	if nameOf("Feat/Warp_Drive") != "feat-warp-drive" || projectOf("orbit", "") != "orbit" ||
		projectOf("orbit", "x") != "orbit-x" || hostOf("orbit", "x") != "x.orbit.localhost" ||
		hostOf("orbit", "") != "orbit.localhost" || networkOf("orbit-x") != "orbit-x_bay" ||
		config.EnvKey("db-data.v2") != "DB_DATA_V2" {
		t.Error("a name differs from docs/spec/runtime.md")
	}
}

// Block keeps a stale BAY_PORT_* with no value, and a dotenv file gets it empty.
func TestBlockKeepsStalePorts(t *testing.T) {
	vars := child(Vars{{Name: "COMPOSE_PROJECT_NAME", Value: "x"}, {Name: "BAY_HOST", Value: "h"}, {Name: "A", Value: "1"}},
		map[string]string{"BAY_PORT_OLD_1": "1", "HOME": "/h"})
	want := Vars{{Name: "COMPOSE_PROJECT_NAME", Value: "x"}, {Name: "BAY_HOST", Value: "h"},
		{Name: "BAY_PORT_OLD_1", Unset: true}}
	if got := Block(vars); !slices.Equal(got, want) {
		t.Errorf("Block = %v, want %v", got, want)
	}
}

// The modes print as --inherit takes them, with the dock an item shares from
func TestModesLine(t *testing.T) {
	modes := Modes{{ID: "db", Mode: "share"}, {ID: "cache", Mode: "fresh"}}
	if got := modes.Line(Sources{"db": {From: "feat/api"}}); got != "db=share@feat/api cache=fresh" {
		t.Errorf("Line = %q", got)
	}
}
