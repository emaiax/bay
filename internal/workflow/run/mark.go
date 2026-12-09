package run

import (
	"fmt"
	"io"
	"regexp"
	"strings"
)

// A log line marks a count or the name of a resource with a control character on each side, for the tree to paint and
// every other output to drop.
const (
	countMark = "\x0e"
	nameMark  = "\x0f"
)

var marked = regexp.MustCompile(countMark + "([^" + countMark + "]*)" + countMark + "|" + nameMark + "([^" + nameMark +
	"]*)" + nameMark)

// Count marks a count in a log line, such as the 18 of "18 services": the tree prints it bold.
func Count(text string) string { return countMark + text + countMark }

// Counted is a count and its noun, as "1 volume" or "3 volumes", with the count marked.
func Counted(count int, noun string) string {
	if count != 1 {
		noun += "s"
	}
	return Count(fmt.Sprint(count)) + " " + noun
}

// Name marks the name of a resource in a log line, such as a network: the tree prints it cyan.
func Name(text string) string { return nameMark + text + nameMark }

// Paint gives line with each count through count and each name through name.
func Paint(line string, count, name func(string) string) string {
	return marked.ReplaceAllStringFunc(line, func(match string) string {
		inner := match[1 : len(match)-1]
		if strings.HasPrefix(match, countMark) {
			return count(inner)
		}
		return name(inner)
	})
}

// Plain is line without its marks, as every output but the tree prints it.
func Plain(line string) string {
	same := func(text string) string { return text }
	return Paint(line, same, same)
}

// Puts writes line and a newline: a line that ends in one, as the override YAML or git status, gets no second one.
func Puts(writer io.Writer, line string) error {
	if !strings.HasSuffix(line, "\n") {
		line += "\n"
	}
	_, err := io.WriteString(writer, line)
	return err
}
