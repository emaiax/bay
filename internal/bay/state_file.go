package bay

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

	"github.com/emaiax/bay/internal/bay/dock"
	"github.com/emaiax/bay/internal/git"
	"github.com/emaiax/bay/internal/jsontext"
)

// StateFile is the state file of a worktree, $(git rev-parse --absolute-git-dir)/bay, which goes away with it. It keeps the
// branch because git shows none while a rebase or a bisect detaches HEAD.
type StateFile struct{ Path string }

// Record is what a state file holds.
type Record struct {
	Branch string
	Slot   int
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

// StateFileOf gives the state file of worktree, in its git dir
func StateFileOf(ctx context.Context, worktree git.Worktree) (StateFile, error) {
	dir, err := worktree.GitDir(ctx)
	if err != nil {
		return StateFile{}, err
	}

	return StateFile{Path: filepath.Join(dir, "bay")}, nil
}

// Read gives what the file holds, or nil when there is none. A file from before docks has slot, which counted main as
// 0 as docks do now: it reads as that dock.
func (stateFile StateFile) Read() (*Record, error) {
	data, err := os.ReadFile(stateFile.Path)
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
			return nil, fmt.Errorf("%s: %s", stateFile.Path, err)
		}
		// Valid JSON that is no object, such as a list, is no state either.
		return nil, stateFile.invalid()
	}
	if _, ok := fields["dock"]; !ok {
		if slot, ok := fields["slot"]; ok && isInteger(slot) {
			fields["dock"] = slot
		}
	}
	record := &Record{}
	if !jsonString(fields["branch"], &record.Branch) || !jsonInt(fields["dock"], &record.Slot) || record.Slot < 1 ||
		record.Slot > dock.LastSlot {
		return nil, stateFile.invalid()
	}
	if raw, ok := fields["offset"]; ok && !isNull(raw) {
		var offset int
		// An offset of the last port or more moves every port off the host.
		if !jsonInt(raw, &offset) || offset < 1 || offset >= dock.MaxPort {
			return nil, stateFile.invalid()
		}
		record.Offset = &offset
	}
	if raw, ok := fields["base"]; ok && !isNull(raw) && !jsonString(raw, &record.Base) {
		return nil, stateFile.invalid()
	}
	if raw, ok := fields["owns"]; ok && !isNull(raw) {
		var owns struct{ Worktree, Branch *bool }
		if json.Unmarshal(raw, &owns) != nil || owns.Worktree == nil || owns.Branch == nil {
			return nil, stateFile.invalid()
		}
		record.Owns = &Owns{Worktree: *owns.Worktree, Branch: *owns.Branch}
	}
	if raw, ok := fields["brought"]; ok && !isNull(raw) {
		if json.Unmarshal(raw, &record.Brought) != nil || !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
			return nil, stateFile.invalid()
		}
	}
	modes, ok := orderedModes(fields["modes"])
	if !ok {
		return nil, stateFile.invalid()
	}
	record.Modes = modes
	if raw, ok := fields["sources"]; ok && !isNull(raw) {
		if record.Sources, ok = readSources(raw); !ok {
			return nil, stateFile.invalid()
		}
	}
	return record, nil
}

func (stateFile StateFile) invalid() error { return fmt.Errorf("%s: %s", stateFile.Path, expected) }

// Delete removes the state file, if there is one
func (stateFile StateFile) Delete() error {
	if err := os.Remove(stateFile.Path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Write writes data as indented JSON: the keys in order, modes in the order of the config, no
// offset, base, owns or brought when they are unset.
func (stateFile StateFile) Write(data Record) error {
	var builder strings.Builder
	builder.WriteString("{\n  \"branch\": " + jsontext.Quote(data.Branch) + ",\n  \"dock\": " + strconv.Itoa(data.Slot) + ",\n")
	if data.Offset != nil {
		builder.WriteString("  \"offset\": " + strconv.Itoa(*data.Offset) + ",\n")
	}
	builder.WriteString("  \"modes\": ")
	if len(data.Modes) == 0 {
		// pretty_generate opens and closes an empty object on two lines.
		builder.WriteString("{\n  }")
	} else {
		builder.WriteString("{\n")
		for i, mode := range data.Modes {
			builder.WriteString("    " + jsontext.Quote(mode.ID) + ": " + jsontext.Quote(mode.Mode))
			if i < len(data.Modes)-1 {
				builder.WriteString(",")
			}
			builder.WriteString("\n")
		}
		builder.WriteString("  }")
	}
	writeSources(&builder, data.Modes, data.Sources)
	if data.Base != "" {
		builder.WriteString(",\n  \"base\": " + jsontext.Quote(data.Base))
	}
	if data.Owns != nil {
		builder.WriteString(",\n  \"owns\": {\n    \"worktree\": " + strconv.FormatBool(data.Owns.Worktree) +
			",\n    \"branch\": " + strconv.FormatBool(data.Owns.Branch) + "\n  }")
	}
	if len(data.Brought) > 0 {
		builder.WriteString(",\n  \"brought\": {")
		for i, name := range slices.Sorted(maps.Keys(data.Brought)) {
			if i > 0 {
				builder.WriteString(",")
			}
			builder.WriteString("\n    " + jsontext.Quote(name) + ": " + jsontext.Quote(data.Brought[name]))
		}
		builder.WriteString("\n  }")
	}
	builder.WriteString("\n}\n")
	return os.WriteFile(stateFile.Path, []byte(builder.String()), 0o666)
}
