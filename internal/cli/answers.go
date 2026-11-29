package cli

import (
	"cmp"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/worktree"
)

// Answers gives the mode of each cargo item: --inherit and --inherits, then the mode kept from the state file, then the
// question for an ask item, then the mode of the config. A volume only services in share or skip use is skipped.
type Answers struct {
	cargo config.Manifest
	flags map[string]string
	// flag is the option that set each id of flags, for its errors: --inherit or --inherits.
	flag map[string]string
	// pick asks for the mode of an ask item, or takes its default.
	pick func(item cargo.Item) (string, error)
	kept map[string]string
	// named is the dock of each share@<dock>, or "" for a plain share, by id. given is each value as typed.
	named, given map[string]string
}

// NewAnswers checks each --inherit value, id=mode, then each item of --inherits, split at commas, against the cargo.
func NewAnswers(manifest config.Manifest, inherit, inherits []string, pick func(cargo.Item) (string, error),
	kept map[string]string) (Answers, error) {
	type given struct{ flag, value string }
	var items []given
	for _, value := range inherit {
		items = append(items, given{"--inherit", value})
	}
	for _, value := range inherits {
		for part := range strings.SplitSeq(value, ",") {
			if part = strings.TrimSpace(part); part == "" {
				return Answers{}, config.Error{Message: "--inherits " + value + ": an empty item, use <id>=<mode>[,<id>=<mode>...]"}
			}
			items = append(items, given{"--inherits", part})
		}
	}
	a := Answers{cargo: manifest, flags: map[string]string{}, flag: map[string]string{}, pick: pick, kept: kept,
		named: map[string]string{}, given: map[string]string{}}
	for _, g := range items {
		id, mode, ok := strings.Cut(g.value, "=")
		if !ok {
			return Answers{}, config.Error{Message: g.flag + " " + g.value + ": use <id>=<mode>"}
		}
		if !manifest.HasID(id) {
			return Answers{}, config.Error{Message: g.flag + " " + g.value + ": no item has the id " + id}
		}
		if _, twice := a.flags[id]; twice {
			first := a.given[id]
			return Answers{}, config.Error{Message: id + " is set twice: " + first + " in " + a.flag[id] + " and " + mode + " in " +
				g.flag}
		}
		if dock, ok := strings.CutPrefix(mode, "share@"); ok {
			if dock == "" {
				return Answers{}, config.Error{Message: g.flag + " " + g.value + ": use " + id + "=share@<branch> or " + id +
					"=share@<dock>"}
			}
			// HasID found the item above.
			if i := slices.IndexFunc(manifest, func(i cargo.Item) bool { return i.ID == id }); manifest[i].Kind != cargo.ServiceCargo {
				return Answers{}, config.Error{Message: g.flag + " " + g.value +
					": share@ takes a service item: volumes and files share from main"}
			}
			a.given[id], a.named[id], mode = mode, dock, "share"
		} else if mode == "share" {
			a.named[id] = ""
		}
		a.given[id] = cmp.Or(a.given[id], mode)
		a.flags[id], a.flag[id] = mode, g.flag
	}
	return a, nil
}

// Named gives the dock of each --inherit <id>=share@<dock>, and "" for each --inherit <id>=share, by id.
func (a Answers) Named() map[string]string { return a.named }

// Modes gives the mode of every item, in the order of the config. The services come first, since a volume that only
// services in share or skip use goes to skip.
func (a Answers) Modes(volumeUsers map[string][]string) (worktree.Modes, error) {
	services := map[string]string{}
	for _, item := range a.cargo.Of(cargo.ServiceCargo.List) {
		mode, err := a.mode(item)
		if err != nil {
			return nil, err
		}
		services[item.ID] = mode
	}
	off := append(a.cargo.ServicesIn(services, "share"), a.cargo.ServicesIn(services, "skip")...)
	modes := make(worktree.Modes, 0, len(a.cargo))
	for _, item := range a.cargo {
		mode, ok := services[item.ID]
		if item.Kind != cargo.ServiceCargo || !ok {
			var err error
			if mode, err = a.other(item, volumeUsers, off); err != nil {
				return nil, err
			}
		}
		modes = append(modes, worktree.Mode{ID: item.ID, Mode: mode})
	}
	return modes, nil
}

func (a Answers) other(item cargo.Item, volumeUsers map[string][]string, off []string) (string, error) {
	if !a.mainOnly(item, volumeUsers, off) {
		return a.mode(item)
	}
	if _, ok := a.flags[item.ID]; !ok {
		return "skip", nil
	}
	return "", config.Error{Message: a.flag[item.ID] + " " + item.ID + ": only services in mode share or skip use " +
		strings.Join(item.Names, ", ") + ", so bay skips it"}
}

// mainOnly says whether only services that do not start in the worktree use the volume.
func (a Answers) mainOnly(item cargo.Item, volumeUsers map[string][]string, off []string) bool {
	if item.Kind != cargo.VolumeCargo {
		return false
	}
	var users []string
	for _, name := range item.Names {
		users = append(users, volumeUsers[name]...)
	}
	return len(users) > 0 && !slices.ContainsFunc(users, func(u string) bool { return !slices.Contains(off, u) })
}

func (a Answers) mode(item cargo.Item) (string, error) {
	if mode, ok := a.flags[item.ID]; ok {
		if slices.Contains(item.Modes(), mode) {
			return mode, nil
		}
		return "", config.Error{Message: a.flag[item.ID] + " " + item.ID + "=" + a.given[item.ID] + ": use one of " +
			strings.Join(item.Modes(), ", ")}
	}
	if kept, ok := a.kept[item.ID]; ok && slices.Contains(item.Modes(), kept) {
		return kept, nil
	}
	if item.Ask != nil {
		mode, err := a.pick(item)
		// The question gives share@<dock> for a dock and share@ for main, which drops a source bay reset recorded. A plain
		// share, from --yes or no terminal, keeps it.
		if dock, ok := strings.CutPrefix(mode, "share@"); ok {
			a.named[item.ID], mode = dock, "share"
		}
		return mode, err
	}
	return item.Mode, nil
}
