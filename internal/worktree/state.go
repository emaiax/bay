package worktree

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/compose"
)

// State is the state file of a worktree, $(git rev-parse --absolute-git-dir)/bay, which goes away with it. It keeps the
// branch because git shows none while a rebase or a bisect detaches HEAD.
type State struct{ Path string }

// StateData is what a state file holds.
type StateData struct {
	Branch string
	Dock   int
	// Offset is nil in a file from before offsets: its ports come from the dock.
	Offset *int
	Modes  Modes
	// Sources is nil in a file from before sources: every share comes from main.
	Sources Sources
	// Base is the commit the branch started from, which tells prune that a branch with no commit is not merged.
	Base string
	// Owns is what bay dock created, for bay undock to remove: nil in a file from before it, which bay undock keeps.
	Owns *Owns
	// Brought is the hash of each file the cargo copied, by path in the worktree, so bay undock tells a copy the user
	// changed from one whose source in main changed. nil in a file from before it: bay undock compares with main.
	Brought map[string]string
}

// Owns says what bay dock created: the worktree, and the branch it checks out.
type Owns struct{ Worktree, Branch bool }

const expected = "expected a branch, a dock from 1, an offset above 0 and a map of modes"

// StateOf gives the state file of the checkout at path.
func StateOf(ctx context.Context, path string) (State, error) {
	r, err := NewGit(path).Capture(ctx, nil, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return State{}, err
	}
	if !r.OK {
		return State{}, fmt.Errorf("%s: %s", path, strings.TrimSpace(r.Err))
	}
	return State{Path: filepath.Join(strings.TrimSpace(r.Out), "bay")}, nil
}

// Read gives what the file holds, or nil when there is none. A file from before docks has slot, which counted main as
// 0 as docks do now: it reads as that dock.
func (s State) Read() (*StateData, error) {
	data, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) || !json.Valid(data) {
			return nil, fmt.Errorf("%s: %s", s.Path, err)
		}
		// Valid JSON that is no object, such as a list, is no state either.
		return nil, s.invalid()
	}
	if _, ok := fields["dock"]; !ok {
		if slot, ok := fields["slot"]; ok && isInteger(slot) {
			fields["dock"] = slot
		}
	}
	d := &StateData{}
	if !jsonString(fields["branch"], &d.Branch) || !jsonInt(fields["dock"], &d.Dock) || d.Dock < 1 ||
		d.Dock > compose.LastDock {
		return nil, s.invalid()
	}
	if raw, ok := fields["offset"]; ok && !isNull(raw) {
		var offset int
		// An offset of the last port or more moves every port off the host.
		if !jsonInt(raw, &offset) || offset < 1 || offset >= compose.MaxPort {
			return nil, s.invalid()
		}
		d.Offset = &offset
	}
	if raw, ok := fields["base"]; ok && !isNull(raw) && !jsonString(raw, &d.Base) {
		return nil, s.invalid()
	}
	if raw, ok := fields["owns"]; ok && !isNull(raw) {
		var owns struct{ Worktree, Branch *bool }
		if json.Unmarshal(raw, &owns) != nil || owns.Worktree == nil || owns.Branch == nil {
			return nil, s.invalid()
		}
		d.Owns = &Owns{Worktree: *owns.Worktree, Branch: *owns.Branch}
	}
	if raw, ok := fields["brought"]; ok && !isNull(raw) {
		if json.Unmarshal(raw, &d.Brought) != nil || !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
			return nil, s.invalid()
		}
	}
	modes, ok := orderedModes(fields["modes"])
	if !ok {
		return nil, s.invalid()
	}
	d.Modes = modes
	if raw, ok := fields["sources"]; ok && !isNull(raw) {
		if d.Sources, ok = readSources(raw); !ok {
			return nil, s.invalid()
		}
	}
	return d, nil
}

func (s State) invalid() error { return fmt.Errorf("%s: %s", s.Path, expected) }

func isNull(raw json.RawMessage) bool { return string(bytes.TrimSpace(raw)) == "null" }

// isInteger: 1.0 is a float, which is no dock.
func isInteger(raw json.RawMessage) bool {
	_, err := strconv.Atoi(string(bytes.TrimSpace(raw)))
	return err == nil
}

func jsonInt(raw json.RawMessage, n *int) bool {
	if raw == nil || !isInteger(raw) {
		return false
	}
	v, err := strconv.Atoi(string(bytes.TrimSpace(raw)))
	*n = v
	return err == nil
}

func jsonString(raw json.RawMessage, s *string) bool {
	if raw == nil {
		return false
	}
	return json.Unmarshal(raw, s) == nil && bytes.HasPrefix(bytes.TrimSpace(raw), []byte(`"`))
}

// orderedModes reads a JSON object of strings, keeping the order of its keys.
func orderedModes(raw json.RawMessage) (Modes, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, false
	}
	modes := Modes{}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, false
		}
		value, err := dec.Token()
		id, isKey := key.(string)
		mode, isString := value.(string)
		if err != nil || !isKey || !isString {
			return nil, false
		}
		// A key twice in a JSON object keeps its last value, in the place of its first.
		if i := index(modes, id); i >= 0 {
			modes[i].Mode = mode
			continue
		}
		modes = append(modes, Mode{id, mode})
	}
	return modes, true
}

// readSources reads the object of sources by id, each with an optional from and an optional list via of strings.
func readSources(raw json.RawMessage) (Sources, bool) {
	var fields map[string]map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, false
	}
	sources := Sources{}
	for id, f := range fields {
		var source Source
		if from, ok := f["from"]; ok && !jsonString(from, &source.From) {
			return nil, false
		}
		if via, ok := f["via"]; ok && json.Unmarshal(via, &source.Via) != nil {
			return nil, false
		}
		if source.From != "" || len(source.Via) > 0 {
			sources[id] = source
		}
	}
	return sources, true
}

func index(modes Modes, id string) int {
	for i, m := range modes {
		if m.ID == id {
			return i
		}
	}
	return -1
}

// writeSources adds the sources, in the order of the modes, when an item has one.
func writeSources(b *strings.Builder, modes Modes, sources Sources) {
	var lines []string
	for _, m := range modes {
		source := sources[m.ID]
		if source.From == "" && len(source.Via) == 0 {
			continue
		}
		var fields []string
		if source.From != "" {
			fields = append(fields, "      \"from\": "+compose.JSONText(source.From))
		}
		if len(source.Via) > 0 {
			via := make([]string, len(source.Via))
			for i, branch := range source.Via {
				via[i] = compose.JSONText(branch)
			}
			fields = append(fields, "      \"via\": ["+strings.Join(via, ", ")+"]")
		}
		lines = append(lines, "    "+compose.JSONText(m.ID)+": {\n"+strings.Join(fields, ",\n")+"\n    }")
	}
	if len(lines) > 0 {
		b.WriteString(",\n  \"sources\": {\n" + strings.Join(lines, ",\n") + "\n  }")
	}
}

// Delete removes the state file, if there is one.
// broughtPath keeps the hashes of a worktree bay undock released, next to the state file it removed.
func (s State) broughtPath() string { return s.Path + "-brought" }

// KeepBrought keeps the hashes of the copies of the cargo once the state file goes, so bay undock --remove-worktree
// tells them from work later. No hashes remove the file.
func (s State) KeepBrought(brought map[string]string) error {
	if len(brought) == 0 {
		if err := os.Remove(s.broughtPath()); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	data, err := json.MarshalIndent(brought, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.broughtPath(), append(data, '\n'), 0o666)
}

// KeptBrought reads what KeepBrought kept: nil when there is none or it cannot be read, which compares with main.
func (s State) KeptBrought() map[string]string {
	data, err := os.ReadFile(s.broughtPath())
	if err != nil {
		return nil
	}
	var brought map[string]string
	if json.Unmarshal(data, &brought) != nil {
		return nil
	}
	return brought
}

func (s State) Delete() error {
	if err := os.Remove(s.Path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Write writes data as indented JSON: the keys in order, modes in the order of the config, no
// offset, base, owns or brought when they are unset.
func (s State) Write(data StateData) error {
	var b strings.Builder
	b.WriteString("{\n  \"branch\": " + compose.JSONText(data.Branch) + ",\n  \"dock\": " + strconv.Itoa(data.Dock) + ",\n")
	if data.Offset != nil {
		b.WriteString("  \"offset\": " + strconv.Itoa(*data.Offset) + ",\n")
	}
	b.WriteString("  \"modes\": ")
	if len(data.Modes) == 0 {
		// pretty_generate opens and closes an empty object on two lines.
		b.WriteString("{\n  }")
	} else {
		b.WriteString("{\n")
		for i, m := range data.Modes {
			b.WriteString("    " + compose.JSONText(m.ID) + ": " + compose.JSONText(m.Mode))
			if i < len(data.Modes)-1 {
				b.WriteString(",")
			}
			b.WriteString("\n")
		}
		b.WriteString("  }")
	}
	writeSources(&b, data.Modes, data.Sources)
	if data.Base != "" {
		b.WriteString(",\n  \"base\": " + compose.JSONText(data.Base))
	}
	if data.Owns != nil {
		b.WriteString(",\n  \"owns\": {\n    \"worktree\": " + strconv.FormatBool(data.Owns.Worktree) +
			",\n    \"branch\": " + strconv.FormatBool(data.Owns.Branch) + "\n  }")
	}
	if len(data.Brought) > 0 {
		b.WriteString(",\n  \"brought\": {")
		for i, name := range slices.Sorted(maps.Keys(data.Brought)) {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString("\n    " + compose.JSONText(name) + ": " + compose.JSONText(data.Brought[name]))
		}
		b.WriteString("\n  }")
	}
	b.WriteString("\n}\n")
	return os.WriteFile(s.Path, []byte(b.String()), 0o666)
}
