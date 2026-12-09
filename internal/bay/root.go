package bay

import (
	"os"

	"github.com/emaiax/bay/internal/bay/cargo"
)

// inWorktree runs act on the worktree at path opened as a root, which refuses a name that leaves it through a link,
// as a directory the branch versions as a link out. The error names the file
func inWorktree(path, name string, act func(root *os.Root) error) error {
	err := func() error {
		root, err := os.OpenRoot(path)
		if err != nil {
			return err
		}
		defer root.Close() //nolint:errcheck // the error of act is the one to report

		return act(root)
	}()
	if err != nil {
		return Errorf("files: cannot write %s in the worktree: %v", name, err)
	}

	return nil
}

// hashIn gives the hash of the file name of root
func hashIn(root *os.Root, name string) (string, error) {
	file, err := root.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close() //nolint:errcheck // a read-only file

	return cargo.HashOf(file)
}
