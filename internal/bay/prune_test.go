package bay

import (
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/git"
)

func TestKeepSources(t *testing.T) {
	dockOf := func(branch string, from ...string) Dock {
		sources := Sources{}
		for _, source := range from {
			sources["db-"+source] = Source{From: source}
		}
		return Dock{Worktree: git.Worktree{Path: "/" + branch, Branch: branch}, Slot: 1, Sources: sources}
	}
	branches := func(docks []Dock) []string {
		names := make([]string, len(docks))
		for i, docked := range docks {
			names[i] = docked.Branch
		}
		return names
	}

	// b shares from a: both go, b first, so a failure of b keeps its source
	source, consumer := dockOf("a"), dockOf("b", "a")
	candidates, kept := keepSources([]Dock{source, consumer}, []Dock{source, consumer})
	if got := branches(candidates); !slices.Equal(got, []string{"b", "a"}) || kept != nil {
		t.Errorf("keepSources = %v, %v, want [b a] and none kept", got, kept)
	}

	// c stays and shares from b, which shares from a: both stay as sources, b first
	stays := dockOf("c", "b")
	candidates, kept = keepSources([]Dock{source, consumer, stays}, []Dock{source, consumer})
	if len(candidates) != 0 || len(kept) != 2 || kept[0].Dock.Branch != "b" || kept[1].Dock.Branch != "a" {
		t.Fatalf("keepSources = %v, %+v, want none and b then a kept", branches(candidates), kept)
	}
	if consumers := kept[0].Consumers; len(consumers) != 1 || consumers[0].Dock.Branch != "c" {
		t.Errorf("consumers of b = %+v, want c", consumers)
	}
}
