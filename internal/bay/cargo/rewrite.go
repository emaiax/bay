package cargo

import (
	"fmt"
	"regexp"
	"slices"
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
	// webURL is the start of an http or websocket URL up to its host, with any user, at the end of a line.
	webURL = regexp.MustCompile(`(?i)\b(?:https?|wss?)://(?:[^\s/?#@]*@)?$`)
)

// Port is a port of main and the port of the worktree that replaces it. A Host other than "" also replaces localhost
// in an http or websocket URL on that port.
type Port struct{ From, To, Host string }

// Render gives source rewritten for the worktree, and each port swap: the block of bay taken out, each host port of
// main moved by ports, vars set, and the block of bay at the end. vars come expanded.
func Render(source, name string, ports []Port, vars, block []Var) (string, []string, error) {
	text := withoutBlock(source)
	if err := check(text, name); err != nil {
		return "", nil, err
	}
	text, swaps := rewrite(text, ports)
	for _, variable := range vars {
		text = set(text, variable.Name, variable.Value)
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
		match := entry.FindStringSubmatchIndex(line)
		if match == nil {
			continue
		}
		names = append(names, line[match[2]:match[3]])
		if value := line[match[1]:]; value != "" && (value[0] == '"' || value[0] == '\'') && !closes(value[1:], value[0]) {
			quote = value[0]
		}
	}
	return names
}

// closes says whether text holds the quote that ends a value. In double quotes, a backslash escapes the next byte.
func closes(text string, quote byte) bool {
	for i := 0; i < len(text); i++ {
		switch {
		case quote == '"' && text[i] == '\\':
			i++
		case text[i] == quote:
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
		// bay would edit a file it cannot read
		return fmt.Errorf("%s:%d is not KEY=value: %s", name, i+1, trimmed)
	}
	return nil
}

// splitLines splits text into lines: each line keeps its newline, and a last line may have none.
func splitLines(text string) []string {
	var out []string
	for text != "" {
		newline := strings.IndexByte(text, '\n')
		if newline < 0 {
			out = append(out, text)
			break
		}
		out = append(out, text[:newline+1])
		text = text[newline+1:]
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

// rewrite moves each host:port of ports in text, and gives each swap once, in the order it first came, with ×N when it
// came N times.
func rewrite(text string, ports []Port) (string, []string) {
	var swaps []string
	times := map[string]int{}
	var out strings.Builder
	last := 0
	for _, match := range hostPort.FindAllStringSubmatchIndex(text, -1) {
		host, port := text[match[2]:match[3]], text[match[4]:match[5]]
		index := slices.IndexFunc(ports, func(candidate Port) bool { return candidate.From == port })
		if index < 0 {
			continue
		}
		replacement := host
		line := text[strings.LastIndexByte(text[:match[0]], '\n')+1 : match[0]]
		if port := ports[index]; port.Host != "" && host == "localhost" && webURL.MatchString(line) {
			replacement = port.Host
		}
		swap := fmt.Sprintf("%s:%s -> %s:%s", host, port, replacement, ports[index].To)
		if times[swap]++; times[swap] == 1 {
			swaps = append(swaps, swap)
		}
		out.WriteString(text[last:match[0]] + replacement + ":" + ports[index].To)
		last = match[1]
	}
	for i, swap := range swaps {
		if count := times[swap]; count > 1 {
			swaps[i] = fmt.Sprintf("%s ×%d", swap, count)
		}
	}
	return out.String() + text[last:], swaps
}

// set replaces the first line that sets name, or appends one.
func set(text, name, value string) string {
	line := name + "=" + value + "\n"
	all := splitLines(text)
	for i, current := range all {
		if match := entry.FindStringSubmatch(current); match != nil && match[1] == name {
			all[i] = line
			return strings.Join(all, "")
		}
	}
	if count := len(all); count > 0 && !strings.HasSuffix(all[count-1], "\n") {
		all[count-1] += "\n"
	}
	return strings.Join(append(all, line), "")
}

func withBlock(text string, vars []Var) string {
	body := withoutBlock(text)
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	var builder strings.Builder
	builder.WriteString(body + blockBegin + "\n")
	for _, variable := range vars {
		builder.WriteString(variable.Name + "=" + variable.Value + "\n")
	}
	builder.WriteString(blockEnd + "\n")
	return builder.String()
}
