package cli

import (
	"regexp"
	"strings"

	"github.com/emaiax/bay/internal/bay"
)

// envLines gives the lines of bay env: one KEY=value per line, KEY blue on a terminal.
func envLines(vars bay.Vars, ink paint) string {
	var builder strings.Builder
	for _, variable := range vars {
		builder.WriteString(ink(blue, variable.Name) + "=" + variable.Value + "\n")
	}
	return builder.String()
}

// envExport gives the line of bay env --export, for eval. stale are the BAY_* names of the calling shell that the
// worktree does not set, unset first.
func envExport(vars bay.Vars, stale []string) string {
	words := make([]string, len(vars))
	for i, variable := range vars {
		words[i] = variable.Name + "=" + shellEscape(variable.Value)
	}
	line := "export " + strings.Join(words, " ")
	if len(stale) == 0 {
		return line
	}
	escaped := make([]string, len(stale))
	for i, name := range stale {
		escaped[i] = shellEscape(name)
	}
	return "unset " + strings.Join(escaped, " ") + "; " + line
}

var shellSpecial = regexp.MustCompile(`[^A-Za-z0-9_\-.,:+/@\n]`)

// shellEscape quotes text for a POSIX shell: a backslash before each special character, and a
// newline in single quotes.
func shellEscape(text string) string {
	if text == "" {
		return "''"
	}
	text = shellSpecial.ReplaceAllStringFunc(text, func(char string) string { return `\` + char })
	return strings.ReplaceAll(text, "\n", "'\n'")
}
