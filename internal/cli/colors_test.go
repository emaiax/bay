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
	"github.com/emaiax/bay/internal/workflow/run"
)

// gallery is testdata/golden/colors.ansi: every kind of line the log prints on a terminal, in color. just colors
// shows it, so a change of palette shows in one screen.
const gallery = "testdata/golden/colors.ansi"

// TestColorGallery prints a session with every kind of line through the log with color on, and compares it with the
// gallery, or writes the gallery with -update.
func TestColorGallery(t *testing.T) {
	var out bytes.Buffer
	log := newLog(&out, &out, "info", false, true)
	log.tree, log.forceColor = true, true
	start := log.start
	log.now = func() time.Time { start = start.Add(150 * time.Millisecond); return start }

	log.Begin("worktree create")
	log.Step("worktree create", "worktree "+run.Name("orbit-feat-warp-drive")+" from "+run.Name("origin/develop"))
	log.Step("worktree create", "checked out in ~/code/orbit/.worktrees/orbit-feat-warp-drive")
	log.End("worktree create", 300*time.Millisecond, nil)
	log.Begin("dock write state")
	log.Step("dock write state", run.Name("feat/warp-drive")+" docked at slot "+run.Count("1"))
	log.End("dock write state", 10*time.Millisecond, nil)
	log.Begin("cargo run before")
	log.Step("cargo run before", "skip: no before command")
	log.End("cargo run before", 0, nil)
	log.Begin("cargo bring files")
	log.List("cargo bring files", "from "+run.Name("main")+" to dock "+run.Name("feat-warp-drive"), "",
		[]string{"[kept] idp-users.yaml", "[linked] .tool-versions"})
	log.End("cargo bring files", 20*time.Millisecond, nil)
	log.Begin("cargo connect services")
	log.Step("cargo connect services", "dock "+run.Name("orbit-feat-warp-drive_bay")+" to main")
	log.Engine("docker", "network connect", "orbit-feat-warp-drive_bay terra", 60*time.Millisecond)
	log.Unchanged("docker", "network connect", "orbit-feat-warp-drive_bay proxima", "already connected")
	log.End("cargo connect services", 20*time.Millisecond, nil)
	log.Begin("cargo drop volumes")
	log.Engine("docker", "volume rm", "orbit-feat-warp-drive_terra_data", 12*time.Millisecond)
	log.Step("cargo drop volumes", run.Counted(1, "volume")+" of the dock")
	log.End("cargo drop volumes", 12*time.Millisecond, nil)
	log.Begin("network create")
	log.Step("network create", "orbit-feat-warp-drive_bay")
	log.Engine("docker", "network create", "orbit-feat-warp-drive_bay", 35*time.Millisecond)
	log.End("network create", 35*time.Millisecond, nil)
	log.Begin("cargo run after")
	log.Step("cargo run after", "fresh: "+run.Name("db"))
	writer, _, done := log.Nest("cargo run after")
	end := log.Command("cargo run after", "db", "just migrate")
	writer.Write([]byte("applied 001_add_outposts\napplied 002_add_missions\n")) //nolint:errcheck // a buffer
	done()
	end()
	log.End("cargo run after", 2*time.Second, nil)
	log.Warn("the worktrees lose terra of main until bay start in main dock")
	log.Begin("container start")
	log.Calling("docker", "compose up", "-d --wait")
	event, end := log.Progress("orbit-feat-warp-drive")
	for _, line := range []engine.ComposeLine{
		{ID: "Network orbit-feat-warp-drive_default", Status: "Done", Text: "Created"},
		{ID: "Container orbit-feat-warp-drive-terra-1", Status: "Working", Text: "Waiting"},
		{ID: "Container orbit-feat-warp-drive-sol-1", Status: "Working", Text: "Waiting"},
		{Message: `Warning: No resource found to remove for project "orbit-feat-warp-drive".`, Level: "warning"},
		{ID: "Container orbit-feat-warp-drive-terra-1", Status: "Done", Text: "Healthy"},
		{ID: "Container orbit-feat-warp-drive-probe-1", Status: "Done", Text: "Exited"},
		{ID: "Container orbit-feat-warp-drive-sol-1", Status: "Error", Text: "Error"},
	} {
		event(line)
	}
	end()
	log.Engine("docker", "compose up", "-d --wait", 37*time.Second)
	log.Step("container start", "1 of 2 containers up. Exited: sol (1)")
	log.End("container start", 37*time.Second, nil)
	log.Begin("network remove")
	log.End("network remove", 0, errors.New("boom"))
	log.Error("sol exited with 1\nThe worktree stays for diagnosis. Run bay undock feat/warp-drive --remove-worktree --force")
	// What bay start prints after the steps, as bay print-urls, and the lines of bay env.
	log.Hold()
	ink := func(color, text string) string { return log.paint(&out, color, text, "") }
	links := []bay.Link{{Service: "bridge", Target: 8081, URL: "http://feat-warp-drive.orbit.localhost:28069"},
		{Service: "sol", Target: 3000, URL: "http://feat-warp-drive.orbit.localhost:22988"}}
	out.WriteString(strings.Join(urlLines("feat/warp-drive", false, "feat-warp-drive.orbit.localhost", links,
		ink), "\n") + "\n\n")
	out.WriteString(envLines(bay.Vars{{Name: "BAY_DOCK", Value: "1"}, {Name: "BAY_HOST",
		Value: "feat-warp-drive.orbit.localhost"}}, ink))
	log.Close()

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
