package cli

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"time"
)

// Nest gives where a tool that the step label runs writes its output and its errors: one nested writer for both, a line
// of process output per line in the tree, a line of the step elsewhere. done prints a last line with no newline. Under
// --quiet they are the output and the error stream of bay, for the tool to write as is.
func (log *Log) Nest(label string) (io.Writer, io.Writer, func()) {
	if !log.on("info") {
		return log.out, log.err, func() {}
	}
	nested := &nested{log: log, label: label}
	return nested, nested, nested.flush
}

// hook is the hook command that runs in the tree. wrote says it wrote: its line is on the screen and the live line off.
type hook struct {
	text  string
	start time.Time
	wrote bool
}

// Command shows the hook command of the item that the step label runs, and gives what ends it. In the tree the live
// line shows it until it writes, as a prompt does, then its line prints and the live line leaves the screen to the user.
// One that wrote nothing gets its line with its time once it ends. Off a terminal it is a line of the step,
// $ <item>: <command>, for a log read later to say whose command it was.
func (log *Log) Command(label, item, text string) func() {
	if !log.on("info") {
		return func() {}
	}
	if !log.tree {
		if item != "" {
			text = item + ": " + text
		}
		phase, name := cutLabel(label)
		log.Info(log.columns(phase, name, "$ "+text))
		return func() {}
	}
	hook := &hook{text: text, start: log.now()}
	// A command can also ask on /dev/tty, as sudo does, where the log sees nothing: its step fails on a line of its own.
	log.hook, log.typed = hook, true
	now := time.Now()
	log.living(func(live *liveLine) { live.call, live.callSince = "↳ "+text, now })
	return func() {
		took := log.now().Sub(hook.start)
		log.hook = nil
		log.living(func(live *liveLine) { live.call = "" })
		if hook.wrote {
			log.Resume()
			return
		}
		log.tell(log.process(hook.text, duration(took), timeColor(took)))
	}
}

// wrote takes the first write of the hook command: its line prints, and the live line leaves the screen until it ends.
// What a user types takes rows the log cannot count, so a failure of the step gets a line of its own.
func (log *Log) wrote() {
	hook := log.hook
	if hook == nil || hook.wrote {
		return
	}
	hook.wrote, log.typed = true, true
	log.Pause()
	log.tell(log.process(hook.text, "", ""))
}

// stall is how long a line with no newline waits in the tree before it prints: a prompt waits for the user.
const stall = 250 * time.Millisecond

// nested is the writer of Nest. It holds a line until its newline, so a line written in parts prints once. In the tree
// a part that stalls prints anyway, as a prompt the user must see before answering; one with a carriage return is
// progress that redraws, so it waits for its newline. last is the time of the last write.
type nested struct {
	log   *Log
	label string
	mu    sync.Mutex
	part  []byte
	last  time.Time
	timer *time.Timer
}

func (nested *nested) Write(data []byte) (int, error) {
	nested.mu.Lock()
	defer nested.mu.Unlock()
	// A write of blank lines prints nothing, so it leaves the live line and the time of the command as they are.
	if nested.log.tree && len(bytes.TrimSpace(data)) > 0 {
		nested.log.wrote()
	}
	nested.part = append(nested.part, data...)
	for {
		newline := bytes.IndexByte(nested.part, '\n')
		if newline < 0 {
			break
		}
		nested.line(string(nested.part[:newline]))
		nested.part = nested.part[newline+1:]
	}
	if nested.timer != nil {
		nested.timer.Stop()
	}
	nested.last = time.Now()
	if nested.log.tree && len(nested.part) > 0 && bytes.IndexByte(nested.part, '\r') < 0 {
		nested.timer = time.AfterFunc(stall, nested.stalled)
	}
	return len(data), nil
}

// stalled prints the part that waits for its newline, unless a write came since: the timer of an older write that
// fired as a new one came finds it fresh.
func (nested *nested) stalled() {
	nested.mu.Lock()
	defer nested.mu.Unlock()
	if time.Since(nested.last) < stall || len(nested.part) == 0 {
		return
	}
	nested.line(string(nested.part))
	nested.part = nil
}

func (nested *nested) flush() {
	nested.mu.Lock()
	defer nested.mu.Unlock()
	if nested.timer != nil {
		nested.timer.Stop()
		nested.timer = nil
	}
	if len(nested.part) > 0 {
		nested.line(string(nested.part))
		nested.part = nil
	}
}

// line prints one line of the tool. A carriage return redraws a line on a terminal: only its last text stays. The
// spaces at the end go, those at the start stay: they can be the indentation the tool means.
func (nested *nested) line(text string) {
	log := nested.log
	text = strings.TrimRight(text, "\r")
	if carriage := strings.LastIndexByte(text, '\r'); carriage >= 0 {
		text = text[carriage+1:]
	}
	text = strings.TrimRight(text, " \t")
	if !log.tree {
		phase, name := cutLabel(nested.label)
		log.Info(strings.TrimRight(log.columns(phase, name, text), " "))
		return
	}
	// Gray, so the lines of bay stand out from what the tool says. A blank line of the tool takes no line of the tree.
	if strings.TrimSpace(text) == "" {
		return
	}
	log.tell(deeper + log.paint(log.out, green, "·", " ") + log.paint(log.out, gray, text, ""))
}
