package dock

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay/cargo"
)

// shift moves a published port, or both ends of a range such as 8000-8002, by offset.
func shift(published string, offset int) string {
	parts := strings.Split(published, "-")
	for i, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil {
			return published
		}
		parts[i] = strconv.Itoa(number + offset)
	}
	return strings.Join(parts, "-")
}

// numbers gives each port of a published port or range.
func numbers(published string) []int {
	first, last, isRange := strings.Cut(published, "-")
	low, err := strconv.Atoi(first)
	if err != nil {
		return nil
	}
	high := low
	if isRange {
		if high, err = strconv.Atoi(last); err != nil {
			return nil
		}
	}
	var ports []int
	for port := low; port <= high; port++ {
		ports = append(ports, port)
	}
	return ports
}

var portOrRange = regexp.MustCompile(`^\d+(-\d+)?$`)

// portMoves gives each port of each published value and the port offset away, in order, each once. A range gives each of
// its ports. A value that is not a number or a range has no move.
func portMoves(published []string, offset int) []cargo.Port {
	var moves []cargo.Port
	seen := map[int]bool{}
	for _, entry := range published {
		if !portOrRange.MatchString(entry) {
			continue
		}
		for _, port := range numbers(entry) {
			if !seen[port] {
				seen[port] = true
				moves = append(moves, cargo.Port{From: strconv.Itoa(port), To: strconv.Itoa(port + offset)})
			}
		}
	}
	return moves
}
