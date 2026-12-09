package bay

import (
	"slices"
	"testing"

	"github.com/emaiax/bay/internal/git"
)

// A dock is shared by the docks whose sources name the branch its state file records, items sorted by id. A dock that
// passes through it does not count, and main is shared by none here
func TestDockSharedBy(t *testing.T) {
	source := Dock{Worktree: git.Worktree{Path: "/w/api", Branch: "feat/other"}, Created: "feat/api", Slot: 1}
	dockAt := func(path, branch string, sources Sources) Dock {
		return Dock{Worktree: git.Worktree{Path: path, Branch: branch}, Slot: 2, Sources: sources}
	}
	docks := []Dock{
		source,
		dockAt("/w/web", "feat/web", Sources{"db": {From: "feat/api"}, "cache": {From: "feat/api"}, "s3": {From: ""}}),
		dockAt("/w/via", "feat/via", Sources{"db": {From: "", Via: []string{"feat/api"}}}),
	}
	got := source.SharedBy(docks)
	if len(got) != 1 || got[0].Dock.Branch != "feat/web" || !slices.Equal(got[0].Items, []string{"cache", "db"}) {
		t.Errorf("SharedBy = %+v", got)
	}
	main := Dock{Worktree: git.Worktree{Path: "/w"}, Slot: MainSlot}
	if got := main.SharedBy(append(docks, dockAt("/w/m", "feat/m", Sources{"db": {From: ""}}))); got != nil {
		t.Errorf("main SharedBy = %+v", got)
	}
}
