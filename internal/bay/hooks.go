package bay

import "github.com/emaiax/bay/internal/bay/cargo"

// NamedHook is one list of before or after commands of a cargo item, by its name: "db.before:fresh". On is the event
// or the mode it runs on
type NamedHook struct {
	Name, ID, On string
	Commands     []string
}

// Hooks returns the commands of an event, item by item in the order of the config. On dock, before.dock comes before
// before.<mode> and after.dock after after.<mode>, so dock wraps the commands of the mode. An item the state file
// lacks never docked, so it has nothing to undock
func (loaded Cargo) Hooks(after bool, event string) []NamedHook {
	var found []NamedHook
	for _, kind := range cargo.Kinds() {
		for _, item := range loaded.Cargo(kind.List) {
			if item.Mode == "" {
				continue
			}

			lists := item.Before
			if after {
				lists = item.After
			}

			keys := []string{event}
			if event == "dock" {
				keys = []string{"dock", item.Mode}
				if after {
					keys = []string{item.Mode, "dock"}
				}
			}

			for _, key := range keys {
				for _, hook := range cargo.HooksOn(lists, key) {
					found = append(found, NamedHook{item.ID + "." + HookKind(after) + ":" + key, item.ID, key, hook.Commands})
				}
			}
		}
	}

	return found
}

// HookKind names the hooks of after or of before
func HookKind(after bool) string {
	if after {
		return "after"
	}

	return "before"
}
