package cli

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/worktree"
)

// gallery is testdata/golden/colors.ansi: every kind of line the log prints on a terminal, in color. just colors
// shows it, so a change of palette shows in one screen.
const gallery = "testdata/golden/colors.ansi"

// TestColorGallery prints a session with every kind of line through the log with color on, and compares it with the
// gallery, or writes the gallery with -update.
func TestColorGallery(t *testing.T) {
	var out bytes.Buffer
	l := NewLog(&out, &out, "info", false, true)
	l.tree, l.forceColor = true, true
	at := l.start
	l.now = func() time.Time { at = at.Add(150 * time.Millisecond); return at }

	l.Begin("worktree create")
	l.Step("worktree create", "worktree "+bay.Name("orbit-feat-warp-drive")+" from "+bay.Name("origin/develop"))
	l.Step("worktree create", "checked out in ~/code/orbit/.worktrees/orbit-feat-warp-drive")
	l.End("worktree create", 300*time.Millisecond, nil)
	l.Begin("cargo run before")
	l.Step("cargo run before", "skip: no before command")
	l.End("cargo run before", 0, nil)
	l.Begin("cargo bring files")
	l.List("cargo bring files", "from "+bay.Name("main")+" to dock "+bay.Name("feat-warp-drive"), "",
		[]string{"[kept] idp-users.yaml", "[linked] .tool-versions"})
	l.End("cargo bring files", 20*time.Millisecond, nil)
	l.Begin("cargo connect services")
	l.Step("cargo connect services", "dock "+bay.Name("orbit-feat-warp-drive_bay")+" to main")
	l.Engine("docker", "network connect", "orbit-feat-warp-drive_bay terra", 60*time.Millisecond)
	l.Unchanged("docker", "network connect", "orbit-feat-warp-drive_bay proxima", "already connected")
	l.End("cargo connect services", 20*time.Millisecond, nil)
	l.Begin("cargo drop volumes")
	l.Engine("docker", "volume rm", "orbit-feat-warp-drive_terra_data", 12*time.Millisecond)
	l.Step("cargo drop volumes", bay.Counted(1, "volume")+" of the dock")
	l.End("cargo drop volumes", 12*time.Millisecond, nil)
	l.Begin("network create")
	l.Step("network create", "orbit-feat-warp-drive_bay")
	l.Engine("docker", "network create", "orbit-feat-warp-drive_bay", 35*time.Millisecond)
	l.End("network create", 35*time.Millisecond, nil)
	l.Begin("cargo run after")
	l.Step("cargo run after", "fresh: "+bay.Name("db"))
	w, done := l.Nest("cargo run after")
	end := l.Command("cargo run after", "db", "just migrate")
	w.Write([]byte("applied 001_add_outposts\napplied 002_add_missions\n")) //nolint:errcheck // a buffer
	done()
	end()
	l.End("cargo run after", 2*time.Second, nil)
	l.Warn("the worktrees lose terra of main until bay start in main dock")
	l.Begin("containers start")
	l.Calling("docker", "compose up", "-d --wait")
	event, end := l.Progress("orbit-feat-warp-drive")
	for _, e := range []engine.ComposeLine{
		{ID: "Network orbit-feat-warp-drive_default", Status: "Done", Text: "Created"},
		{ID: "Container orbit-feat-warp-drive-terra-1", Status: "Working", Text: "Waiting"},
		{ID: "Container orbit-feat-warp-drive-sol-1", Status: "Working", Text: "Waiting"},
		{Message: `Warning: No resource found to remove for project "orbit-feat-warp-drive".`, Level: "warning"},
		{ID: "Container orbit-feat-warp-drive-terra-1", Status: "Done", Text: "Healthy"},
		{ID: "Container orbit-feat-warp-drive-probe-1", Status: "Done", Text: "Exited"},
		{ID: "Container orbit-feat-warp-drive-sol-1", Status: "Error", Text: "Error"},
	} {
		event(e)
	}
	end()
	l.Engine("docker", "compose up", "-d --wait", 37*time.Second)
	l.Step("containers start", "1 of 2 containers up. Exited: sol (1)")
	l.End("containers start", 37*time.Second, nil)
	l.Begin("network remove")
	l.End("network remove", 0, errors.New("boom"))
	l.Error("sol exited with 1\nThe worktree stays for diagnosis. Run bay undock feat/warp-drive --remove-worktree --force")
	// What bay start prints after the steps, as bay print-urls, and the lines of bay env.
	l.Hold()
	ink := func(color, text string) string { return l.paint(&out, color, text, "") }
	links := []bay.Link{{Service: "bridge", Target: 8081, URL: "http://feat-warp-drive.orbit.localhost:28069"},
		{Service: "sol", Target: 3000, URL: "http://feat-warp-drive.orbit.localhost:22988"}}
	out.WriteString(strings.Join(urlLines("feat/warp-drive", false, "feat-warp-drive.orbit.localhost", links,
		ink), "\n") + "\n\n")
	out.WriteString(EnvLines(worktree.Vars{{Name: "BAY_DOCK", Value: "1"}, {Name: "BAY_HOST",
		Value: "feat-warp-drive.orbit.localhost"}}, ink))
	l.Close()

	if *update {
		if err := os.WriteFile(gallery, out.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(gallery)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), want) {
		t.Errorf("the colors changed: run go test ./internal/cli -run TestColorGallery -update and check just colors\ngot\n%q", out.String())
	}
}
