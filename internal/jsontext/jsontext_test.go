package jsontext

import "testing"

// Quote escapes the quote, the backslash and control characters only.
func TestQuoteEscapesOnlyWhatJSONNeeds(t *testing.T) {
	cases := map[string]string{
		"a b c":             "\"a b c\"",
		"\x01\x1a\x1f\x7f":  `"\u0001\u001a\u001f` + "\x7f\"",
		"é<>&/":             `"é<>&/"`,
		"q\"b\\s\n\t\r\b\f": `"q\"b\\s\n\t\r\b\f"`,
	}
	for input, want := range cases {
		if got := Quote(input); got != want {
			t.Errorf("Quote(%q) = %q, want %q", input, got, want)
		}
	}
}
