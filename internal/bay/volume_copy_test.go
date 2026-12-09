package bay

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine/enginetest"
	"github.com/emaiax/bay/internal/git"
)

// CopyVolumes stops the containers of main that use a copied volume, copies, and starts them again even when the
// copy fails, telling the step each event in order
func TestCopyVolumes(t *testing.T) {
	copies := []VolumeCopy{{Key: "pgdata", From: "shop_pgdata", To: "shop-x_pgdata"},
		{Key: "cache", From: "shop_cache", To: "shop-x_cache", Missing: true}}
	for _, fails := range []bool{false, true} {
		fake := &enginetest.Fake{Projects: map[string][]enginetest.Container{"shop": {enginetest.Running("shop-db-1", "db"), enginetest.Running("shop-web-1", "web")}},
			Fail: map[string]error{}}
		if fails {
			fake.Fail["CopyVolume"] = errors.New("no space")
		}
		hangar := &Hangar{Config: config.Config{Project: "shop"}, Engine: fake}
		loaded := hangar.Load(Dock{Worktree: git.Worktree{Path: "/x", Branch: "x"}, Slot: 1})
		var events []string
		err := loaded.CopyVolumes(t.Context(), copies, []string{"db", "s3"}, CopyEvents{
			Stopped: func(containers []string) { events = append(events, "stopped "+containers[0]) },
			Copied:  func(key string) { events = append(events, "copied "+key) },
			Started: func(containers []string) { events = append(events, "started "+containers[0]) },
		})
		want := []string{"stopped shop-db-1", "copied pgdata", "started shop-db-1"}
		if fails {
			want = []string{"stopped shop-db-1", "started shop-db-1"}
		}
		if (err != nil) != fails || !slices.Equal(events, want) {
			t.Errorf("fails %v: CopyVolumes = %v with events %q, want %q", fails, err, events, want)
		}
		if asked := slices.DeleteFunc(slices.Clone(fake.Calls), func(call string) bool {
			return !strings.HasPrefix(call, "RunningServices")
		}); !slices.Equal(asked, []string{"RunningServices shop"}) {
			t.Errorf("fails %v: asked docker %q, want one call for every service of main", fails, asked)
		}
		if !slices.Contains(fake.Calls, "Start shop-db-1") || slices.Contains(fake.Calls, "CreateVolume shop-x_cache") {
			t.Errorf("fails %v: calls %q, want main started again and no volume made for cache", fails, fake.Calls)
		}
	}
}
