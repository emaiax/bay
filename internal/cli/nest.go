package cli

import (
	"bytes"
	"io"
	"strings"
	"sync"
	"time"
)

// Nest gives where a tool that the step label runs writes: a line of process output per line in the tree, a line of the
// step elsewhere. done prints a last line with no newline. It is nil under --quiet, for the tool to write as is.
func (l *Log) Nest(label string) (io.Writer, func()) {
	if !l.on("info") {
		return nil, func() {}
	}
	w := &nested{log: l, label: label}
	return w, w.flush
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
func (l *Log) Command(label, item, text string) func() {
	if !l.on("info") {
		return func() {}
	}
	if !l.tree {
		if item != "" {
			text = item + ": " + text
		}
		phase, name := cutLabel(label)
		l.Info(l.columns(phase, name, "$ "+text))
		return func() {}
	}
	h := &hook{text: text, start: l.now()}
	// A command can also ask on /dev/tty, as sudo does, where the log sees nothing: its step fails on a line of its own.
	l.hook, l.typed = h, true
	now := time.Now()
	l.living(func(lv *liveLine) { lv.call, lv.callSince = "↳ "+text, now })
	return func() {
		took := l.now().Sub(h.start)
		l.hook = nil
		l.living(func(lv *liveLine) { lv.call = "" })
		if h.wrote {
			l.Resume()
			return
		}
		l.tell(l.process(h.text, duration(took), timeColor(took)))
	}
}

// wrote takes the first write of the hook command: its line prints, and the live line leaves the screen until it ends.
// What a user types takes rows the log cannot count, so a failure of the step gets a line of its own.
func (l *Log) wrote() {
	h := l.hook
	if h == nil || h.wrote {
		return
	}
	h.wrote, l.typed = true, true
	l.Pause()
	l.tell(l.process(h.text, "", ""))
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

func (w *nested) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	// A write of blank lines prints nothing, so it leaves the live line and the time of the command as they are.
	if w.log.tree && len(bytes.TrimSpace(p)) > 0 {
		w.log.wrote()
	}
	w.part = append(w.part, p...)
	for {
		i := bytes.IndexByte(w.part, '\n')
		if i < 0 {
			break
		}
		w.line(string(w.part[:i]))
		w.part = w.part[i+1:]
	}
	if w.timer != nil {
		w.timer.Stop()
	}
	w.last = time.Now()
	if w.log.tree && len(w.part) > 0 && bytes.IndexByte(w.part, '\r') < 0 {
		w.timer = time.AfterFunc(stall, w.stalled)
	}
	return len(p), nil
}

// stalled prints the part that waits for its newline, unless a write came since: the timer of an older write that
// fired as a new one came finds it fresh.
func (w *nested) stalled() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if time.Since(w.last) < stall || len(w.part) == 0 {
		return
	}
	w.line(string(w.part))
	w.part = nil
}

func (w *nested) flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timer != nil {
		w.timer.Stop()
		w.timer = nil
	}
	if len(w.part) > 0 {
		w.line(string(w.part))
		w.part = nil
	}
}

// line prints one line of the tool. A carriage return redraws a line on a terminal: only its last text stays. The
// spaces at the end go, those at the start stay: they can be the indentation the tool means.
func (w *nested) line(text string) {
	l := w.log
	text = strings.TrimRight(text, "\r")
	if i := strings.LastIndexByte(text, '\r'); i >= 0 {
		text = text[i+1:]
	}
	text = strings.TrimRight(text, " \t")
	if !l.tree {
		phase, name := cutLabel(w.label)
		l.Info(strings.TrimRight(l.columns(phase, name, text), " "))
		return
	}
	// Gray, so the lines of bay stand out from what the tool says. A blank line of the tool takes no line of the tree.
	if strings.TrimSpace(text) == "" {
		return
	}
	l.tell(deeper + l.paint(l.out, green, "·", " ") + l.paint(l.out, gray, text, ""))
}
