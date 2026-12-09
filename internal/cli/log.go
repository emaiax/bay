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
	gray   = "\x1b[38;5;244m"
	bold   = "\x1b[1m"
	reset  = "\x1b[0m"
)

// labelColors is the color of a label by its first word, so the steps of one domain read as one block.
var labelColors = map[string]string{"worktree": violet, "cargo": orange, "network": cyan, "containers": sand}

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
	// live says out is a terminal that the log can draw on in place: the line of a Compose call that runs.
	live bool
	// forceColor paints streams that are no terminal, for the gallery of colors of the tests.
	forceColor bool
	// gap says the next line of the tree comes after a blank one: a new phase, or a line after a warning or an error.
	// shown says the tree printed a line, so the first one gets no blank above it.
	gap, shown bool
	// held says Hold ended the steps, so Close prints the line with the time after the output that followed them.
	held bool
	// hidden is the step whose only line the tree hid, as a hook the config does not have. bare is the step whose line
	// the tree printed with no message, for Compose to go under, which its first message fills in place.
	hidden, bare string
	// acted says an engine call started or a plan printed since the tree began, so a failure is no refusal.
	acted bool
	// calling is the engine call that runs, for the output of Compose to go under it. headed is the call whose line
	// heads that output already, which the engine reports once it ends.
	calling, headed *call
	// hook is the hook command that runs. typed says one wrote under the step on the screen, where a user could type
	// rows the log cannot count.
	hook  *hook
	typed bool
	// lv is the line that shows the step that runs, on a terminal.
	lv liveLine
}

type running struct {
	label string
	// since is when it began, and printed says its line is in the tree, for the live line to come back to it. buried
	// says an action inside it printed since, so its line is no longer the last one.
	since           time.Time
	printed, buried bool
	// nested says an action ran inside it, which has the time already.
	nested bool
}

// call is one engine call. why says why it changed nothing, as already connected, in place of its time.
type call struct {
	tool, kind, subject string
	took                time.Duration
	why                 string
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
	return &Log{out: out, err: err, Level: level, Prefix: prefix, color: color, tree: isTerminal(out),
		live: isTerminal(out), now: time.Now, start: time.Now()}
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
	l.gap = true
	l.apart(l.err)
	if l.Prefix {
		l.println(l.err, l.line("error", message, ""))
	} else {
		l.println(l.err, l.hinted(red, message))
	}
	l.gap = l.tree
}

// hinted is a warning or an error: bay: in its color, then the message. On a terminal its lines sit under the first and
// the last ". Run <command>" goes on its own line as Run: <command>; off one the message stays as is, for scripts.
func (l *Log) hinted(color, message string) string {
	head := l.paint(l.err, color, "bay:", " ")
	if !l.colored(l.err) && !isTerminal(l.err) {
		return head + message
	}
	// Each line of the message after the first sits under its text, past bay:.
	message = strings.ReplaceAll(message, "\n", "\n     ")
	i := strings.LastIndex(message, ". Run ")
	if i < 0 {
		return head + message
	}
	return head + message[:i] + ".\n     " + l.paint(l.err, bold, "Run", ": ") + message[i+len(". Run "):]
}

func (l *Log) Warn(message string) {
	if l.on("info") {
		l.flushLines()
		line := l.line("warn", message, "")
		if !l.Prefix {
			line = l.hinted(yellow, message)
		}
		// The engine calls of the step so far stay with it, above the warning.
		if n := len(l.steps); l.tree && n > 0 && l.open == l.steps[n-1].label {
			l.flush()
		}
		l.gap = true
		l.apart(l.err)
		l.println(l.err, line)
		if isTerminal(l.err) {
			l.count(line)
		}
		l.gap = l.tree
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

// Step prints one line of a step under its label, such as network create. A message that starts with "skip: " is a
// step with nothing to do: gray, and marked · in the tree. One that starts with "idle: " is a step with nothing to do
// that the tree shows only under --verbose, as a hook the config does not have; elsewhere it prints as "skip: ".
//
// The engine calls of the step so far go under the line, in the tree as off a terminal, where they come before it: a
// step logs what it did once it did it, as copy volumes logs each volume after its copy.
func (l *Log) Step(label, message string) {
	l.step(label, message)
	l.under(label)
}

// under prints the engine calls so far under the last line of the step, in the tree.
func (l *Log) under(label string) {
	if l.tree && l.open == label {
		l.flush()
	}
}

func (l *Log) step(label, message string) {
	if !l.on("info") {
		return
	}
	if reason, ok := strings.CutPrefix(message, "idle: "); ok {
		if l.tree && !l.on("debug") {
			l.hidden = label
			return
		}
		message = "skip: " + reason
	}
	phase, name := cutLabel(label)
	if !l.tree {
		// The engine calls so far came before this line.
		l.flush()
		l.Info(l.columns(phase, name, message))
		l.label = label
		return
	}
	text := l.summary(message)
	after, skipped := strings.CutPrefix(message, "skip: ")
	if skipped {
		text = l.paint(l.out, gray, bay.Plain(after), "")
	}
	if label == l.open {
		if l.bare == label {
			l.bare = ""
			if !skipped && l.fill(name, text) {
				return
			}
		}
		// A line after the first of a step is an item of it, as a reconnect after the summary of Compose.
		if skipped {
			message = after
		}
		l.tell(l.item(message))
		return
	}
	mark := l.paint(l.out, green, "✓", "")
	if skipped {
		mark = l.paint(l.out, gray, "·", "")
	}
	l.heading(phase)
	l.label, l.open, l.rows, l.typed, l.bare = label, label, 0, false, ""
	l.printed(label)
	if text == "" {
		l.tell("  " + mark + " " + l.paint(l.out, bold, name, ""))
		return
	}
	l.tell("  " + mark + " " + l.paint(l.out, bold, pad(name), "") + text)
}

// List prints a step that acted on several items: the summary, then one line per item. The tree puts them under the
// step without prefix; off a terminal each line has the full name, so grep keeps whole events. An empty summary
// leaves the line of the step bare in the tree, and prints no line of its own elsewhere.
//
// A summary that starts with "quiet: " is a step the tree shows only under --verbose, with its items: one that ran and
// found the common case. Off a terminal it prints its line alone, as any summary.
func (l *Log) List(label, summary, prefix string, items []string) {
	if !l.on("info") {
		return
	}
	if rest, quiet := strings.CutPrefix(summary, "quiet: "); quiet {
		switch {
		case l.tree && !l.on("debug"):
			l.hidden = label
			return
		case !l.tree:
			l.step(label, rest)
			return
		}
		summary = rest
	}
	if summary != "" || l.tree {
		l.step(label, summary)
	} else {
		l.flush()
		l.label = label
	}
	phase, name := cutLabel(label)
	for _, item := range items {
		if !l.tree {
			l.Info(l.columns(phase, name, item))
			continue
		}
		l.tell(l.item(strings.TrimPrefix(item, prefix)))
	}
	l.under(label)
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
	l.open = ""
	now := time.Now()
	l.steps = append(l.steps, running{label: label, since: now})
	l.living(func(lv *liveLine) { lv.label, lv.since, lv.open, lv.call = label, now, false, "" })
	l.startLive()
}

func (l *Log) End(label string, took time.Duration, err error) {
	var ended running
	if n := len(l.steps); n > 0 {
		ended, l.steps = l.steps[n-1], l.steps[:n-1]
	}
	l.calling, l.headed = nil, nil
	var outer running
	if n := len(l.steps); n > 0 {
		outer = l.steps[n-1]
	}
	l.living(func(lv *liveLine) {
		lv.label, lv.since, lv.open, lv.call = outer.label, outer.since,
			outer.printed && !outer.buried, ""
	})
	phase, name := cutLabel(label)
	// A step the tree hides, with no engine call, adds no time: its phase may have no heading.
	hidden := l.hidden == label && len(l.calls) == 0 && err == nil
	l.hidden = ""
	if !ended.nested && !hidden {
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
	if err != nil && !printed && len(l.calls) == 0 && !l.shown && !l.typed && !l.acted {
		// A refusal before anything ran, as a branch docked already, prints no tree: the error says it all.
		return
	}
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
	l.label, l.open, l.rows, l.typed, l.bare = label, label, 0, false, ""
	if err == nil {
		l.bare = label
	}
	l.printed(label)
	l.tell("  " + mark + " " + l.paint(l.out, bold, name, ""))
}

// fail marks ✗ the first line of the step, printed ✓ before it failed, when that line is still on the screen. With
// --verbose or --debug the trace goes between the lines, uncounted, so the step gets a line of its own instead.
func (l *Log) fail(name string) {
	height, _ := l.size()
	if l.Prefix || l.on("debug") || l.typed || l.rows == 0 || l.rows >= height {
		l.tell("  " + l.paint(l.out, red, "✗", "") + " " + name)
		return
	}
	l.lv.mu.Lock()
	defer l.lv.mu.Unlock()
	l.clearLive()
	fmt.Fprintf(l.out, "\x1b[%dA\r  %s\x1b[%dB\r", l.rows, l.paint(l.out, red, "✗", ""), l.rows) //nolint:errcheck // as println
}

// fill writes the message of a step on its line, printed bare before Compose drew under it, when that line is still on
// the screen. It says false where fail would print a line of its own, for the message to go as an item.
func (l *Log) fill(name, text string) bool {
	height, width := l.size()
	line := "  " + l.paint(l.out, green, "✓", "") + " " + l.paint(l.out, bold, pad(name), "") + text
	// A line wider than the screen would wrap over the call under it: it goes as an item.
	if l.Prefix || l.on("debug") || l.typed || l.rows == 0 || l.rows >= height ||
		runewidth.StringWidth(ansi.ReplaceAllString(line, "")) >= width {
		return false
	}
	l.lv.mu.Lock()
	defer l.lv.mu.Unlock()
	l.clearLive()
	fmt.Fprintf(l.out, "\x1b[%dA\r%s\x1b[K\x1b[%dB\r", l.rows, line, l.rows) //nolint:errcheck // as println
	return true
}

// Calling takes an engine call as it starts, for the live line to show what the step waits on.
func (l *Log) Calling(tool, kind, subject string) {
	if !l.on("info") || len(l.steps) == 0 {
		return
	}
	l.calling, l.headed, l.acted = &call{tool: tool, kind: kind, subject: subject}, nil, true
	now := time.Now()
	l.living(func(lv *liveLine) { lv.call, lv.callSince = "↳ "+command(tool, kind, subject), now })
}

// Ended forgets the call that ran, which had nothing to report.
func (l *Log) Ended() {
	l.calling = nil
	l.living(func(lv *liveLine) { lv.call = "" })
}

// Engine takes one call of the engine at info: tool docker, kind network connect, subject the network and what joins
// it. Each call gets a line of its own, so grep finds every name: in the tree when the step ends, off a terminal before
// the next line of the step.
func (l *Log) Engine(tool, kind, subject string, took time.Duration) {
	l.Ended()
	// The line of a Compose call heads its output already, with its time.
	if h := l.headed; h != nil && h.tool == tool && h.kind == kind && h.subject == subject {
		l.headed = nil
		return
	}
	l.call(call{tool: tool, kind: kind, subject: subject, took: took})
}

// Unchanged takes a call of the engine that changed nothing, with why in place of its time, as a network connect of a
// container on the network already.
func (l *Log) Unchanged(tool, kind, subject, why string) {
	l.Ended()
	l.call(call{tool: tool, kind: kind, subject: subject, why: why})
}

func (l *Log) call(c call) {
	if !l.on("info") || len(l.steps) == 0 {
		return
	}
	l.calls = append(l.calls, c)
}

// flush prints the engine calls not printed yet: under the step in the tree, as lines of the tool elsewhere.
func (l *Log) flush() {
	calls := l.calls
	l.calls = nil
	for _, c := range calls {
		end := duration(c.took)
		if c.why != "" {
			end = c.why
		}
		if !l.tree {
			l.Info(l.columns(c.tool, c.kind, strings.TrimPrefix(c.subject+"  "+end, "  ")))
			continue
		}
		color := gray
		if c.why == "" {
			color = timeColor(c.took)
		}
		l.tell(l.process(command(c.tool, c.kind, c.subject), end, color))
	}
}

// flushLines prints the engine calls before a warning or an error off a terminal, where lines go in the order they
// happened. The tree keeps them for the line of their step.
func (l *Log) flushLines() {
	if !l.tree {
		l.flush()
	}
}

// Hold ends the steps before the output that follows them, such as the URLs of bay start, with a blank line, and
// keeps the line with the time for Close, so it is the last one the command prints.
func (l *Log) Hold() {
	l.stopLive()
	l.flush()
	if l.label != "" {
		l.println(l.out, "")
		l.held = true
	}
	l.label, l.phase, l.open, l.shown, l.typed, l.acted = "", "", "", false, false, false
}

// Close ends the steps: in the tree, a line with the time of the command and of each phase, unless --dry-run printed
// a plan. Then a blank line between the steps and any output that follows them. After Hold, the line with the time
// comes after that output instead, set apart by a blank line, and ends the command.
func (l *Log) Close() {
	l.stopLive()
	l.flush()
	if l.label != "" || l.held {
		if l.tree && !l.planned && l.on("info") {
			parts := make([]string, len(l.took))
			for i, p := range l.took {
				parts[i] = p.phase + " " + duration(p.took)
			}
			done := l.paint(l.out, gray, "done in "+duration(l.now().Sub(l.start))+": "+strings.Join(parts, ", "), "")
			if l.held {
				l.println(l.out, "")
				l.println(l.out, done)
			} else {
				l.gap = true
				l.tell(done)
			}
		}
		if !l.held {
			l.println(l.out, "")
		}
	}
	l.label, l.phase, l.open, l.took, l.shown, l.held, l.typed, l.acted = "", "", "", nil, false, false, false, false
}

// tell prints a line of the tree and counts its rows.
func (l *Log) tell(line string) {
	l.apart(l.out)
	l.Info(line)
	l.count(line)
}

// apart prints the blank line that gap asks for, in the tree, once a line came before it.
func (l *Log) apart(w io.Writer) {
	if l.tree && l.gap && l.shown && l.on("info") {
		l.println(w, "")
		// A blank line on an error stream that is no terminal takes no row of the screen.
		if w == l.out || isTerminal(w) {
			l.count("")
		}
	}
	l.gap = false
	l.shown = l.shown || l.tree
}

// ansi matches the color codes, which take no room on the screen.
var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// count adds the rows a line takes on the terminal, more than one when it wraps.
func (l *Log) count(line string) {
	_, width := l.size()
	for part := range strings.SplitSeq(line, "\n") {
		n := runewidth.StringWidth(ansi.ReplaceAllString(part, ""))
		l.rows += max(1, (n+width-1)/width)
	}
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
		l.gap = true
		l.tell(l.paint(l.out, bold+phaseColor(phase), phase, ""))
	}
}

// columns is one line off a terminal: the seconds since the command started, the phase, the step and the message.
func (l *Log) columns(phase, name, message string) string {
	return fmt.Sprintf("%5.1fs  %-10s %s%s", l.now().Sub(l.start).Seconds(), phase, pad(name), message)
}

// item is a line of the tree under a step, after its first one: a green · and the text gray, at column 4.
func (l *Log) item(text string) string {
	return "    " + l.paint(l.out, green, "·", " ") + l.paint(l.out, gray, bay.Plain(text), "")
}

// process is the line of a process bay ran under its step, an engine call or a hook command: a green ↳, the command
// gray, and its time, or why it changed nothing, in color. It has no time while it runs.
func (l *Log) process(command, end, color string) string {
	line := "    " + l.paint(l.out, green, "↳", " ") + l.paint(l.out, gray, command, "")
	if end == "" {
		return line
	}
	return line + "  " + l.paint(l.out, color, end, "")
}

// pad gives a name its column, and a space after one that fills it.
func pad(name string) string {
	return fmt.Sprintf("%-*s ", nameWidth, name)
}

// cutLabel gives the phase of a label, its first word, and the step, the rest.
func cutLabel(label string) (string, string) {
	phase, name, _ := strings.Cut(label, " ")
	return phase, name
}

// phaseColor is the color of a phase, so the steps of one domain read as one block. Another phase is bold alone: each
// color left is a role.
func phaseColor(phase string) string {
	return labelColors[phase]
}

// duration is a time as a person reads it: 120ms under a second, 1.4s under a minute, 2m18s above.
func duration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d.Round(100*time.Millisecond) < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	seconds := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("%dm%02ds", seconds/60, seconds%60)
}

// Plan prints the lines of the plan of --dry-run, the output that command exists for, so --quiet keeps them.
func (l *Log) Plan(lines ...string) {
	l.planned, l.acted = true, true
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

func (l *Log) colored(w io.Writer) bool { return l.color && (l.forceColor || isTerminal(w)) }

// paint gives text in color on a terminal, then rest. An empty text takes no color codes.
func (l *Log) paint(w io.Writer, color, text, rest string) string {
	if l.colored(w) && text != "" {
		return color + text + reset + rest
	}
	return text + rest
}

// println writes one log line with bay.Puts, without the marks of bay.Count and bay.Name that the tree did not paint.
// A write that fails, such as to a closed pipe, has nowhere to be reported.
func (l *Log) println(w io.Writer, line string) {
	l.lv.mu.Lock()
	defer l.lv.mu.Unlock()
	l.clearLive()
	bay.Puts(w, bay.Plain(line)) //nolint:errcheck // a failed log line has nowhere to go
}

// timeColor is the color of the time of a call: yellow from 10s, where the command waited, gray below.
func timeColor(d time.Duration) string {
	if d >= 10*time.Second {
		return yellow
	}
	return gray
}

// summary paints the summary of a step: gray, with what it touched, a count or a name, strong.
func (l *Log) summary(line string) string {
	if line == "" || !l.colored(l.out) {
		return bay.Plain(line)
	}
	strong := func(s string) string { return reset + bold + s + reset + gray }
	return gray + bay.Paint(line, strong, strong) + reset
}

// isTerminal says whether w is attached to a terminal.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

// command is an engine call as a line names it: docker network connect x_bay terra, or docker compose stop with no
// subject.
func command(tool, kind, subject string) string {
	return strings.TrimSpace(tool + " " + kind + " " + subject)
}
