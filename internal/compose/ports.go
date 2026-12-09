package compose

import (
	"regexp"
	"strconv"
	"strings"
)

// Shift moves a published port, or both ends of a range such as 8000-8002, by offset.
func Shift(published string, offset int) string {
	parts := strings.Split(published, "-")
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return published
		}
		parts[i] = strconv.Itoa(n + offset)
	}
	return strings.Join(parts, "-")
}

// Numbers gives each port of a published port or range.
func Numbers(published string) []int {
	first, last, isRange := strings.Cut(published, "-")
	a, err := strconv.Atoi(first)
	if err != nil {
		return nil
	}
	b := a
	if isRange {
		if b, err = strconv.Atoi(last); err != nil {
			return nil
		}
	}
	var ports []int
	for p := a; p <= b; p++ {
		ports = append(ports, p)
	}
	return ports
}

var portOrRange = regexp.MustCompile(`^\d+(-\d+)?$`)

// Move is one port of main and the port offset away, as strings. Host is the host of a source dock that publishes To,
// and "" for the worktree.
type Move struct{ From, To, Host string }

// Moves gives each port of each published value and the port offset away, in order, each once. A range gives each of
// its ports. A value that is not a number or a range has no move.
func Moves(published []string, offset int) []Move {
	var moves []Move
	seen := map[int]bool{}
	for _, p := range published {
		if !portOrRange.MatchString(p) {
			continue
		}
		for _, n := range Numbers(p) {
			if !seen[n] {
				seen[n] = true
				moves = append(moves, Move{From: strconv.Itoa(n), To: strconv.Itoa(n + offset)})
			}
		}
	}
	return moves
}
