package cli

import (
	"regexp"
	"strings"

	"github.com/emaiax/bay/internal/worktree"
)

// EnvLines gives the lines of bay env: one KEY=value per line, KEY cyan on a terminal.
func EnvLines(vars worktree.Vars, ink paint) string {
	var b strings.Builder
	for _, v := range vars {
		b.WriteString(ink(cyan, v.Name) + "=" + v.Value + "\n")
	}
	return b.String()
}

// EnvExport gives the line of bay env --export, for eval. stale are the BAY_* names of the calling shell that the
// checkout does not set, unset first.
func EnvExport(vars worktree.Vars, stale []string) string {
	words := make([]string, len(vars))
	for i, v := range vars {
		words[i] = v.Name + "=" + shellEscape(v.Value)
	}
	line := "export " + strings.Join(words, " ")
	if len(stale) == 0 {
		return line
	}
	escaped := make([]string, len(stale))
	for i, s := range stale {
		escaped[i] = shellEscape(s)
	}
	return "unset " + strings.Join(escaped, " ") + "; " + line
}

var shellSpecial = regexp.MustCompile(`[^A-Za-z0-9_\-.,:+/@\n]`)

// shellEscape quotes s for a POSIX shell: a backslash before each special character, and a
// newline in single quotes.
func shellEscape(s string) string {
	if s == "" {
		return "''"
	}
	s = shellSpecial.ReplaceAllStringFunc(s, func(c string) string { return `\` + c })
	return strings.ReplaceAll(s, "\n", "'\n'")
}
