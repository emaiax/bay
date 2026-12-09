package bay

import (
	"reflect"
	"testing"

	"github.com/emaiax/bay/internal/git"
)

// feat/web shares db from feat/api through feat/mid, and cache from a branch no longer docked
func TestShareGraph(t *testing.T) {
	main := Dock{Worktree: git.Worktree{Path: "/shop", Branch: "main"}}
	api := Dock{Worktree: git.Worktree{Path: "/shop/.worktrees/api", Branch: "feat/api"}, Created: "feat/api", Slot: 1}
	mid := Dock{Worktree: git.Worktree{Path: "/shop/.worktrees/mid", Branch: "feat/mid"}, Created: "feat/mid", Slot: 4,
		Sources: Sources{"db": {From: "feat/api"}}}
	web := Dock{Worktree: git.Worktree{Path: "/shop/.worktrees/web", Branch: "feat/web"}, Created: "feat/web", Slot: 2,
		Sources: Sources{"db": {From: "feat/api", Via: []string{"feat/mid"}}, "cache": {From: "feat/gone"}}}
	docks := []Dock{main, api, mid, web}

	want := []SourceSlots{{ItemID: "cache", From: "feat/gone"}, {ItemID: "db", From: "1", Via: []string{"4"}}}
	if got := web.SourceSlots(docks); !reflect.DeepEqual(got, want) {
		t.Errorf("SourceSlots = %+v, want %+v", got, want)
	}
	if got := DockOf("", docks); got != "main" {
		t.Errorf("DockOf of no branch = %q, want main", got)
	}
	for dock, want := range map[*Dock]int{&main: 0, &api: 2, &mid: 0, &web: 0} {
		if got := dock.ConsumerCount(docks); got != want {
			t.Errorf("ConsumerCount of %s = %d, want %d", dock.Branch, got, want)
		}
	}
	sizes := map[string]int64{"shop-feat-api_db": 10, "shop-feat-api_s3": 5, "shop-feat-api-2_db": 100}
	if got := VolumeSize(sizes, "shop-feat-api"); got != 15 {
		t.Errorf("VolumeSize = %d, want 15: shop-feat-api-2 is another project", got)
	}
}
