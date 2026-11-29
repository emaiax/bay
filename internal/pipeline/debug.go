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

	"github.com/emaiax/bay/internal/compose"
)

// File is the file --debug writes in the root of the checkout of the current directory.
const File = ".bay.env"

// Debugged is a value that names itself in .bay.env, as a Stack gives its project.
type Debugged interface{ DebugValue() string }

// Debug writes .bay.env at the end of a command run with --debug, failed or not: the command, its exit code and error,
// the fields of its state, and the variables of its stack.
type Debug struct {
	// Root is the root of the checkout of the current directory.
	Root string
	// State is the state of the workflow that ran, or nil when none did.
	State any
	// Vars gives the variables of the stack as bay env prints them, or an error when Compose cannot read it.
	Vars func() ([]string, error)
	Now  func() time.Time
}

// Write writes the file and returns its path.
func (d Debug) Write(argv []string, code int, errMessage string) (string, error) {
	now := time.Now
	if d.Now != nil {
		now = d.Now
	}
	lines := []string{
		"BAY_DEBUG_COMMAND=" + quote("bay "+strings.Join(argv, " ")),
		fmt.Sprintf("BAY_DEBUG_EXIT=%d", code),
	}
	if errMessage != "" {
		lines = append(lines, "BAY_DEBUG_ERROR="+quote(errMessage))
	}
	lines = append(lines, "BAY_DEBUG_AT="+now().Format("2006-01-02T15:04:05-07:00"))
	lines = append(lines, contextLines(d.State)...)
	if d.Vars != nil {
		vars, err := d.Vars()
		if err != nil {
			lines = append(lines, "BAY_DEBUG_VARS_ERROR="+quote(err.Error()))
		}
		for _, v := range vars {
			key, value, _ := strings.Cut(v, "=")
			lines = append(lines, key+"="+quote(value))
		}
	}
	path := filepath.Join(d.Root, File)
	// Through the root, so a .bay.env that a branch versions as a link out of the checkout is refused.
	root, err := os.OpenRoot(d.Root)
	if err != nil {
		return path, err
	}
	defer root.Close() //nolint:errcheck // the error of the write is the one to report
	if err := root.WriteFile(File, []byte(strings.Join(lines, "\n")+"\n"), 0o666); err != nil {
		return path, fmt.Errorf("cannot write %s: %w", path, err)
	}
	return path, nil
}

// contextLines gives one BAY_CONTEXT_<KEY> per field of the state that is set, keyed by the snake case of the field.
func contextLines(state any) []string {
	v := reflect.ValueOf(state)
	for v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil
	}
	var lines []string
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		for i := range v.NumField() {
			f, field := v.Type().Field(i), v.Field(i)
			if !f.IsExported() || field.IsZero() || field.Kind() == reflect.Func {
				continue
			}
			if f.Anonymous && field.Kind() == reflect.Struct {
				walk(field)
				continue
			}
			// A tag bay:"name" gives the key .bay.env writes, for a field that needs another name in Go.
			name := f.Tag.Get("bay")
			if name == "" {
				name = snake(f.Name)
			}
			lines = append(lines, "BAY_CONTEXT_"+strings.ToUpper(name)+"="+quote(dump(field)))
		}
	}
	walk(v)
	return lines
}

func dump(v reflect.Value) string {
	if d, ok := v.Interface().(Debugged); ok {
		return d.DebugValue()
	}
	switch v.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return fmt.Sprint(v.Interface())
	case reflect.Slice, reflect.Map, reflect.Array, reflect.Struct:
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		if enc.Encode(v.Interface()) == nil {
			return strings.TrimSuffix(b.String(), "\n")
		}
	case reflect.Pointer:
		if !v.IsNil() {
			return dump(v.Elem())
		}
	default:
	}
	return v.Type().String()
}

var bare = regexp.MustCompile(`^[\w./:@,+=-]*$`)

// quote leaves a value bare when the shell reads it as is, and writes it as a JSON string otherwise.
func quote(s string) string {
	s = scrub(s)
	if bare.MatchString(s) {
		return s
	}
	return compose.JSONText(s)
}

// scrub replaces invalid UTF-8: each invalid sequence becomes one U+FFFD, where the start of a sequence cut short
// counts as one, as in "\xe2\x82".
func scrub(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if r != utf8.RuneError || n > 1 {
			b.WriteString(s[:n])
			s = s[n:]
			continue
		}
		b.WriteRune(utf8.RuneError)
		s = s[cutShort(s):]
	}
	return b.String()
}

// cutShort gives how many bytes at the start of s begin a UTF-8 sequence that never ends, at least 1.
func cutShort(s string) int {
	size, lo, hi := 0, byte(0x80), byte(0xbf)
	switch c := s[0]; {
	case c >= 0xc2 && c <= 0xdf:
		size = 2
	case c >= 0xe0 && c <= 0xef:
		size = 3
	case c >= 0xf0 && c <= 0xf4:
		size = 4
	default:
		return 1
	}
	// The second byte of these leads has a narrower range: no overlong form, surrogate, or rune past U+10FFFF.
	switch s[0] {
	case 0xe0:
		lo = 0xa0
	case 0xed:
		hi = 0x9f
	case 0xf0:
		lo = 0x90
	case 0xf4:
		hi = 0x8f
	}
	n := 1
	for n < size && n < len(s) && s[n] >= lo && s[n] <= hi {
		n, lo, hi = n+1, 0x80, 0xbf
	}
	return n
}

// snake is the snake case of a Go field name: DryRun gives dry_run, HTTPServer gives http_server, URLs gives urls.
func snake(name string) string {
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		// An initialism ends before a capital that starts a word, but the s of a plural initialism is no word.
		startsWord := i+2 < len(runes) && unicode.IsLower(runes[i+1])
		if unicode.IsUpper(r) && i > 0 && (unicode.IsLower(runes[i-1]) || startsWord) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
