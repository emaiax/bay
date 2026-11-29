package cargo

import (
	"fmt"
	"regexp"
	"strings"
)

// The text of a dotenv file of files: Render runs every step in order.

const (
	blockBegin = "# bay:begin"
	blockEnd   = "# bay:end"
)

var (
	// [ \t\n\v\f\r] is ASCII whitespace with \v, which the \s of Go leaves out.
	entry = regexp.MustCompile(`^[ \t\n\v\f\r]*(?:export[ \t\n\v\f\r]+)?([A-Za-z_][A-Za-z0-9_]*)=`)
	// hostPort is a host port of main, written as a host:port that the host reaches: localhost, a loopback, or a
	// *.localhost.
	hostPort = regexp.MustCompile(`\b(localhost|127\.0\.0\.1|0\.0\.0\.0|[a-z0-9.-]+\.localhost):(\d+)\b`)
)

// Port is a port of main and the port of the worktree that replaces it.
type Port struct{ From, To string }

// LineError is a line of a dotenv file that is not KEY=value: bay would edit a file it cannot read.
type LineError struct{ Message string }

func (e LineError) Error() string { return e.Message }

// Render gives source rewritten for the worktree, and each port swap: the block of bay taken out, each host port of
// main moved by ports, vars set, and the block of bay at the end. vars come expanded.
func Render(source, name string, ports []Port, vars, block []Var) (string, []string, error) {
	text := withoutBlock(source)
	if err := check(text, name); err != nil {
		return "", nil, err
	}
	text, swaps := rewrite(text, ports)
	for _, v := range vars {
		text = set(text, v.Name, v.Value)
	}
	return withBlock(text, block), swaps, nil
}

// Names gives the names that a dotenv text sets, in order. The lines of a quoted value that spans lines set none.
func Names(text string) []string {
	var names []string
	var quote byte
	for _, line := range splitLines(text) {
		if quote != 0 {
			if closes(line, quote) {
				quote = 0
			}
			continue
		}
		m := entry.FindStringSubmatchIndex(line)
		if m == nil {
			continue
		}
		names = append(names, line[m[2]:m[3]])
		if value := line[m[1]:]; value != "" && (value[0] == '"' || value[0] == '\'') && !closes(value[1:], value[0]) {
			quote = value[0]
		}
	}
	return names
}

// closes says whether text holds the quote q that ends a value. In double quotes, a backslash escapes the next byte.
func closes(text string, q byte) bool {
	for i := 0; i < len(text); i++ {
		switch {
		case q == '"' && text[i] == '\\':
			i++
		case text[i] == q:
			return true
		}
	}
	return false
}

const blankChars = " \t\n\v\f\r\x00"

func check(text, name string) error {
	for i, line := range splitLines(text) {
		// ASCII whitespace and NUL, not the Unicode spaces of TrimSpace.
		trimmed := strings.Trim(line, blankChars)
		if trimmed == "" || strings.HasPrefix(strings.TrimLeft(line, blankChars), "#") || entry.MatchString(line) {
			continue
		}
		return LineError{fmt.Sprintf("%s:%d is not KEY=value: %s", name, i+1, trimmed)}
	}
	return nil
}

// splitLines splits text into lines: each line keeps its newline, and a last line may have none.
func splitLines(text string) []string {
	var out []string
	for text != "" {
		i := strings.IndexByte(text, '\n')
		if i < 0 {
			out = append(out, text)
			break
		}
		out = append(out, text[:i+1])
		text = text[i+1:]
	}
	return out
}

func withoutBlock(text string) string {
	all := splitLines(text)
	first, last := -1, -1
	for i, line := range all {
		chomped := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if first < 0 && chomped == blockBegin {
			first = i
		}
		if last < 0 && chomped == blockEnd {
			last = i
		}
	}
	if first < 0 || last < 0 || last <= first {
		return text
	}
	return strings.Join(all[:first], "") + strings.Join(all[last+1:], "")
}

func rewrite(text string, ports []Port) (string, []string) {
	var swaps []string
	out := hostPort.ReplaceAllStringFunc(text, func(match string) string {
		m := hostPort.FindStringSubmatch(match)
		host, port := m[1], m[2]
		for _, p := range ports {
			if p.From == port {
				swaps = append(swaps, fmt.Sprintf("%s:%s -> %s:%s", host, port, host, p.To))
				return host + ":" + p.To
			}
		}
		return match
	})
	return out, swaps
}

// set replaces the first line that sets name, or appends one.
func set(text, name, value string) string {
	line := name + "=" + value + "\n"
	all := splitLines(text)
	for i, l := range all {
		if m := entry.FindStringSubmatch(l); m != nil && m[1] == name {
			all[i] = line
			return strings.Join(all, "")
		}
	}
	if n := len(all); n > 0 && !strings.HasSuffix(all[n-1], "\n") {
		all[n-1] += "\n"
	}
	return strings.Join(append(all, line), "")
}

func withBlock(text string, vars []Var) string {
	body := withoutBlock(text)
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	var b strings.Builder
	b.WriteString(body + blockBegin + "\n")
	for _, v := range vars {
		b.WriteString(v.Name + "=" + v.Value + "\n")
	}
	b.WriteString(blockEnd + "\n")
	return b.String()
}
