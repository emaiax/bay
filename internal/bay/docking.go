package bay

import (
	"context"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay/dock"
)

// What docks a worktree and what releases it: the override and the state file of a dock

// WriteOverride writes override into the dock, and gives the name of its file
func (loaded Cargo) WriteOverride(override dock.Override) (string, error) {
	name := loaded.Hangar.Repo.ComposeFiles().Override()

	return name, inWorktree(loaded.Dock.Path, name, func(root *os.Root) error {
		return root.WriteFile(name, []byte(override.YAML()), 0o666)
	})
}

// Released is what Cargo.Release removed: the state file, and the override when the worktree had one
type Released struct {
	StateFile string
	Override  string
}

// Release hands the worktree of the dock back to git: it removes the override and the state file, and keeps the
// hashes of the files bay brought for the next bay dock. The worktree, its branch and its files stay
func (loaded Cargo) Release(ctx context.Context) (Released, error) {
	path, override := loaded.Dock.Path, loaded.Hangar.Repo.ComposeFiles().Override()
	if err := os.Remove(filepath.Join(path, override)); os.IsNotExist(err) {
		override = ""
	} else if err != nil {
		return Released{}, err
	}

	stateFile, err := StateFileOf(ctx, loaded.Hangar.Repo.In(path))
	if err != nil {
		return Released{}, err
	}
	if err := stateFile.KeepBrought(loaded.Dock.Brought); err != nil {
		return Released{}, err
	}
	if err := stateFile.Delete(); err != nil {
		return Released{}, err
	}

	return Released{StateFile: stateFile.Path, Override: override}, nil
}

// Docking is how bay dock or bay reset docks the worktree, for its state file: KeepVolumes keeps the file it has,
// Reset is the dock bay reset rebuilds, Adopt a worktree bay took over, NewBranch a branch git worktree add made
type Docking struct {
	KeepVolumes bool
	Reset       *Dock
	Adopt       bool
	NewBranch   bool
}

// WriteState docks the worktree: its state file holds the slot, the offset, the modes, the base and what bay dock
// created. Under KeepVolumes only the modes and the sources of the file it has change
func (loaded Cargo) WriteState(ctx context.Context, docking Docking) error {
	stateFile, err := StateFileOf(ctx, loaded.Dock.Worktree)
	if err != nil {
		return err
	}

	record, err := loaded.record(ctx, docking, stateFile)
	if err != nil {
		return err
	}

	return stateFile.Write(record)
}

// record is what the state file holds: the file as it is with the new modes under KeepVolumes, else a new record for
// the worktree bay just made or docked again
func (loaded Cargo) record(ctx context.Context, docking Docking, stateFile StateFile) (Record, error) {
	docked := loaded.Dock
	if docking.KeepVolumes {
		kept, err := stateFile.Read()
		if err != nil {
			return Record{}, err
		}
		if kept == nil {
			return Record{}, Error{Message: docked.Path + " has no state file"}
		}
		kept.Modes, kept.Sources = docked.Modes, docked.Sources

		return *kept, nil
	}

	head, err := loaded.Hangar.Repo.In(docked.Path).Head(ctx)
	if err != nil {
		return Record{}, err
	}

	// The state file keeps the name the worktree was made with. bay reset keeps the base, which bay prune compares
	// with the head to find a merged branch
	var brought map[string]string
	if docking.Reset != nil {
		if docking.Reset.Base != "" {
			head = docking.Reset.Base
		}
		// The hashes stay until RecordBrought writes them again, so a reset that fails before it loses none
		brought = docking.Reset.Brought
	}

	return Record{Branch: docked.Created, Slot: docked.Slot, Offset: docked.Offset, Modes: docked.Modes,
		Sources: docked.Sources, Base: head, Owns: docking.owns(), Brought: brought}, nil
}

// owns is what bay dock created, for bay undock to remove: the worktree unless it adopted one, and the branch when
// git worktree add made it. bay reset docks the same worktree again, so it keeps what the state file said
func (docking Docking) owns() *Owns {
	switch {
	case docking.Reset != nil:
		return docking.Reset.Owns
	case docking.Adopt:
		return &Owns{}
	}

	return &Owns{Worktree: true, Branch: docking.NewBranch}
}
