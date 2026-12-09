package cli

import (
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
	"golang.org/x/term"

	"github.com/emaiax/bay/internal/workflow/run"
)

var order = []string{"error", "info", "debug"}

// Log prints every message about the work of a command. The output a command exists for, such as the lines of bay env
// or the table of bay ls, goes straight to out instead, so --quiet never hides it.
//
// The steps of a workflow print as a tree on a terminal: a heading per phase, the first word of a label, then a line per
// step and the engine calls under it. Off a terminal each event is one line, in the order it happened: the seconds since
// the start, the phase, the step and the message, so grep keeps whole events.
type Log struct {
	out, err io.Writer
	// in is the input of bay, which the hooks read.
	in io.Reader
	// home is $HOME, which Tilde writes as ~.
	home string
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

// newLog gives the Log of out and err. color is false under NO_COLOR; a stream gets color only when it is a terminal,
// and the steps print as a tree only when out is one.
func newLog(out, err io.Writer, level string, prefix, color bool) *Log {
	return &Log{out: out, err: err, Level: level, Prefix: prefix, color: color, tree: isTerminal(out),
		live: isTerminal(out), now: time.Now, start: time.Now()}
}

// logLevel is the level of a command: --verbose and --debug win over --quiet, which wins over verbosity.
func logLevel(verbose, debug, quiet bool, verbosity string) string {
	switch {
	case verbose || debug:
		return "debug"
	case quiet:
		return "error"
	}
	return verbosity
}

func (log *Log) Error(message string) {
	log.flushLines()
	log.gap = true
	log.apart(log.err)
	if log.Prefix {
		log.println(log.err, log.line("error", message, ""))
	} else {
		log.println(log.err, log.hinted(red, message))
	}
	log.gap = log.tree
}

// hinted is a warning or an error: bay: in its color, then the message. On a terminal its lines sit under the first and
// the last ". Run <command>" goes on its own line as Run: <command>; off one the message stays as is, for scripts.
func (log *Log) hinted(color, message string) string {
	head := log.paint(log.err, color, "bay:", " ")
	if !log.colored(log.err) && !isTerminal(log.err) {
		return head + message
	}
	// Each line of the message after the first sits under its text, past bay:.
	message = strings.ReplaceAll(message, "\n", "\n     ")
	runAt := strings.LastIndex(message, ". Run ")
	if runAt < 0 {
		return head + message
	}
	return head + message[:runAt] + ".\n     " + log.paint(log.err, bold, "Run", ": ") + message[runAt+len(". Run "):]
}

func (log *Log) Warn(message string) {
	if log.on("info") {
		log.flushLines()
		line := log.line("warn", message, "")
		if !log.Prefix {
			line = log.hinted(yellow, message)
		}
		// The engine calls of the step so far stay with it, above the warning.
		if count := len(log.steps); log.tree && count > 0 && log.open == log.steps[count-1].label {
			log.flush()
		}
		log.gap = true
		log.apart(log.err)
		log.println(log.err, line)
		if isTerminal(log.err) {
			log.count(line)
		}
		log.gap = log.tree
	}
}

func (log *Log) Info(message string) {
	if log.on("info") {
		log.println(log.out, log.line("info", message, ""))
	}
}

func (log *Log) Debug(message string) {
	if log.on("debug") {
		log.println(log.err, log.line("debug", message, "bay: "))
	}
}

// flush prints the engine calls not printed yet: under the step in the tree, as lines of the tool elsewhere.
func (log *Log) flush() {
	calls := log.calls
	log.calls = nil
	for _, call := range calls {
		end := duration(call.took)
		if call.why != "" {
			end = call.why
		}
		if !log.tree {
			log.Info(log.columns(call.tool, call.kind, strings.TrimPrefix(call.subject+"  "+end, "  ")))
			continue
		}
		color := gray
		if call.why == "" {
			color = timeColor(call.took)
		}
		log.tell(log.process(command(call.tool, call.kind, call.subject), end, color))
	}
}

// flushLines prints the engine calls before a warning or an error off a terminal, where lines go in the order they
// happened. The tree keeps them for the line of their step.
func (log *Log) flushLines() {
	if !log.tree {
		log.flush()
	}
}

// Hold ends the steps before the output that follows them, such as the URLs of bay start, with a blank line, and
// keeps the line with the time for Close, so it is the last one the command prints.
func (log *Log) Hold() {
	log.stopLive()
	log.flush()
	if log.label != "" {
		log.println(log.out, "")
		log.held = true
	}
	log.label, log.phase, log.open, log.shown, log.typed, log.acted = "", "", "", false, false, false
}

// Close ends the steps: in the tree, a line with the time of the command and of each phase, unless --dry-run printed
// a plan. Then a blank line between the steps and any output that follows them. After Hold, the line with the time
// comes after that output instead, set apart by a blank line, and ends the command.
func (log *Log) Close() {
	log.stopLive()
	log.flush()
	if log.label != "" || log.held {
		if log.tree && !log.planned && log.on("info") {
			parts := make([]string, len(log.took))
			for i, phase := range log.took {
				parts[i] = phase.phase + " " + duration(phase.took)
			}
			done := log.paint(log.out, gray, "done in "+duration(log.now().Sub(log.start))+": "+strings.Join(parts, ", "), "")
			if log.held {
				log.println(log.out, "")
				log.println(log.out, done)
			} else {
				log.gap = true
				log.tell(done)
			}
		}
		if !log.held {
			log.println(log.out, "")
		}
	}
	log.label, log.phase, log.open, log.took, log.shown, log.held, log.typed, log.acted = "", "", "", nil, false, false, false, false
}

// tell prints a line of the tree and counts its rows.
func (log *Log) tell(line string) {
	log.apart(log.out)
	log.Info(line)
	log.count(line)
}

// apart prints the blank line that gap asks for, in the tree, once a line came before it.
func (log *Log) apart(writer io.Writer) {
	if log.tree && log.gap && log.shown && log.on("info") {
		log.println(writer, "")
		// A blank line on an error stream that is no terminal takes no row of the screen.
		if writer == log.out || isTerminal(writer) {
			log.count("")
		}
	}
	log.gap = false
	log.shown = log.shown || log.tree
}

// count adds the rows a line takes on the terminal, more than one when it wraps.
func (log *Log) count(line string) {
	_, width := log.size()
	for part := range strings.SplitSeq(line, "\n") {
		partWidth := runewidth.StringWidth(ansi.ReplaceAllString(part, ""))
		log.rows += max(1, (partWidth+width-1)/width)
	}
}

// size is the height and width of the terminal of out, or a size no line reaches when it has none.
func (log *Log) size() (int, int) {
	if file, ok := log.out.(*os.File); ok {
		if width, height, err := term.GetSize(int(file.Fd())); err == nil && width > 0 {
			return height, width
		}
	}
	return 1 << 16, 1 << 16
}

// Plan prints the lines of the plan of --dry-run, the output that command exists for, so --quiet keeps them.
func (log *Log) Plan(lines ...string) {
	log.planned, log.acted = true, true
	for _, line := range lines {
		log.println(log.out, line)
	}
}

func (log *Log) line(level, message, plain string) string {
	if !log.Prefix {
		return plain + message
	}
	return "[" + level + "] " + message
}

func (log *Log) on(level string) bool {
	return slices.Index(order, log.Level) >= slices.Index(order, level)
}

// println writes one log line with run.Puts, without the marks of run.Count and run.Name that the tree did not paint.
// A write that fails, such as to a closed pipe, has nowhere to be reported.
func (log *Log) println(writer io.Writer, line string) {
	log.lv.mu.Lock()
	defer log.lv.mu.Unlock()
	log.clearLive()
	run.Puts(writer, run.Plain(line)) //nolint:errcheck // a failed log line has nowhere to go
}

// Print writes a line of data on the output, at every level. It goes over the live line, as a line of the log does.
func (log *Log) Print(line string) error {
	log.lv.mu.Lock()
	defer log.lv.mu.Unlock()
	log.clearLive()
	return run.Puts(log.out, line)
}

// In is the input of bay, which the hooks read.
func (log *Log) In() io.Reader { return log.in }

// Tilde writes the home directory of a path as ~, as a shell prints it, for a log line. An empty HOME leaves the path
// as is, where the tables of tilde put ~ in front of it.
func (log *Log) Tilde(path string) string {
	if log.home == "" {
		return path
	}
	return tilde(path, &log.home)
}

// summary paints the summary of a step: gray, with what it touched, a count or a name, strong.
func (log *Log) summary(line string) string {
	if line == "" || !log.colored(log.out) {
		return run.Plain(line)
	}
	strong := func(text string) string { return reset + bold + text + reset + gray }
	return gray + run.Paint(line, strong, strong) + reset
}
