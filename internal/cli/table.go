package cli

import (
	"strings"
	"unicode/utf8"
)

// gap parts the columns of a table.
const gap = "    "

// Table gives rows as columns, each padded to its widest cell, a gap apart, with no space at the end of a line.
func Table(rows [][]string) []string {
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	lines := make([]string, len(rows))
	for r, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = ljust(cell, widths[i])
		}
		lines[r] = strings.TrimRight(strings.Join(cells, gap), " \t\n\v\f\r\x00")
	}
	return lines
}

// ljust pads s with spaces to width runes.
func ljust(s string, width int) string {
	if n := utf8.RuneCountInString(s); n < width {
		return s + strings.Repeat(" ", width-n)
	}
	return s
}
