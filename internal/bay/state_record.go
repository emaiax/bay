package bay

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/jsontext"
)

func isNull(raw json.RawMessage) bool { return string(bytes.TrimSpace(raw)) == "null" }

// isInteger: 1.0 is a float, which is no dock.
func isInteger(raw json.RawMessage) bool {
	_, err := strconv.Atoi(string(bytes.TrimSpace(raw)))
	return err == nil
}

func jsonInt(raw json.RawMessage, number *int) bool {
	if raw == nil {
		return false
	}
	// Atoi refuses 1.0, a float, which is no dock
	parsed, err := strconv.Atoi(string(bytes.TrimSpace(raw)))
	if err != nil {
		return false
	}
	*number = parsed
	return true
}

func jsonString(raw json.RawMessage, text *string) bool {
	if raw == nil {
		return false
	}
	return json.Unmarshal(raw, text) == nil && bytes.HasPrefix(bytes.TrimSpace(raw), []byte(`"`))
}

// orderedModes reads a JSON object of strings, keeping the order of its keys.
func orderedModes(raw json.RawMessage) (Modes, bool) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if first, err := decoder.Token(); err != nil || first != json.Delim('{') {
		return nil, false
	}
	modes := Modes{}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, false
		}
		value, err := decoder.Token()
		itemID, isKey := key.(string)
		mode, isString := value.(string)
		if err != nil || !isKey || !isString {
			return nil, false
		}
		// A key twice in a JSON object keeps its last value, in the place of its first.
		if position := modes.index(itemID); position >= 0 {
			modes[position].Mode = mode
			continue
		}
		modes = append(modes, Mode{itemID, mode})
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
	for itemID, entry := range fields {
		var source Source
		if from, ok := entry["from"]; ok && !jsonString(from, &source.From) {
			return nil, false
		}
		if via, ok := entry["via"]; ok && json.Unmarshal(via, &source.Via) != nil {
			return nil, false
		}
		if source.From != "" || len(source.Via) > 0 {
			sources[itemID] = source
		}
	}
	return sources, true
}

// writeSources adds the sources, in the order of the modes, when an item has one.
func writeSources(builder *strings.Builder, modes Modes, sources Sources) {
	var lines []string
	for _, mode := range modes {
		source := sources[mode.ID]
		if source.From == "" && len(source.Via) == 0 {
			continue
		}
		var fields []string
		if source.From != "" {
			fields = append(fields, "      \"from\": "+jsontext.Quote(source.From))
		}
		if len(source.Via) > 0 {
			via := make([]string, len(source.Via))
			for i, branch := range source.Via {
				via[i] = jsontext.Quote(branch)
			}
			fields = append(fields, "      \"via\": ["+strings.Join(via, ", ")+"]")
		}
		lines = append(lines, "    "+jsontext.Quote(mode.ID)+": {\n"+strings.Join(fields, ",\n")+"\n    }")
	}
	if len(lines) > 0 {
		builder.WriteString(",\n  \"sources\": {\n" + strings.Join(lines, ",\n") + "\n  }")
	}
}
