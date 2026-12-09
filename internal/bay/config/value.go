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
func (fields *Map) Get(key any) (any, bool) {
	for i, existing := range fields.keys {
		if equal(existing, key) {
			return fields.values[i], true
		}
	}
	return nil, false
}

// Set replaces the value of key in place, or appends key.
func (fields *Map) Set(key, value any) {
	for i, existing := range fields.keys {
		if equal(existing, key) {
			fields.values[i] = value
			return
		}
	}
	fields.keys = append(fields.keys, key)
	fields.values = append(fields.values, value)
}

// Len is the number of keys.
func (fields *Map) Len() int { return len(fields.keys) }

// Each calls visit with each key and value, in order.
func (fields *Map) Each(visit func(key, value any)) {
	for i, key := range fields.keys {
		visit(key, fields.values[i])
	}
}

func (fields *Map) has(key string) bool {
	_, ok := fields.Get(key)
	return ok
}

// equal says whether two values of a config are the same key: 1 and 1.0 are two keys.
func equal(left, right any) bool {
	switch leftInt := left.(type) {
	case *big.Int:
		rightInt, ok := right.(*big.Int)
		return ok && leftInt.Cmp(rightInt) == 0
	case string, bool, float64, nil:
		return left == right
	}
	return false
}

// inspect writes a value as a message shows it.
func inspect(value any) string {
	switch typed := value.(type) {
	case nil:
		return "nil"
	case bool:
		return strconv.FormatBool(typed)
	case *big.Int:
		return typed.String()
	case float64:
		return formatFloat(typed)
	case string:
		return Quote(typed)
	case []any:
		parts := make([]string, len(typed))
		for i, element := range typed {
			parts[i] = inspect(element)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Map:
		var parts []string
		typed.Each(func(key, val any) { parts = append(parts, inspect(key)+"=>"+inspect(val)) })
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return fmt.Sprint(value)
}

// asString writes a value as plain text, for a key in the path of a message.
func asString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case []any, *Map:
		return inspect(typed)
	}
	return inspect(value)
}

// formatFloat writes number in fixed notation for exponents from -4 to 15, else d.de+XX.
func formatFloat(number float64) string {
	switch {
	case math.IsInf(number, 1):
		return "Infinity"
	case math.IsInf(number, -1):
		return "-Infinity"
	case math.IsNaN(number):
		return "NaN"
	}
	digits := strconv.FormatFloat(math.Abs(number), 'e', -1, 64) // d.ddde±XX
	mantissa, exp, _ := strings.Cut(digits, "e")
	exponent, _ := strconv.Atoi(exp)
	sign := ""
	if math.Signbit(number) {
		sign = "-"
	}
	mantissaDigits := strings.Replace(mantissa, ".", "", 1)
	if exponent < -4 || exponent >= 16 {
		frac := mantissaDigits[1:]
		if frac == "" {
			frac = "0"
		}
		exponentText := strconv.Itoa(max(exponent, -exponent))
		if len(exponentText) < 2 {
			exponentText = "0" + exponentText
		}
		esign := "+"
		if exponent < 0 {
			esign = "-"
		}
		return sign + mantissaDigits[:1] + "." + frac + "e" + esign + exponentText
	}
	if exponent < 0 {
		return sign + "0." + strings.Repeat("0", -exponent-1) + mantissaDigits
	}
	if len(mantissaDigits) <= exponent+1 {
		return sign + mantissaDigits + strings.Repeat("0", exponent+1-len(mantissaDigits)) + ".0"
	}
	return sign + mantissaDigits[:exponent+1] + "." + mantissaDigits[exponent+1:]
}

// Quote writes text in double quotes for a message: the quote, the backslash and control characters escaped,
// and #{, #$ and #@ escaped as \#, so a message shows the text as typed. TestQuote pins the main cases.
func Quote(text string) string {
	var builder strings.Builder
	builder.WriteByte('"')
	for i := 0; i < len(text); {
		char, size := utf8.DecodeRuneInString(text[i:])
		switch {
		case char == utf8.RuneError && size == 1:
			fmt.Fprintf(&builder, `\x%02X`, text[i])
		case char == '"' || char == '\\':
			builder.WriteByte('\\')
			builder.WriteRune(char)
		case char == '#' && i+1 < len(text) && strings.ContainsRune("{$@", rune(text[i+1])):
			builder.WriteString(`\#`)
		case char == '\n':
			builder.WriteString(`\n`)
		case char == '\t':
			builder.WriteString(`\t`)
		case char == '\r':
			builder.WriteString(`\r`)
		case char == '\f':
			builder.WriteString(`\f`)
		case char == '\v':
			builder.WriteString(`\v`)
		case char == '\a':
			builder.WriteString(`\a`)
		case char == '\b':
			builder.WriteString(`\b`)
		case char == 0x1b:
			builder.WriteString(`\e`)
		case char < 0x20 || char == 0x7f:
			fmt.Fprintf(&builder, `\u%04X`, char)
		case char >= 0x10000 && !strconv.IsPrint(char):
			fmt.Fprintf(&builder, `\u{%X}`, char)
		case char >= 0x80 && !strconv.IsPrint(char):
			fmt.Fprintf(&builder, `\u%04X`, char)
		default:
			builder.WriteRune(char)
		}
		i += size
	}
	builder.WriteByte('"')
	return builder.String()
}
