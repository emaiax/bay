package config

import "testing"

func TestQuote(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"a\"b": `"a\"b"`, "#{x}": `"\#{x}"`, "\x01": `"\u0001"`, "\U000E0001": `"\u{E0001}"`,
		"\u0085": `"\u0085"`, "é": `"é"`, "\x1b": `"\e"`} {
		if got := Quote(in); got != want {
			t.Errorf("Quote(%q) = %s, want %s", in, got, want)
		}
	}
}
