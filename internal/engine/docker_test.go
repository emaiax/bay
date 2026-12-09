package engine

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// The bytes of each size docker system df prints.
func TestBytesOf(t *testing.T) {
	sizes := []any{"1.2GB", "512B", "3kB", "3KB", "1.5XB", "abc", nil, "0B", "2.5MB"}
	want := []int64{1200000000, 512, 3000, 3000, 2, 0, 0, 0, 2500000}
	got := make([]int64, len(sizes))
	for i, size := range sizes {
		got[i] = bytesOf(size)
	}
	if !slices.Equal(got, want) {
		t.Errorf("bytesOf = %v, want %v", got, want)
	}
}

func TestRows(t *testing.T) {
	got := rows("a\tb\n\nc\n")
	if len(got) != 2 || !slices.Equal(got[0], []string{"a", "b"}) || cell(got[1], 1) != "" {
		t.Errorf("rows = %q", got)
	}
}

func TestFor(t *testing.T) {
	if _, err := For("docker", nil, "/", nil, nil); err != nil {
		t.Errorf("docker: %v", err)
	}
	podman, err := For("podman", nil, "/", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := podman.Volumes(t.Context()); err == nil || err.Error() != "engine podman is not supported yet, use docker" {
		t.Errorf("podman: %v", err)
	}
}

// docker sees the environment the engine was given, the one of cli.Deps.Env, and none of the process of bay
func TestDockerRunsWithItsEnv(t *testing.T) {
	bin := fakeDocker(t, `[ "$BAY_PROBE" = given ] && [ -z "$BAY_HIDDEN" ] || exit 9`)
	t.Setenv("BAY_HIDDEN", "process")
	docker := NewDocker(nil, bin).WithEnv([]string{"BAY_PROBE=given"})
	if _, err := docker.Volumes(t.Context()); err != nil {
		t.Errorf("docker did not see its env alone: %v", err)
	}
}

// shown is a log that writes each event of Compose to w as one line, or nowhere when w is nil, as under --quiet.
type shown struct{ w io.Writer }

func (shown) Debug(string) {}

func (shown) Engine(string, string, string, time.Duration) {}

func (shown) Unchanged(string, string, string, string) {}

func (shown) Calling(string, string, string) {}

func (shown) Ended() {}

func (shown shown) Progress(string) (func(ComposeLine), func()) {
	if shown.w == nil {
		return nil, func() {}
	}
	// Write, not io.WriteString: a writer that embeds bytes.Buffer would skip its own Write.
	return func(line ComposeLine) { shown.w.Write([]byte(line.String() + "\n")) }, func() {} //nolint:errcheck // a test buffer
}

// fakeDocker puts a docker that runs script first in PATH, and gives its directory.
func fakeDocker(t *testing.T, script string) string {
	bin := t.TempDir()
	// The scripts use sleep, head, ls and tr, which the Nix build sandbox leaves out of /usr/bin and /bin. The engine
	// runs docker with only the env of WithEnv, often none, so the script sets its own PATH to the test's coreutils
	tools := "/usr/bin:/bin"
	if sleep, err := exec.LookPath("sleep"); err == nil {
		tools = filepath.Dir(sleep) + ":" + tools
	}
	header := "#!/bin/sh\nPATH=" + tools + "\nexport PATH\n"
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(header+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	return bin
}

// The engine runs docker with no env of its own unless WithEnv gives one, and the fake still finds coreutils then,
// in the Nix build sandbox too.
func TestFakeDockerFindsCoreutilsWithAnEmptyEnv(t *testing.T) {
	bin := fakeDocker(t, "sleep 0 && echo slept\n")
	cmd := exec.Command(filepath.Join(bin, "docker"))
	cmd.Env = []string{}
	if out, err := cmd.CombinedOutput(); string(out) != "slept\n" {
		t.Errorf("fake docker printed %q, %v", out, err)
	}
}
