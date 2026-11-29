package config

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The parsed config is a tree of these values: nil, bool, *big.Int, float64, string, []any and *Map. Keys keep their
// type, so 1 and "1" stay apart.

// Map is a mapping that keeps the order of its keys.
type Map struct {
	keys   []any
	values []any
}

// Get returns the value of key and whether it is set.
func (m *Map) Get(key any) (any, bool) {
	for i, k := range m.keys {
		if equal(k, key) {
			return m.values[i], true
		}
	}
	return nil, false
}

// Set replaces the value of key in place, or appends key.
func (m *Map) Set(key, value any) {
	for i, k := range m.keys {
		if equal(k, key) {
			m.values[i] = value
			return
		}
	}
	m.keys = append(m.keys, key)
	m.values = append(m.values, value)
}

// Len is the number of keys.
func (m *Map) Len() int { return len(m.keys) }

// Each calls f with each key and value, in order.
func (m *Map) Each(f func(key, value any)) {
	for i, k := range m.keys {
		f(k, m.values[i])
	}
}

func (m *Map) has(key string) bool {
	_, ok := m.Get(key)
	return ok
}

// equal says whether two values of a config are the same key: 1 and 1.0 are two keys.
func equal(a, b any) bool {
	switch x := a.(type) {
	case *big.Int:
		y, ok := b.(*big.Int)
		return ok && x.Cmp(y) == 0
	case string, bool, float64, nil:
		return a == b
	}
	return false
}

// inspect writes a value as a message shows it.
func inspect(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case bool:
		return strconv.FormatBool(x)
	case *big.Int:
		return x.String()
	case float64:
		return formatFloat(x)
	case string:
		return Quote(x)
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = inspect(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Map:
		var parts []string
		x.Each(func(k, val any) { parts = append(parts, inspect(k)+"=>"+inspect(val)) })
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return fmt.Sprint(v)
}

// toS writes a value as plain text, for a key in the path of a message.
func toS(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case []any, *Map:
		return inspect(x)
	}
	return inspect(v)
}

// formatFloat writes f in fixed notation for exponents from -4 to 15, else d.de+XX.
func formatFloat(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case math.IsNaN(f):
		return "NaN"
	}
	digits := strconv.FormatFloat(math.Abs(f), 'e', -1, 64) // d.ddde±XX
	mantissa, exp, _ := strings.Cut(digits, "e")
	e, _ := strconv.Atoi(exp)
	sign := ""
	if math.Signbit(f) {
		sign = "-"
	}
	ds := strings.Replace(mantissa, ".", "", 1)
	if e < -4 || e >= 16 {
		frac := ds[1:]
		if frac == "" {
			frac = "0"
		}
		es := strconv.Itoa(max(e, -e))
		if len(es) < 2 {
			es = "0" + es
		}
		esign := "+"
		if e < 0 {
			esign = "-"
		}
		return sign + ds[:1] + "." + frac + "e" + esign + es
	}
	if e < 0 {
		return sign + "0." + strings.Repeat("0", -e-1) + ds
	}
	if len(ds) <= e+1 {
		return sign + ds + strings.Repeat("0", e+1-len(ds)) + ".0"
	}
	return sign + ds[:e+1] + "." + ds[e+1:]
}

// Quote writes s in double quotes for a message: the quote, the backslash and control characters escaped,
// and #{, #$ and #@ escaped as \#, so a message shows the text as typed. TestQuote pins the main cases.
func Quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02X`, s[i])
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '#' && i+1 < len(s) && strings.ContainsRune("{$@", rune(s[i+1])):
			b.WriteString(`\#`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\f':
			b.WriteString(`\f`)
		case r == '\v':
			b.WriteString(`\v`)
		case r == '\a':
			b.WriteString(`\a`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == 0x1b:
			b.WriteString(`\e`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u%04X`, r)
		case r >= 0x10000 && !strconv.IsPrint(r):
			fmt.Fprintf(&b, `\u{%X}`, r)
		case r >= 0x80 && !strconv.IsPrint(r):
			fmt.Fprintf(&b, `\u%04X`, r)
		default:
			b.WriteRune(r)
		}
		i += size
	}
	b.WriteByte('"')
	return b.String()
}
