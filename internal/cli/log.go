package cli

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
	"golang.org/x/term"

	"github.com/emaiax/bay/internal/bay"
)

var order = []string{"error", "info", "debug"}

// The ANSI codes of the colors bay uses, as cli-ui writes them.
const (
	red     = "\x1b[31m"
	green   = "\x1b[32m"
	yellow  = "\x1b[33m"
	blue    = "\x1b[94m"
	magenta = "\x1b[35m"
	cyan    = "\x1b[36m"
	gray    = "\x1b[38;5;244m"
	reset   = "\x1b[0m"
)

// labelColors is the color of a label by its first word, so the steps of one domain read as one block.
var labelColors = map[string]string{"worktree": blue, "cargo": magenta, "network": cyan, "containers": green}

// Log prints every message about the work of a command. The output a command exists for, such as the lines of bay env
// or the table of bay ls, goes straight to out instead, so --quiet never hides it.
//
// The steps of a workflow print as a tree on a terminal: a heading per phase, the first word of a label, then a line per
// step and the engine calls under it. Off a terminal each event is one line, in the order it happened: the seconds since
// the start, the phase, the step and the message, so grep keeps whole events.
type Log struct {
	out, err io.Writer
	// Level is the verbosity of the config, or the one of --verbose, --debug or --quiet, which win.
	Level string
	// Prefix starts each line with its level, as [debug], under --debug.
	Prefix bool
	color  bool
	tree   bool
	now    func() time.Time
	start  time.Time
	// label is the step of the last line, and phase the heading of the tree. open is the step whose line is the last
	// one of the tree, for the next line of that step to follow it, empty once another action begins.
	label, phase, open string
	// steps are the actions that run, from Begin to End, the innermost last, as bay prune runs bay undock for each
	// branch. Engine calls outside one are not shown at info.
	steps []running
	calls []call
	// rows are the rows of the terminal written since the first line of the step that runs, to mark it ✗ when it
	// fails after it printed ✓.
	rows int
	// took is the time of each phase, in the order they first ran, for the line that ends the tree.
	took []phaseTime
	// planned says --dry-run printed a plan, so there is no time to report.
	planned bool
	// listed are the items the open step listed, whose engine calls fold to ×N in the tree.
	listed []string
}

type running struct {
	label string
	// nested says an action ran inside it, which has the time already.
	nested bool
}

// call is one or more engine calls of one kind in a row, folded into one line.
type call struct {
	tool, kind string
	subjects   []string
	took       time.Duration
}

type phaseTime struct {
	phase string
	took  time.Duration
}

// nameWidth fits the longest step and engine call, network disconnect.
const nameWidth = 18

// NewLog gives the Log of out and err. color is false under NO_COLOR; a stream gets color only when it is a terminal,
// and the steps print as a tree only when out is one.
func NewLog(out, err io.Writer, level string, prefix, color bool) *Log {
	return &Log{out: out, err: err, Level: level, Prefix: prefix, color: color, tree: isTerminal(out), now: time.Now,
		start: time.Now()}
}

// LogLevel is the level of a command: --verbose and --debug win over --quiet, which wins over verbosity.
func LogLevel(verbose, debug, quiet bool, verbosity string) string {
	switch {
	case verbose || debug:
		return "debug"
	case quiet:
		return "error"
	}
	return verbosity
}

func (l *Log) Error(message string) {
	l.flushLines()
	l.println(l.err, l.line("error", message, l.paint(l.err, red, "bay:", " ")))
}

func (l *Log) Warn(message string) {
	if l.on("info") {
		l.flushLines()
		line := l.line("warn", message, l.paint(l.err, yellow, "bay:", " "))
		l.println(l.err, line)
		if isTerminal(l.err) {
			l.count(line)
		}
	}
}

func (l *Log) Info(message string) {
	if l.on("info") {
		l.println(l.out, l.line("info", message, ""))
	}
}

func (l *Log) Debug(message string) {
	if l.on("debug") {
		l.println(l.err, l.line("debug", message, "bay: "))
	}
}

// Output gives where a Compose call that changes state shows its output, nil under --quiet, and whether it is the
// terminal, for Compose to draw its live screen on it. Off a terminal the engine calls so far print first.
func (l *Log) Output() (io.Writer, bool) {
	if !l.on("info") {
		return nil, false
	}
	if !l.tree {
		l.flush()
		return l.out, false
	}
	if n := len(l.steps); n > 0 && l.open != l.steps[n-1].label {
		l.headline(l.steps[n-1].label, nil)
	}
	// The tree cannot count the rows Compose draws, so a ✗ goes on a line of its own.
	l.rows = 1 << 30
	return l.out, true
}

// Step prints one line of a step under its label, such as network create. A message that starts with "skip: " is a
// step with nothing to do: gray, and marked · in the tree.
func (l *Log) Step(label, message string) {
	if !l.on("info") {
		return
	}
	phase, name := cutLabel(label)
	if !l.tree {
		// The engine calls so far came before this line.
		l.flush()
		l.Info(l.columns(phase, name, message))
		l.label = label
		return
	}
	text := message
	if after, ok := strings.CutPrefix(message, "skip: "); ok {
		text = l.paint(l.out, gray, after, "")
	}
	if label == l.open {
		l.tell(continuation(text))
		return
	}
	mark := l.paint(l.out, green, "✓", "")
	if text != message {
		mark = l.paint(l.out, gray, "·", "")
	}
	l.heading(phase)
	l.label, l.open, l.rows, l.listed = label, label, 0, nil
	l.tell("  " + mark + " " + pad(name) + text)
}

// List prints a step that acted on several items: the summary, then one line per item. The tree puts them under the
// step without prefix; off a terminal each line has the full name, so grep keeps whole events.
func (l *Log) List(label, summary, prefix string, items []string) {
	if !l.on("info") {
		return
	}
	l.Step(label, summary)
	phase, name := cutLabel(label)
	for _, item := range items {
		if !l.tree {
			l.Info(l.columns(phase, name, item))
			continue
		}
		l.tell(continuation(strings.TrimPrefix(item, prefix)))
	}
	l.listed = append(l.listed, items...)
}

// Begin and End mark the action that runs, as pipeline.Watcher, so the engine calls go under it and its phase gets
// its time. A failed action is marked ✗.
func (l *Log) Begin(label string) {
	if n := len(l.steps); n > 0 {
		l.steps[n-1].nested = true
		// The calls so far are of the action that runs this one.
		l.own(l.steps[n-1].label, nil)
	}
	l.flush()
	l.open, l.listed = "", nil
	l.steps = append(l.steps, running{label: label})
}

func (l *Log) End(label string, took time.Duration, err error) {
	var ended running
	if n := len(l.steps); n > 0 {
		ended, l.steps = l.steps[n-1], l.steps[:n-1]
	}
	phase, name := cutLabel(label)
	if !ended.nested {
		if i := slices.IndexFunc(l.took, func(p phaseTime) bool { return p.phase == phase }); i >= 0 {
			l.took[i].took += took
		} else {
			l.took = append(l.took, phaseTime{phase, took})
		}
	}
	if !l.on("info") {
		l.calls = nil
		return
	}
	if !l.tree {
		if len(l.calls) > 0 {
			l.label = label
		}
		l.flush()
		if err != nil {
			l.Info(l.columns(phase, name, "failed"))
			l.label = label
		}
		return
	}
	printed := l.open == label
	l.own(label, err)
	l.flush()
	if printed && err != nil {
		l.fail(name)
	}
}

// own gives the action a line in the tree when it has none yet and failed or called the engine, for its calls to go
// under.
func (l *Log) own(label string, err error) {
	if !l.tree || !l.on("info") || l.open == label || err == nil && len(l.calls) == 0 {
		return
	}
	l.headline(label, err)
}

// headline prints the line of an action with no message: its mark and its name.
func (l *Log) headline(label string, err error) {
	phase, name := cutLabel(label)
	mark := l.paint(l.out, green, "✓", "")
	if err != nil {
		mark = l.paint(l.out, red, "✗", "")
	}
	l.heading(phase)
	l.label, l.open, l.rows = label, label, 0
	l.tell("  " + mark + " " + name)
}

// fail marks ✗ the first line of the step, printed ✓ before it failed, when that line is still on the screen. With
// --verbose or --debug the trace goes between the lines, uncounted, so the step gets a line of its own instead.
func (l *Log) fail(name string) {
	height, _ := l.size()
	if l.Prefix || l.on("debug") || l.rows == 0 || l.rows >= height {
		l.tell("  " + l.paint(l.out, red, "✗", "") + " " + name)
		return
	}
	fmt.Fprintf(l.out, "\x1b[%dA\r  %s\x1b[%dB\r", l.rows, l.paint(l.out, red, "✗", ""), l.rows) //nolint:errcheck // as println
}

// Engine takes one call of the engine at info: tool docker, kind network connect, subject the network. Calls of one
// kind in a row fold into one line, printed when the step ends, and off a terminal also before its next line.
func (l *Log) Engine(tool, kind, subject string, took time.Duration) {
	if !l.on("info") || len(l.steps) == 0 {
		return
	}
	if n := len(l.calls); n > 0 && l.calls[n-1].tool == tool && l.calls[n-1].kind == kind {
		l.calls[n-1].subjects = append(l.calls[n-1].subjects, subject)
		l.calls[n-1].took += took
		return
	}
	l.calls = append(l.calls, call{tool: tool, kind: kind, subjects: []string{subject}, took: took})
}

// flush prints the engine calls not printed yet: under the step in the tree, as lines of the tool elsewhere.
func (l *Log) flush() {
	calls := l.calls
	l.calls = nil
	for _, c := range calls {
		subject := fold(c.subjects)
		if l.tree {
			// The step listed the subjects already. --verbose keeps them.
			if len(c.subjects) > 1 && !l.on("debug") && !slices.ContainsFunc(c.subjects, func(s string) bool {
				return !slices.Contains(l.listed, s)
			}) {
				subject = fmt.Sprintf("×%d", len(c.subjects))
			}
			l.tell(l.paint(l.out, gray, "    ↳ "+c.tool+" "+c.kind+" "+subject+"  "+duration(c.took), ""))
			continue
		}
		l.Info(l.columns(c.tool, c.kind, subject+"  "+duration(c.took)))
	}
}

// flushLines prints the engine calls before a warning or an error off a terminal, where lines go in the order they
// happened. The tree keeps them for the line of their step.
func (l *Log) flushLines() {
	if !l.tree {
		l.flush()
	}
}

// fold is the subjects of calls of one kind in a row: one subject, the subject and ×N when they are all the same, or
// the first three and how many more.
func fold(subjects []string) string {
	uniq := slices.Compact(slices.Clone(subjects))
	switch {
	case len(subjects) == 1:
		return subjects[0]
	case len(uniq) == 1:
		return fmt.Sprintf("%s ×%d", uniq[0], len(subjects))
	case len(subjects) <= 3:
		return strings.Join(subjects, ", ")
	}
	return fmt.Sprintf("%s +%d", strings.Join(subjects[:3], ", "), len(subjects)-3)
}

// Close ends the steps: in the tree, a line with the time of the command and of each phase, unless --dry-run printed
// a plan. Then a blank line between the steps and the output that follows them, such as the URLs of bay start.
func (l *Log) Close() {
	l.flush()
	if l.label != "" {
		if l.tree && !l.planned && l.on("info") {
			parts := make([]string, len(l.took))
			for i, p := range l.took {
				parts[i] = p.phase + " " + duration(p.took)
			}
			l.Info(l.paint(l.out, gray, "done in "+duration(l.now().Sub(l.start))+": "+strings.Join(parts, ", "), ""))
		}
		l.println(l.out, "")
	}
	l.label, l.phase, l.open, l.took = "", "", "", nil
}

// tell prints a line of the tree and counts its rows.
func (l *Log) tell(line string) {
	l.Info(line)
	l.count(line)
}

// ansi matches the color codes, which take no room on the screen.
var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// count adds the rows a line takes on the terminal, more than one when it wraps.
func (l *Log) count(line string) {
	_, width := l.size()
	n := runewidth.StringWidth(ansi.ReplaceAllString(line, ""))
	l.rows += max(1, (n+width-1)/width)
}

// size is the height and width of the terminal of out, or a size no line reaches when it has none.
func (l *Log) size() (int, int) {
	if f, ok := l.out.(*os.File); ok {
		if w, h, err := term.GetSize(int(f.Fd())); err == nil && w > 0 {
			return h, w
		}
	}
	return 1 << 16, 1 << 16
}

// heading prints the phase of the tree when it changes.
func (l *Log) heading(phase string) {
	if phase != l.phase {
		l.phase = phase
		l.Info(l.paint(l.out, phaseColor(phase), phase, ""))
	}
}

// columns is one line off a terminal: the seconds since the command started, the phase, the step and the message.
func (l *Log) columns(phase, name, message string) string {
	return fmt.Sprintf("%5.1fs  %-10s %s%s", l.now().Sub(l.start).Seconds(), phase, pad(name), message)
}

// continuation is a line of the tree at the column of the message of a step.
func continuation(text string) string { return strings.Repeat(" ", 4+nameWidth+1) + text }

// pad gives a name its column, and a space after one that fills it.
func pad(name string) string {
	return fmt.Sprintf("%-*s ", nameWidth, name)
}

// cutLabel gives the phase of a label, its first word, and the step, the rest.
func cutLabel(label string) (string, string) {
	phase, name, _ := strings.Cut(label, " ")
	return phase, name
}

// phaseColor is the color of a phase, so the steps of one domain read as one block.
func phaseColor(phase string) string {
	if color, ok := labelColors[phase]; ok {
		return color
	}
	return yellow
}

// duration is a time as a person reads it: 120ms under a second, 1.4s above.
func duration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	return fmt.Sprintf("%.1fs", d.Seconds())
}

// Plan prints the lines of the plan of --dry-run, the output that command exists for, so --quiet keeps them.
func (l *Log) Plan(lines ...string) {
	l.planned = true
	for _, line := range lines {
		l.println(l.out, line)
	}
}

func (l *Log) line(level, message, plain string) string {
	if !l.Prefix {
		return plain + message
	}
	return "[" + level + "] " + message
}

func (l *Log) on(level string) bool {
	return slices.Index(order, l.Level) >= slices.Index(order, level)
}

func (l *Log) colored(w io.Writer) bool { return l.color && isTerminal(w) }

// paint gives text in color on a terminal, then rest.
func (l *Log) paint(w io.Writer, color, text, rest string) string {
	if l.colored(w) {
		return color + text + reset + rest
	}
	return text + rest
}

// println writes one log line with bay.Puts. A write that fails, such as to a closed pipe, has nowhere to be reported.
func (l *Log) println(w io.Writer, line string) {
	bay.Puts(w, line) //nolint:errcheck // a failed log line has nowhere to go
}

// isTerminal says whether w is attached to a terminal.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}
