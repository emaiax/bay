package bay

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
)

// Where an item in mode share comes from, as --inherit <id>=share@<dock> names it, and the moves bay reset
// --keep-volumes allows

// ResolveSource gives the source of itemID that share@<dock> names: the dock when it runs the item fresh, or the source
// it records, with the dock added to Via. No chain may come back to self, the dock bay reset makes again
func (hangar *Hangar) ResolveSource(ctx context.Context, itemID, dock string, self *Dock) (Source, error) {
	given := itemID + "=share@" + dock
	named, err := hangar.Repo.Find(ctx, dock, "")
	if ambiguous := (AmbiguousError{}); errors.As(err, &ambiguous) {
		return Source{}, ambiguous
	}
	if err != nil {
		return Source{}, Errorf("%s: %s", given, err)
	}

	branch := named.RecordedBranch()
	switch {
	case named.IsMain():
		return Source{}, Errorf("%s: %s is main. Use %s=share", given, dock, itemID)
	case self != nil && named.Path == self.Path:
		return Source{}, Errorf("%s: that is the dock bay reset makes again", given)
	}

	mode, _ := named.Modes.Get(itemID)
	switch mode {
	case "fresh":
		return Source{From: branch}, nil
	case "share":
	default:
		return Source{}, Errorf("%s: %s does not run %s. Share it from a dock that runs it fresh", given, branch, itemID)
	}

	recorded := named.Sources[itemID]
	source := Source{From: recorded.From, Via: append(slices.Clone(recorded.Via), branch)}
	if self != nil && slices.Contains(append([]string{source.From}, source.Via...), self.RecordedBranch()) {
		return Source{}, Errorf("%s: the chain %s comes back to %s", given,
			strings.Join(append(slices.Clone(source.Via), cmp.Or(source.From, "main")), " → "), self.RecordedBranch())
	}
	if source.From == "" {
		return source, nil
	}

	reason, err := hangar.StillRuns(ctx, itemID, source.From)
	if err != nil {
		return Source{}, err
	}
	if reason != "" {
		return Source{}, Errorf("%s: %s shares %s from %s, which %s. Run bay reset %s to give it another source",
			given, branch, itemID, source.From, reason, branch)
	}

	return source, nil
}

// CheckKeptSource fails when the dock that bay reset keeps as the source of itemID no longer runs it
func (hangar *Hangar) CheckKeptSource(ctx context.Context, itemID string, source Source) error {
	if source.From == "" {
		return nil
	}

	reason, err := hangar.StillRuns(ctx, itemID, source.From)
	if err != nil || reason == "" {
		return err
	}

	return Errorf("%s shares from %s, which %s. Pass --inherit %s=share or %s=share@<dock>", itemID, source.From,
		reason, itemID, itemID)
}

// CheckKeepModes fails on the first item, in the order of the config, whose move from before to modes needs data or
// commands, which bay reset --keep-volumes cannot give since the volumes stay. name is the dock, for the hint
func (hangar *Hangar) CheckKeepModes(before, modes Modes, name string) error {
	for _, item := range hangar.Config.Cargo {
		was, had := before.Get(item.ID)
		now, _ := modes.Get(item.ID)
		if had && was == now {
			continue
		}
		if reason := item.KeepBlocker(was, had, now); reason != "" {
			if !had {
				was = "nothing"
			}
			return Errorf("%s goes from %s to %s, which %s. Run bay reset %s without --keep-volumes", item.ID, was, now,
				reason, name)
		}
	}

	return nil
}
