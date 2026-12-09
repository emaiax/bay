package cli

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// liveLine is the line under the tree that shows the step that runs and the engine call it waits on, with a spinner
// and the time, redrawn in place on a terminal. Every line the log writes takes mu and clears it first, so it never
// mixes with them; the next tick draws it again under them.
type liveLine struct {
	mu sync.Mutex
	// label is the step that runs, since when, and open says it printed its line already.
	label string
	since time.Time
	open  bool
	// call is the engine call that runs, as ↳ docker volume copy a to b, and since when.
	call      string
	callSince time.Time
	// paused counts what draws on the screen itself: a Compose call or a question.
	paused int
	shown  bool
	frame  int
	stop   chan struct{}
}

// printed marks the action of label as one whose line is in the tree.
func (l *Log) printed(label string) {
	if i := slices.IndexFunc(l.steps, func(r running) bool { return r.label == label }); i >= 0 {
		l.steps[i].printed, l.steps[i].buried = true, false
		for j := range i {
			l.steps[j].buried = true
		}
	}
	l.living(func(lv *liveLine) { lv.open = lv.open || lv.label == label })
}

// waitBefore is how long a step runs before its live line shows, so a quick one does not flicker.
const waitBefore = 300 * time.Millisecond

// animated says the log draws the live line: out is a terminal it can draw on, at info.
func (l *Log) animated() bool { return l.live && l.on("info") && isTerminal(l.out) }

// living changes the state of the live line under its lock.
func (l *Log) living(change func(lv *liveLine)) {
	l.lv.mu.Lock()
	change(&l.lv)
	l.lv.mu.Unlock()
}

// startLive starts the ticker of the live line, once.
func (l *Log) startLive() {
	if !l.animated() {
		return
	}
	l.living(func(lv *liveLine) {
		if lv.stop != nil {
			return
		}
		lv.stop = make(chan struct{})
		go l.tick(lv.stop)
	})
}

// stopLive stops the ticker and takes the line off the screen, before the output that follows the steps.
func (l *Log) stopLive() {
	l.living(func(lv *liveLine) {
		if lv.stop != nil {
			close(lv.stop)
			lv.stop = nil
		}
		l.clearLive()
	})
}

func (l *Log) tick(stop chan struct{}) {
	ticker := time.NewTicker(120 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			l.living(func(lv *liveLine) {
				// stopLive took the line off already: this tick comes after it.
				if lv.stop != stop {
					return
				}
				lv.frame++
				l.drawLive()
			})
		}
	}
}

// Pause and Resume take the live line off the screen while something else draws there, as a question does.
func (l *Log) Pause() {
	l.living(func(lv *liveLine) {
		lv.paused++
		l.clearLive()
	})
}

func (l *Log) Resume() { l.living(func(lv *liveLine) { lv.paused = max(0, lv.paused-1) }) }

// drawLive puts the live line on the screen: under the line of the step once it has one, else as the step itself.
// The lock is held.
func (l *Log) drawLive() {
	lv := &l.lv
	now := time.Now()
	// Paused, the screen belongs to what paused it, as the line of a Compose call: Pause cleared this one already.
	if lv.paused > 0 {
		return
	}
	if lv.label == "" || now.Sub(lv.since) < waitBefore {
		l.clearLive()
		return
	}
	lead, text, since := "  ", lv.label, lv.since
	if lv.open {
		lead = "    "
	}
	if lv.call != "" {
		// Under the line of the step, the call alone says what it waits on.
		if lv.open {
			text = ""
		}
		text = strings.TrimSpace(text + "  " + lv.call)
		since = lv.callSince
	}
	text += "  " + duration(now.Sub(since))
	_, width := l.size()
	if runes := []rune(lead + "⠋ " + text); len(runes) > width {
		text = string([]rune(text)[:max(0, width-len([]rune(lead))-3)]) + "…"
	}
	fmt.Fprint(l.out, "\r\x1b[K"+lead+l.paint(l.out, yellow, spinner[lv.frame%len(spinner)], " ")+ //nolint:errcheck // as println
		l.paint(l.out, gray, text, ""))
	lv.shown = true
}

// clearLive takes the live line off the screen. The lock is held.
func (l *Log) clearLive() {
	if l.lv.shown {
		fmt.Fprint(l.out, "\r\x1b[K") //nolint:errcheck // as println
		l.lv.shown = false
	}
}
