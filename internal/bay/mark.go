package bay

import (
	"fmt"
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
func Count(s string) string { return countMark + s + countMark }

// Counted is a count and its noun, as "1 volume" or "3 volumes", with the count marked.
func Counted(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return Count(fmt.Sprint(n)) + " " + noun
}

// Name marks the name of a resource in a log line, such as a network: the tree prints it cyan.
func Name(s string) string { return nameMark + s + nameMark }

// Paint gives line with each count through count and each name through name.
func Paint(line string, count, name func(string) string) string {
	return marked.ReplaceAllStringFunc(line, func(m string) string {
		inner := m[1 : len(m)-1]
		if strings.HasPrefix(m, countMark) {
			return count(inner)
		}
		return name(inner)
	})
}

// Plain is line without its marks, as every output but the tree prints it.
func Plain(line string) string {
	same := func(s string) string { return s }
	return Paint(line, same, same)
}
