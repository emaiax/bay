package bay

import (
	"cmp"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
)

// Answers gives the mode of each cargo item: --inherit and --inherits, then the mode kept from the state file, then the
// question for an ask item, then the mode of the config. A volume only services in share or skip use is skipped.
type Answers struct {
	cargo config.CargoManifest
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
func NewAnswers(manifest config.CargoManifest, inherit, inherits []string, pick func(cargo.Item) (string, error),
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
	answers := Answers{cargo: manifest, flags: map[string]string{}, flag: map[string]string{}, pick: pick, kept: kept,
		named: map[string]string{}, given: map[string]string{}}
	for _, given := range items {
		itemID, mode, ok := strings.Cut(given.value, "=")
		if !ok {
			return Answers{}, config.Error{Message: given.flag + " " + given.value + ": use <id>=<mode>"}
		}
		if !manifest.HasID(itemID) {
			return Answers{}, config.Error{Message: given.flag + " " + given.value + ": no item has the id " + itemID}
		}
		if _, twice := answers.flags[itemID]; twice {
			first := answers.given[itemID]
			return Answers{}, config.Error{Message: itemID + " is set twice: " + first + " in " + answers.flag[itemID] + " and " + mode + " in " +
				given.flag}
		}
		if dock, ok := strings.CutPrefix(mode, "share@"); ok {
			if dock == "" {
				return Answers{}, config.Error{Message: given.flag + " " + given.value + ": use " + itemID + "=share@<branch> or " + itemID +
					"=share@<dock>"}
			}
			// HasID found the item above
			if itemIndex := slices.IndexFunc(manifest, func(item cargo.Item) bool { return item.ID == itemID }); manifest[itemIndex].Kind != cargo.ServiceCargo {
				return Answers{}, config.Error{Message: given.flag + " " + given.value +
					": share@ takes a service item: volumes and files share from main"}
			}
			answers.given[itemID], answers.named[itemID], mode = mode, dock, "share"
		} else if mode == "share" {
			answers.named[itemID] = ""
		}
		answers.given[itemID] = cmp.Or(answers.given[itemID], mode)
		answers.flags[itemID], answers.flag[itemID] = mode, given.flag
	}
	return answers, nil
}

// Named gives the dock of each --inherit <id>=share@<dock>, and "" for each --inherit <id>=share, by id.
func (answers Answers) Named() map[string]string { return answers.named }

// Modes gives the mode of every item, in the order of the config. The services come first, since a volume that only
// services in share or skip use goes to skip.
func (answers Answers) Modes(volumeUsers map[string][]string) (Modes, error) {
	services := map[string]string{}
	for _, item := range answers.cargo.Of(cargo.ServiceCargo.List) {
		mode, err := answers.mode(item)
		if err != nil {
			return nil, err
		}
		services[item.ID] = mode
	}
	off := append(answers.cargo.ServicesIn(services, "share"), answers.cargo.ServicesIn(services, "skip")...)
	modes := make(Modes, 0, len(answers.cargo))
	for _, item := range answers.cargo {
		mode, ok := services[item.ID]
		if item.Kind != cargo.ServiceCargo || !ok {
			var err error
			if mode, err = answers.other(item, volumeUsers, off); err != nil {
				return nil, err
			}
		}
		modes = append(modes, Mode{ID: item.ID, Mode: mode})
	}
	return modes, nil
}

func (answers Answers) other(item cargo.Item, volumeUsers map[string][]string, off []string) (string, error) {
	if !answers.mainOnly(item, volumeUsers, off) {
		return answers.mode(item)
	}
	if _, ok := answers.flags[item.ID]; !ok {
		return "skip", nil
	}
	return "", config.Error{Message: answers.flag[item.ID] + " " + item.ID + ": only services in mode share or skip use " +
		strings.Join(item.Names, ", ") + ", so bay skips it"}
}

// mainOnly says whether only services that do not start in the worktree use the volume.
func (answers Answers) mainOnly(item cargo.Item, volumeUsers map[string][]string, off []string) bool {
	if item.Kind != cargo.VolumeCargo {
		return false
	}
	var users []string
	for _, name := range item.Names {
		users = append(users, volumeUsers[name]...)
	}
	return len(users) > 0 && !slices.ContainsFunc(users, func(user string) bool { return !slices.Contains(off, user) })
}

func (answers Answers) mode(item cargo.Item) (string, error) {
	if mode, ok := answers.flags[item.ID]; ok {
		if slices.Contains(item.Modes(), mode) {
			return mode, nil
		}
		return "", config.Error{Message: answers.flag[item.ID] + " " + item.ID + "=" + answers.given[item.ID] + ": use one of " +
			strings.Join(item.Modes(), ", ")}
	}
	if kept, ok := answers.kept[item.ID]; ok && slices.Contains(item.Modes(), kept) {
		return kept, nil
	}
	if item.Ask != nil {
		mode, err := answers.pick(item)
		// The question gives share@<dock> for a dock and share@ for main, which drops a source bay reset recorded. A plain
		// share, from --yes or no terminal, keeps it.
		if dock, ok := strings.CutPrefix(mode, "share@"); ok {
			answers.named[item.ID], mode = dock, "share"
		}
		return mode, err
	}
	return item.Mode, nil
}
