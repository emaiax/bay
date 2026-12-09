package cli

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"

	"github.com/emaiax/bay/internal/workflow/run"
)

type running struct {
	label string
	// since is when it began, and printed says its line is in the tree, for the live line to come back to it. buried
	// says an action inside it printed since, so its line is no longer the last one.
	since           time.Time
	printed, buried bool
	// nested says an action ran inside it, which has the time already.
	nested bool
}

type phaseTime struct {
	phase string
	took  time.Duration
}

// nameWidth fits the longest step and engine call, network disconnect.
const nameWidth = 18

// Step prints one line of a step under its label, such as network create. A message that starts with "skip: " is a
// step with nothing to do: gray, and marked · in the tree. One that starts with "idle: " is a step with nothing to do
// that the tree shows only under --verbose, as a hook the config does not have; elsewhere it prints as "skip: ".
//
// The engine calls of the step so far go under the line, in the tree as off a terminal, where they come before it: a
// step logs what it did once it did it, as copy volumes logs each volume after its copy.
func (log *Log) Step(label, message string) {
	log.step(label, message)
	log.under(label)
}

// under prints the engine calls so far under the last line of the step, in the tree.
func (log *Log) under(label string) {
	if log.tree && log.open == label {
		log.flush()
	}
}

func (log *Log) step(label, message string) {
	if !log.on("info") {
		return
	}
	if reason, ok := strings.CutPrefix(message, "idle: "); ok {
		if log.tree && !log.on("debug") {
			log.hidden = label
			return
		}
		message = "skip: " + reason
	}
	phase, name := cutLabel(label)
	if !log.tree {
		// The engine calls so far came before this line.
		log.flush()
		log.Info(log.columns(phase, name, message))
		log.label = label
		return
	}
	text := log.summary(message)
	after, skipped := strings.CutPrefix(message, "skip: ")
	if skipped {
		text = log.paint(log.out, gray, run.Plain(after), "")
	}
	if label == log.open {
		if log.bare == label {
			log.bare = ""
			if !skipped && log.fill(name, text) {
				return
			}
		}
		// A line after the first of a step is an item of it, as a reconnect after the summary of Compose.
		if skipped {
			message = after
		}
		log.tell(log.item(message))
		return
	}
	mark := log.paint(log.out, green, "✓", "")
	if skipped {
		mark = log.paint(log.out, gray, "·", "")
	}
	log.heading(phase)
	log.label, log.open, log.rows, log.typed, log.bare = label, label, 0, false, ""
	log.printed(label)
	if text == "" {
		log.tell("  " + mark + " " + log.paint(log.out, bold, name, ""))
		return
	}
	log.tell("  " + mark + " " + log.paint(log.out, bold, pad(name), "") + text)
}

// List prints a step that acted on several items: the summary, then one line per item. The tree puts them under the
// step without prefix; off a terminal each line has the full name, so grep keeps whole events. An empty summary
// leaves the line of the step bare in the tree, and prints no line of its own elsewhere.
//
// A summary that starts with "quiet: " is a step the tree shows only under --verbose, with its items: one that ran and
// found the common case. Off a terminal it prints its line alone, as any summary.
func (log *Log) List(label, summary, prefix string, items []string) {
	if !log.on("info") {
		return
	}
	if rest, quiet := strings.CutPrefix(summary, "quiet: "); quiet {
		switch {
		case log.tree && !log.on("debug"):
			log.hidden = label
			return
		case !log.tree:
			log.step(label, rest)
			return
		}
		summary = rest
	}
	if summary != "" || log.tree {
		log.step(label, summary)
	} else {
		log.flush()
		log.label = label
	}
	phase, name := cutLabel(label)
	for _, item := range items {
		if !log.tree {
			log.Info(log.columns(phase, name, item))
			continue
		}
		log.tell(log.item(strings.TrimPrefix(item, prefix)))
	}
	log.under(label)
}

// Begin and End mark the action that runs, as pipeline.Watcher, so the engine calls go under it and its phase gets
// its time. A failed action is marked ✗.
func (log *Log) Begin(label string) {
	if count := len(log.steps); count > 0 {
		log.steps[count-1].nested = true
		// The calls so far are of the action that runs this one.
		log.own(log.steps[count-1].label, nil)
	}
	log.flush()
	log.open = ""
	now := time.Now()
	log.steps = append(log.steps, running{label: label, since: now})
	log.living(func(live *liveLine) { live.label, live.since, live.open, live.call = label, now, false, "" })
	log.startLive()
}

func (log *Log) End(label string, took time.Duration, err error) {
	var ended running
	if count := len(log.steps); count > 0 {
		ended, log.steps = log.steps[count-1], log.steps[:count-1]
	}
	log.calling, log.headed = nil, nil
	var outer running
	if count := len(log.steps); count > 0 {
		outer = log.steps[count-1]
	}
	log.living(func(live *liveLine) {
		live.label, live.since, live.open, live.call = outer.label, outer.since,
			outer.printed && !outer.buried, ""
	})
	phase, name := cutLabel(label)
	// A step the tree hides, with no engine call, adds no time: its phase may have no heading.
	hidden := log.hidden == label && len(log.calls) == 0 && err == nil
	log.hidden = ""
	if !ended.nested && !hidden {
		if index := slices.IndexFunc(log.took, func(took phaseTime) bool { return took.phase == phase }); index >= 0 {
			log.took[index].took += took
		} else {
			log.took = append(log.took, phaseTime{phase, took})
		}
	}
	if !log.on("info") {
		log.calls = nil
		return
	}
	if !log.tree {
		if len(log.calls) > 0 {
			log.label = label
		}
		log.flush()
		if err != nil {
			log.Info(log.columns(phase, name, "failed"))
			log.label = label
		}
		return
	}
	printed := log.open == label
	if err != nil && !printed && len(log.calls) == 0 && !log.shown && !log.typed && !log.acted {
		// A refusal before anything ran, as a branch docked already, prints no tree: the error says it all.
		return
	}
	log.own(label, err)
	log.flush()
	if printed && err != nil {
		log.fail(name)
	}
}

// own gives the action a line in the tree when it has none yet and failed or called the engine, for its calls to go
// under.
func (log *Log) own(label string, err error) {
	if !log.tree || !log.on("info") || log.open == label || err == nil && len(log.calls) == 0 {
		return
	}
	log.headline(label, err)
}

// headline prints the line of an action with no message: its mark and its name.
func (log *Log) headline(label string, err error) {
	phase, name := cutLabel(label)
	mark := log.paint(log.out, green, "✓", "")
	if err != nil {
		mark = log.paint(log.out, red, "✗", "")
	}
	log.heading(phase)
	log.label, log.open, log.rows, log.typed, log.bare = label, label, 0, false, ""
	if err == nil {
		log.bare = label
	}
	log.printed(label)
	log.tell("  " + mark + " " + log.paint(log.out, bold, name, ""))
}

// fail marks ✗ the first line of the step, printed ✓ before it failed, when that line is still on the screen. With
// --verbose or --debug the trace goes between the lines, uncounted, so the step gets a line of its own instead.
func (log *Log) fail(name string) {
	height, _ := log.size()
	if log.Prefix || log.on("debug") || log.typed || log.rows == 0 || log.rows >= height {
		log.tell("  " + log.paint(log.out, red, "✗", "") + " " + name)
		return
	}
	log.lv.mu.Lock()
	defer log.lv.mu.Unlock()
	log.clearLive()
	fmt.Fprintf(log.out, "\x1b[%dA\r  %s\x1b[%dB\r", log.rows, log.paint(log.out, red, "✗", ""), log.rows) //nolint:errcheck // as println
}

// fill writes the message of a step on its line, printed bare before Compose drew under it, when that line is still on
// the screen. It says false where fail would print a line of its own, for the message to go as an item.
func (log *Log) fill(name, text string) bool {
	height, width := log.size()
	line := "  " + log.paint(log.out, green, "✓", "") + " " + log.paint(log.out, bold, pad(name), "") + text
	// A line wider than the screen would wrap over the call under it: it goes as an item.
	if log.Prefix || log.on("debug") || log.typed || log.rows == 0 || log.rows >= height ||
		runewidth.StringWidth(ansi.ReplaceAllString(line, "")) >= width {
		return false
	}
	log.lv.mu.Lock()
	defer log.lv.mu.Unlock()
	log.clearLive()
	fmt.Fprintf(log.out, "\x1b[%dA\r%s\x1b[K\x1b[%dB\r", log.rows, line, log.rows) //nolint:errcheck // as println
	return true
}

// heading prints the phase of the tree when it changes.
func (log *Log) heading(phase string) {
	if phase != log.phase {
		log.phase = phase
		log.gap = true
		log.tell(log.paint(log.out, bold+phaseColor(phase), phase, ""))
	}
}

// columns is one line off a terminal: the seconds since the command started, the phase, the step and the message.
func (log *Log) columns(phase, name, message string) string {
	return fmt.Sprintf("%5.1fs  %-10s %s%s", log.now().Sub(log.start).Seconds(), phase, pad(name), message)
}

// item is a line of the tree under a step, after its first one: a green · and the text gray, at column 4.
func (log *Log) item(text string) string {
	return "    " + log.paint(log.out, green, "·", " ") + log.paint(log.out, gray, run.Plain(text), "")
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

// duration is a time as a person reads it: 120ms under a second, 1.4s under a minute, 2m18s above.
func duration(duration time.Duration) string {
	if duration < time.Second {
		return fmt.Sprintf("%dms", duration.Milliseconds())
	}
	if duration.Round(100*time.Millisecond) < time.Minute {
		return fmt.Sprintf("%.1fs", duration.Seconds())
	}
	seconds := int(duration.Round(time.Second).Seconds())
	return fmt.Sprintf("%dm%02ds", seconds/60, seconds%60)
}
