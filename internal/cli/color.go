package cli

import (
	"io"
	"os"
	"regexp"
	"time"

	"golang.org/x/term"
)

// The ANSI codes of the colors bay uses. docs/log-design.html gives each a role: green ok, yellow warn, red fail, blue
// ident (a URL or a variable to copy), gray muted, bold strong. The hues of the phases are no role.
const (
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	blue   = "\x1b[34m"
	cyan   = "\x1b[36m"
	violet = "\x1b[38;5;99m"
	orange = "\x1b[38;5;208m"
	sand   = "\x1b[38;5;180m"
	teal   = "\x1b[38;5;43m"
	gray   = "\x1b[38;5;244m"
	bold   = "\x1b[1m"
	reset  = "\x1b[0m"
)

// labelColors is the color of a label by its first word, so the steps of one domain read as one block.
var labelColors = map[string]string{"worktree": violet, "dock": teal, "cargo": orange, "network": cyan, "container": sand}

// ansi matches the color codes, which take no room on the screen.
var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// phaseColor is the color of a phase, so the steps of one domain read as one block. Another phase is bold alone: each
// color left is a role.
func phaseColor(phase string) string {
	return labelColors[phase]
}

func (log *Log) colored(writer io.Writer) bool {
	return log.color && (log.forceColor || isTerminal(writer))
}

// paint gives text in color on a terminal, then rest. An empty text takes no color codes.
func (log *Log) paint(writer io.Writer, color, text, rest string) string {
	if log.colored(writer) && text != "" {
		return color + text + reset + rest
	}
	return text + rest
}

// timeColor is the color of the time of a call: yellow from 10s, where the command waited, gray below.
func timeColor(duration time.Duration) string {
	if duration >= 10*time.Second {
		return yellow
	}
	return gray
}

// isTerminal says whether writer is attached to a terminal.
func isTerminal(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(file.Fd()))
}
