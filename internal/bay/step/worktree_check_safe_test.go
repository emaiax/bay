package step

import (
	"os"
	"path/filepath"
	"testing"
)

// A link compares its target, and a copy is bay's with the hash of the dock or the bytes of its source.
func TestBrought(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	source := write("source", "node 22\n")
	copied := write("copy", "node 20\n")
	link := filepath.Join(dir, "link")
	if err := os.Symlink(source, link); err != nil {
		t.Fatal(err)
	}
	hash, err := fileHash(copied)
	if err != nil {
		t.Fatal(err)
	}
	same, _ := fileHash(source)
	cases := []struct {
		name, path, source, hash string
		want                     bool
	}{
		{"a link to its source", link, source, "", true},
		{"a link to another file", link, copied, "", false},
		{"a link with a hash", link, source, hash, true},
		{"a copy with its hash, whose source changed", copied, source, hash, true},
		{"a copy with its hash and no source", copied, "", hash, true},
		{"a copy with another hash that holds what its source holds", copied, copied, same, true},
		{"a copy with another hash, not as its source", copied, source, same, false},
		{"a copy with no hash, as its source", copied, copied, "", true},
		{"a copy with no hash, not as its source", copied, source, "", false},
		{"a file with neither", copied, "", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := brought(c.path, c.source, c.hash); got != c.want {
				t.Errorf("= %v, want %v", got, c.want)
			}
		})
	}
}
