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
func (log *Log) printed(label string) {
	if index := slices.IndexFunc(log.steps, func(running running) bool { return running.label == label }); index >= 0 {
		log.steps[index].printed, log.steps[index].buried = true, false
		for j := range index {
			log.steps[j].buried = true
		}
	}
	log.living(func(live *liveLine) { live.open = live.open || live.label == label })
}

// waitBefore is how long a step runs before its live line shows, so a quick one does not flicker.
const waitBefore = 300 * time.Millisecond

// animated says the log draws the live line: out is a terminal it can draw on, at info.
func (log *Log) animated() bool { return log.live && log.on("info") && isTerminal(log.out) }

// living changes the state of the live line under its lock.
func (log *Log) living(change func(live *liveLine)) {
	log.lv.mu.Lock()
	change(&log.lv)
	log.lv.mu.Unlock()
}

// startLive starts the ticker of the live line, once.
func (log *Log) startLive() {
	if !log.animated() {
		return
	}
	log.living(func(live *liveLine) {
		if live.stop != nil {
			return
		}
		live.stop = make(chan struct{})
		go log.tick(live.stop)
	})
}

// stopLive stops the ticker and takes the line off the screen, before the output that follows the steps.
func (log *Log) stopLive() {
	log.living(func(live *liveLine) {
		if live.stop != nil {
			close(live.stop)
			live.stop = nil
		}
		log.clearLive()
	})
}

func (log *Log) tick(stop chan struct{}) {
	every(stop, func() {
		log.living(func(live *liveLine) {
			// stopLive took the line off already: this tick comes after it.
			if live.stop != stop {
				return
			}
			live.frame++
			log.drawLive()
		})
	})
}

// every runs redraw at each frame of a spinner until stop closes: the live line and the Compose progress both use it
func every(stop <-chan struct{}, redraw func()) {
	ticker := time.NewTicker(120 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			redraw()
		}
	}
}

// Pause and Resume take the live line off the screen while something else draws there, as a question does.
func (log *Log) Pause() {
	log.living(func(live *liveLine) {
		live.paused++
		log.clearLive()
	})
}

func (log *Log) Resume() { log.living(func(live *liveLine) { live.paused = max(0, live.paused-1) }) }

// drawLive puts the live line on the screen: under the line of the step once it has one, else as the step itself.
// The lock is held.
func (log *Log) drawLive() {
	live := &log.lv
	now := log.now()
	// Paused, the screen belongs to what paused it, as the line of a Compose call: Pause cleared this one already.
	if live.paused > 0 {
		return
	}
	if live.label == "" || now.Sub(live.since) < waitBefore {
		log.clearLive()
		return
	}
	lead, text, since := "  ", live.label, live.since
	if live.open {
		lead = "    "
	}
	if live.call != "" {
		// Under the line of the step, the call alone says what it waits on.
		if live.open {
			text = ""
		}
		text = strings.TrimSpace(text + "  " + live.call)
		since = live.callSince
	}
	text += "  " + duration(now.Sub(since))
	_, width := log.size()
	if runes := []rune(lead + "⠋ " + text); len(runes) > width {
		text = string([]rune(text)[:max(0, width-len([]rune(lead))-3)]) + "…"
	}
	fmt.Fprint(log.out, "\r\x1b[K"+lead+log.paint(log.out, yellow, spinner[live.frame%len(spinner)], " ")+ //nolint:errcheck // as println
		log.paint(log.out, gray, text, ""))
	live.shown = true
}

// clearLive takes the live line off the screen. The lock is held.
func (log *Log) clearLive() {
	if log.lv.shown {
		fmt.Fprint(log.out, "\r\x1b[K") //nolint:errcheck // as println
		log.lv.shown = false
	}
}
