// Package jsontext writes text as a JSON string, for the JSON and YAML that bay writes by hand
package jsontext

import (
	"fmt"
	"strings"
)

// Quote writes text as a JSON string: only the quote, the backslash and control characters are escaped, so < > & and
// U+2028 stay as they are, where encoding/json writes them as \u escapes
func Quote(text string) string {
	var builder strings.Builder
	builder.WriteByte('"')
	for _, char := range text {
		switch {
		case char == '"' || char == '\\':
			builder.WriteByte('\\')
			builder.WriteRune(char)
		case char == '\b':
			builder.WriteString(`\b`)
		case char == '\f':
			builder.WriteString(`\f`)
		case char == '\n':
			builder.WriteString(`\n`)
		case char == '\r':
			builder.WriteString(`\r`)
		case char == '\t':
			builder.WriteString(`\t`)
		case char < 0x20:
			fmt.Fprintf(&builder, `\u%04x`, char)
		default:
			builder.WriteRune(char)
		}
	}
	builder.WriteByte('"')
	return builder.String()
}
