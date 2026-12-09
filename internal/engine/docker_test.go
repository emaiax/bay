package engine

import (
	"slices"
	"testing"
)

// The bytes of each size docker system df prints.
func TestBytesOf(t *testing.T) {
	sizes := []any{"1.2GB", "512B", "3kB", "3KB", "1.5XB", "abc", nil, "0B", "2.5MB"}
	want := []int64{1200000000, 512, 3000, 3000, 2, 0, 0, 0, 2500000}
	got := make([]int64, len(sizes))
	for i, s := range sizes {
		got[i] = bytesOf(s)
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
	if _, err := For("docker", nil, "/", nil); err != nil {
		t.Errorf("docker: %v", err)
	}
	podman, err := For("podman", nil, "/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := podman.Volumes(t.Context()); err == nil || err.Error() != "engine podman is not supported yet, use docker" {
		t.Errorf("podman: %v", err)
	}
}
