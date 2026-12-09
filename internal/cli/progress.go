package cli

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/emaiax/bay/internal/engine"
)

// gutter starts each line a tool printed inside a step, so it reads as part of the step. deep is the gutter of the
// output of a Compose call, under the line of the call.
const (
	gutter = "    │ "
	deep   = "      │ "
)

// exitedZero is the error of up --wait for a job that ended well.
var exitedZero = regexp.MustCompile(`^container \S+ exited \(0\)$`)

// spinner is the frames of the line that shows a Compose call while it runs.
var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// composeRun is one Compose call that changes state: its resources in the order Compose first named them.
type composeRun struct {
	log     *Log
	project string
	// call is the engine call that runs Compose, as docker compose up orbit, which heads its output once it ends.
	call *call
	mu   sync.Mutex
	// messages are the lines of Compose that name no resource, kept for the tree to print under the call.
	messages []engine.ComposeLine
	items    []*resource
	start    time.Time
	frame    int
	stop     chan struct{}
	ended    chan struct{}
}

// resource is a container, volume, network or image of a Compose call, with its last state.
type resource struct {
	id, name, status, text, details string
	first, last                     time.Time
}

// Progress takes the events of a Compose call that changes state, nil under --quiet. docs/spec/runtime.md says how
// they print, in the tree and off a terminal.
func (l *Log) Progress(project string) (func(engine.ComposeLine), func()) {
	if !l.on("info") {
		return nil, func() {}
	}
	if !l.tree {
		l.flush()
	} else if n := len(l.steps); n > 0 && l.open != l.steps[n-1].label {
		l.headline(l.steps[n-1].label, nil)
	}
	if l.tree {
		// The engine calls of the step so far came before Compose.
		l.flush()
	}
	c := &composeRun{log: l, project: project, start: l.now(), call: l.calling}
	// The line of the step waits: this call draws its own.
	l.Pause()
	if l.live {
		c.stop, c.ended = make(chan struct{}), make(chan struct{})
		go c.tick()
	}
	return c.event, c.done
}

// tick redraws the live line, so the spinner and the time move while Compose waits on a healthcheck.
func (c *composeRun) tick() {
	defer close(c.ended)
	ticker := time.NewTicker(120 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-c.stop:
			return
		case <-ticker.C:
			c.mu.Lock()
			c.frame++
			c.draw()
			c.mu.Unlock()
		}
	}
}

func (c *composeRun) event(e engine.ComposeLine) {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := c.log
	if e.ID == "" {
		if l.tree {
			// A job that exited 0 ends its resource: up --wait left it waiting.
			if name, ok := c.job(e.Message); ok {
				r := c.items[slices.IndexFunc(c.items, func(r *resource) bool { return r.id == "Container "+name })]
				r.status, r.text = "Done", "Exited"
				return
			}
			c.messages = append(c.messages, e)
			return
		}
		c.message(e)
		return
	}
	now := l.now()
	id := e.ID
	if e.Parent != "" {
		id = e.Parent
	}
	i := slices.IndexFunc(c.items, func(r *resource) bool { return r.id == id })
	if i < 0 {
		c.items = append(c.items, &resource{id: id, name: c.name(id), first: now})
		i = len(c.items) - 1
	}
	r := c.items[i]
	r.last = now
	// A layer of an image keeps its image running; only the image says when it is done.
	if e.Parent != "" && r.status == "" {
		r.status, r.text = "Working", "Pulling"
	}
	if e.Parent == "" {
		r.status, r.text, r.details = e.Status, e.Text, e.Details
		if !l.tree && e.Status != "Working" {
			l.Info(l.columns("compose", r.name, r.state()))
		}
	}
	c.draw()
}

// message prints a line of Compose that names no resource: under the step in the tree, a line of its own elsewhere.
func (c *composeRun) message(e engine.ComposeLine) {
	l := c.log
	if !l.tree {
		l.Info(l.columns("compose", "", e.Message))
		return
	}
	g := c.gutter()
	text := e.Message
	switch e.Level {
	case "warning", "warn":
		text = l.paint(l.out, yellow, "! ", text)
	case "error":
		// up --wait fails on any container that exited 0, and ComposeUp takes each one as a job and goes on without
		// it: no failure to mark.
		if exitedZero.MatchString(text) {
			text = l.paint(l.out, gray, "· "+text, "")
			break
		}
		text = l.paint(l.out, red, "! ", text)
	}
	l.tell(l.paint(l.out, gray, g, "") + text)
}

// job gives the container of a message of a job that exited 0, when Compose named it before.
func (c *composeRun) job(message string) (string, bool) {
	if !exitedZero.MatchString(message) {
		return "", false
	}
	name := strings.Fields(message)[1]
	return name, slices.ContainsFunc(c.items, func(r *resource) bool { return r.id == "Container "+name })
}

// gutter is the gutter of the output of the call: deeper when the line of the call heads it.
func (c *composeRun) gutter() string {
	if c.call != nil {
		return deep
	}
	return gutter
}

// done ends the call: the live line goes, and in the tree each resource prints with its last state and its time.
func (c *composeRun) done() {
	if c.stop != nil {
		close(c.stop)
		<-c.ended
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.clear()
	l := c.log
	defer l.Resume()
	if !l.tree {
		return
	}
	g := c.gutter()
	if c.call != nil {
		// The line of the call heads its output, with its time: the engine reports the same call next, which it drops.
		l.tell(l.paint(l.out, gray, "    ↳ "+c.call.tool+" "+c.call.kind+" "+c.call.subject+"  ", "") +
			l.paint(l.out, timeColor(l.now().Sub(c.start)), duration(l.now().Sub(c.start)), ""))
		l.headed = c.call
	}
	for _, e := range c.messages {
		c.message(e)
	}
	if len(c.items) > 0 || len(c.messages) > 0 {
		l.composed, l.composedGutter = l.open, g
	}
	width := 0
	for _, r := range c.items {
		width = max(width, len([]rune(r.name)))
	}
	for _, r := range c.items {
		mark, color := "✔", green
		switch r.status {
		case "Error":
			mark, color = "✘", red
		case "Warning":
			mark, color = "!", yellow
		case "Working":
			mark, color = "·", yellow
		}
		spent := ""
		if d := r.last.Sub(r.first); d >= 100*time.Millisecond {
			spent = "  " + duration(d)
		}
		line := fmt.Sprintf("%-*s  ", width, r.name) + l.paint(l.out, color, r.state(), "") + l.paint(l.out, gray, spent, "")
		l.tell(l.paint(l.out, gray, g, "") + l.paint(l.out, color, mark, " ") + line)
	}
}

// state is the last text of a resource, and for an error or a warning the details where Compose says why.
func (r *resource) state() string {
	if (r.status == "Error" || r.status == "Warning") && r.details != "" {
		return r.text + ": " + r.details
	}
	return r.text
}

// draw puts the live line under the step: a spinner, how many resources are done, the ones that still run, and the
// time since the call started.
func (c *composeRun) draw() {
	l := c.log
	if !l.live || len(c.items) == 0 && len(c.messages) == 0 {
		return
	}
	var running []string
	done := 0
	for _, r := range c.items {
		if r.status == "Working" {
			running = append(running, r.name)
		} else {
			done++
		}
	}
	var parts []string
	// The tree prints warnings and errors once the call ends: the last one shows now.
	for _, e := range slices.Backward(c.messages) {
		if (e.Level == "warning" || e.Level == "warn" || e.Level == "error") && !exitedZero.MatchString(e.Message) {
			parts = append(parts, "! "+e.Message)
			break
		}
	}
	if len(c.items) > 0 {
		parts = append(parts, fmt.Sprintf("%d of %d done", done, len(c.items)))
	}
	text := strings.Join(parts, ", ")
	if len(running) > 0 {
		text += ", " + strings.ToLower(c.items[slices.IndexFunc(c.items, func(r *resource) bool {
			return r.status == "Working"
		})].text) + ": " + fold(running)
	}
	text += "  " + duration(l.now().Sub(c.start))
	// The call that runs leads the line, as its line leads the output once it ends.
	lead := gutter
	if c.call != nil {
		lead = "    "
		text = "↳ " + c.call.tool + " " + c.call.kind + " " + c.call.subject + ": " + text
	}
	_, width := l.size()
	if runes := []rune(lead + "⠋ " + text); len(runes) > width {
		text = string([]rune(text)[:max(0, width-len([]rune(lead))-3)]) + "…"
	}
	// The line of the step is paused: this one takes its place on the screen, which every line of the log clears.
	l.lv.mu.Lock()
	defer l.lv.mu.Unlock()
	fmt.Fprint(l.out, "\r\x1b[K"+l.paint(l.out, gray, lead, "")+ //nolint:errcheck // as println
		l.paint(l.out, yellow, spinner[c.frame%len(spinner)], " ")+l.paint(l.out, gray, text, ""))
	l.lv.shown = true
}

// clear takes the live line off the screen, for a line to print in its place.
func (c *composeRun) clear() {
	c.log.living(func(*liveLine) { c.log.clearLive() })
}

// name is a resource as a person reads it: the service of a container, without the project and the first replica,
// and the kind and the name of anything else, without the project.
func (c *composeRun) name(id string) string {
	kind, name, ok := strings.Cut(id, " ")
	if !ok {
		return id
	}
	if kind == "Container" {
		name = strings.TrimSuffix(strings.TrimPrefix(name, c.project+"-"), "-1")
		return name
	}
	return strings.ToLower(kind) + " " + strings.TrimPrefix(name, c.project+"_")
}

// fold is the resources the live line names: one, the one and ×N when they are all the same, or the first three and
// how many more.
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
