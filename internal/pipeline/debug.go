package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/emaiax/bay/internal/jsontext"
)

// File is the file --debug writes in the root of the worktree of the current directory.
const File = ".bay.env"

// Debugged is a value that names itself in .bay.env, as a Dock gives its project.
type Debugged interface{ DebugValue() string }

// Debug writes .bay.env at the end of a command run with --debug, failed or not: the command, its exit code and error,
// the fields of its state, and the variables of its dock.
type Debug struct {
	// Root is the root of the worktree of the current directory.
	Root string
	// State is the state of the workflow that ran, or nil when none did.
	State any
	// Vars gives the variables of the dock as bay env prints them, or an error when Compose cannot read it.
	Vars func() ([]string, error)
	Now  func() time.Time
}

// Write writes the file and returns its path.
func (debug Debug) Write(argv []string, code int, errMessage string) (string, error) {
	now := time.Now
	if debug.Now != nil {
		now = debug.Now
	}
	lines := []string{
		"BAY_DEBUG_COMMAND=" + quote("bay "+strings.Join(argv, " ")),
		fmt.Sprintf("BAY_DEBUG_EXIT=%d", code),
	}
	if errMessage != "" {
		lines = append(lines, "BAY_DEBUG_ERROR="+quote(errMessage))
	}
	lines = append(lines, "BAY_DEBUG_AT="+now().Format("2006-01-02T15:04:05-07:00"))
	lines = append(lines, contextLines(debug.State)...)
	if debug.Vars != nil {
		vars, err := debug.Vars()
		if err != nil {
			lines = append(lines, "BAY_DEBUG_VARS_ERROR="+quote(err.Error()))
		}
		for _, variable := range vars {
			key, value, _ := strings.Cut(variable, "=")
			lines = append(lines, key+"="+quote(value))
		}
	}
	path := filepath.Join(debug.Root, File)
	// Through the root, so a .bay.env that a branch versions as a link out of the worktree is refused
	if err := writeInRoot(debug.Root, File, []byte(strings.Join(lines, "\n")+"\n")); err != nil {
		return path, fmt.Errorf("cannot write %s: %w", path, err)
	}
	return path, nil
}

// writeInRoot writes data into the file name of the directory root, and never out of it through a link
func writeInRoot(root, name string, data []byte) error {
	opened, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer opened.Close() //nolint:errcheck // the error of the write is the one to report
	return opened.WriteFile(name, data, 0o666)
}

// contextLines gives one BAY_CONTEXT_<KEY> per field of the state that is set, keyed by the snake case of the field.
func contextLines(state any) []string {
	var lines []string
	walkContext(state, false, func(key string, field reflect.Value) {
		lines = append(lines, "BAY_CONTEXT_"+key+"="+quote(dump(field)))
	})
	return lines
}

// ContextKeys gives the key of each BAY_CONTEXT_ line a state can write, set or not, in the order of its fields: a
// test reads it to find two fields that would share a key
func ContextKeys(state any) []string {
	var keys []string
	walkContext(state, true, func(key string, _ reflect.Value) {
		keys = append(keys, key)
	})
	return keys
}

// walkContext calls visit with the key and the value of each field of state that .bay.env writes, and with every
// field when all is set, zero or not
func walkContext(state any, all bool, visit func(key string, field reflect.Value)) {
	value := reflect.ValueOf(state)
	for value.Kind() == reflect.Pointer && !value.IsNil() {
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return
	}
	var walk func(value reflect.Value)
	walk = func(value reflect.Value) {
		for i := range value.NumField() {
			structField, field := value.Type().Field(i), value.Field(i)
			if !structField.IsExported() || field.Kind() == reflect.Func || (!all && field.IsZero()) {
				continue
			}
			// A tag bay:"name" gives the key .bay.env writes, for a field that needs another name in Go. bay:",inline"
			// writes the fields of a group as the fields of the state, as an embedded struct. bay:"-" leaves it out
			name, option, _ := strings.Cut(structField.Tag.Get("bay"), ",")
			if name == "-" {
				continue
			}
			if field.Kind() == reflect.Struct && (structField.Anonymous || option == "inline") {
				walk(field)
				continue
			}
			if name == "" {
				name = snake(structField.Name)
			}
			visit(strings.ToUpper(name), field)
		}
	}
	walk(value)
}

func dump(value reflect.Value) string {
	if debugged, ok := value.Interface().(Debugged); ok {
		return debugged.DebugValue()
	}
	switch value.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return fmt.Sprint(value.Interface())
	case reflect.Slice, reflect.Map, reflect.Array, reflect.Struct:
		var buffer bytes.Buffer
		enc := json.NewEncoder(&buffer)
		enc.SetEscapeHTML(false)
		if enc.Encode(value.Interface()) == nil {
			return strings.TrimSuffix(buffer.String(), "\n")
		}
	case reflect.Pointer:
		if !value.IsNil() {
			return dump(value.Elem())
		}
	default:
	}
	return value.Type().String()
}

var bare = regexp.MustCompile(`^[\w./:@,+=-]*$`)

// quote leaves a value bare when the shell reads it as is, and writes it as a JSON string otherwise.
func quote(text string) string {
	text = scrub(text)
	if bare.MatchString(text) {
		return text
	}
	return jsontext.Quote(text)
}

// scrub replaces invalid UTF-8: each invalid sequence becomes one U+FFFD, where the start of a sequence cut short
// counts as one, as in "\xe2\x82".
func scrub(text string) string {
	if utf8.ValidString(text) {
		return text
	}
	var builder strings.Builder
	for len(text) > 0 {
		char, size := utf8.DecodeRuneInString(text)
		if char != utf8.RuneError || size > 1 {
			builder.WriteString(text[:size])
			text = text[size:]
			continue
		}
		builder.WriteRune(utf8.RuneError)
		text = text[cutShort(text):]
	}
	return builder.String()
}

// cutShort gives how many bytes at the start of text begin a UTF-8 sequence that never ends, at least 1.
func cutShort(text string) int {
	size, low, high := 0, byte(0x80), byte(0xbf)
	switch char := text[0]; {
	case char >= 0xc2 && char <= 0xdf:
		size = 2
	case char >= 0xe0 && char <= 0xef:
		size = 3
	case char >= 0xf0 && char <= 0xf4:
		size = 4
	default:
		return 1
	}
	// The second byte of these leads has a narrower range: no overlong form, surrogate, or rune past U+10FFFF.
	switch text[0] {
	case 0xe0:
		low = 0xa0
	case 0xed:
		high = 0x9f
	case 0xf0:
		low = 0x90
	case 0xf4:
		high = 0x8f
	}
	count := 1
	for count < size && count < len(text) && text[count] >= low && text[count] <= high {
		count, low, high = count+1, 0x80, 0xbf
	}
	return count
}

// snake is the snake case of a Go field name: DryRun gives dry_run, HTTPServer gives http_server, URLs gives urls.
func snake(name string) string {
	var builder strings.Builder
	runes := []rune(name)
	for i, char := range runes {
		// An initialism ends before a capital that starts a word, but the s of a plural initialism is no word.
		startsWord := i+2 < len(runes) && unicode.IsLower(runes[i+1])
		if unicode.IsUpper(char) && i > 0 && (unicode.IsLower(runes[i-1]) || startsWord) {
			builder.WriteByte('_')
		}
		builder.WriteRune(unicode.ToLower(char))
	}
	return builder.String()
}
