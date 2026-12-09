package bay

import (
	"context"
	"slices"
)

// KeptSource is a dock bay prune would remove, kept since the docks that stay share from it
type KeptSource struct {
	Dock      Dock
	Consumers []Share
}

// Prunable gives the docks bay prune removes: clean, merged into the base and no source of a dock that stays, each
// consumer before its source. kept are the merged docks it keeps as sources, in the order it found them
func (hangar *Hangar) Prunable(ctx context.Context) (candidates []Dock, kept []KeptSource, err error) {
	repo := hangar.Repo
	if err := repo.Fetch(ctx, true); err != nil {
		return nil, nil, err
	}

	// Read before the worktrees, so a default branch that cannot be read fails even with none
	base, err := repo.DefaultRef(ctx, hangar.Config.Base)
	if err != nil {
		return nil, nil, err
	}

	all, err := repo.Docks(ctx)
	if err != nil {
		return nil, nil, err
	}

	for _, docked := range all {
		changes, err := docked.Changes(ctx)
		if err != nil {
			return nil, nil, err
		}
		if changes != "" {
			continue
		}

		merged, err := docked.MergedInto(ctx, base, docked.Branch, docked.Base)
		if err != nil {
			return nil, nil, err
		}
		if merged {
			candidates = append(candidates, docked)
		}
	}

	candidates, kept = keepSources(all, candidates)

	return candidates, kept, nil
}

// keepSources takes out of candidates each dock that a dock bay prune keeps shares from, until none is left: a
// candidate taken out keeps its own sources. Then it puts each consumer before its source
func keepSources(all, candidates []Dock) ([]Dock, []KeptSource) {
	var kept []KeptSource
	for i := 0; i < len(candidates); {
		docked := candidates[i]
		consumers := docked.SharedBy(without(all, candidates))
		if len(consumers) == 0 {
			i++
			continue
		}

		kept = append(kept, KeptSource{Dock: docked, Consumers: consumers})
		candidates = slices.Delete(candidates, i, i+1)
		i = 0
	}

	var ordered []Dock
	for left := slices.Clone(candidates); len(left) > 0; {
		// The docks left are candidates or share from none of them, so only the candidates left can be consumers
		index := slices.IndexFunc(left, func(docked Dock) bool { return len(docked.SharedBy(without(all, ordered))) == 0 })
		// Two candidates that share from each other go in either order
		index = max(index, 0)
		ordered = append(ordered, left[index])
		left = slices.Delete(left, index, index+1)
	}

	return ordered, kept
}

// PathsOf gives the path of each dock
func PathsOf(docks []Dock) []string {
	paths := make([]string, len(docks))
	for i, docked := range docks {
		paths[i] = docked.Path
	}

	return paths
}

// without gives the docks of all that are not in gone, by path
func without(all, gone []Dock) []Dock {
	paths := PathsOf(gone)

	return slices.DeleteFunc(slices.Clone(all), func(docked Dock) bool { return slices.Contains(paths, docked.Path) })
}
