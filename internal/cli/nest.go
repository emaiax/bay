package cli

import (
	"bytes"
	"io"
	"strings"
)

// Nest gives where a tool that the step label runs writes, such as a before or after command: in the tree each line
// goes under the step after the gutter, and elsewhere each line is a line of the step. done prints a last line with no
// newline. It is nil under --quiet, for the tool to write to the output of bay as is.
func (l *Log) Nest(label string) (io.Writer, func()) {
	if !l.on("info") {
		return nil, func() {}
	}
	w := &nested{log: l, label: label}
	return w, w.flush
}

// nested is the writer of Nest. It holds a line until its newline, so a line written in parts prints once.
type nested struct {
	log   *Log
	label string
	part  []byte
}

func (w *nested) Write(p []byte) (int, error) {
	w.part = append(w.part, p...)
	for {
		i := bytes.IndexByte(w.part, '\n')
		if i < 0 {
			return len(p), nil
		}
		w.line(string(w.part[:i]))
		w.part = w.part[i+1:]
	}
}

func (w *nested) flush() {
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
	// Dim, so the lines of bay stand out from what the tool says. A blank line keeps only the gutter.
	l.tell(l.paint(l.out, gray, strings.TrimRight(gutter+text, " "), ""))
}
