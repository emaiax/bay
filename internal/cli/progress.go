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

// gutter starts each line a tool printed inside a step, so it reads as part of the step.
const gutter = "    │ "

// exitedZero is the error of up --wait for a job that ended well.
var exitedZero = regexp.MustCompile(`^container \S+ exited \(0\)$`)

// spinner is the frames of the line that shows a Compose call while it runs.
var spinner = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// composeRun is one Compose call that changes state: its resources in the order Compose first named them.
type composeRun struct {
	log     *Log
	project string
	mu      sync.Mutex
	items   []*resource
	start   time.Time
	frame   int
	// shown says the live line is on the screen, for the next line to take its place.
	shown bool
	stop  chan struct{}
	ended chan struct{}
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
	c := &composeRun{log: l, project: project, start: l.now()}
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
		c.clear()
		c.message(e)
		c.draw()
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
	l.tell(l.paint(l.out, gray, gutter, "") + text)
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
	if !l.tree {
		return
	}
	if len(c.items) > 0 {
		l.composed = l.open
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
		took := ""
		if d := r.last.Sub(r.first); d >= 100*time.Millisecond {
			took = "  " + duration(d)
		}
		line := fmt.Sprintf("%-*s  ", width, r.name) + l.paint(l.out, color, r.state(), "") + l.paint(l.out, gray, took, "")
		l.tell(l.paint(l.out, gray, gutter, "") + l.paint(l.out, color, mark, " ") + line)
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
	if !l.live || len(c.items) == 0 {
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
	text := fmt.Sprintf("%d of %d done", done, len(c.items))
	if len(running) > 0 {
		text += ", " + strings.ToLower(c.items[slices.IndexFunc(c.items, func(r *resource) bool {
			return r.status == "Working"
		})].text) + ": " + fold(running)
	}
	text += "  " + duration(l.now().Sub(c.start))
	_, width := l.size()
	if runes := []rune(gutter + "⠋ " + text); len(runes) > width {
		text = string([]rune(text)[:max(0, width-len([]rune(gutter))-3)]) + "…"
	}
	fmt.Fprint(l.out, "\r\x1b[K"+l.paint(l.out, gray, gutter, "")+ //nolint:errcheck // as println
		l.paint(l.out, yellow, spinner[c.frame%len(spinner)], " ")+l.paint(l.out, gray, text, ""))
	c.shown = true
}

// clear takes the live line off the screen, for a line to print in its place.
func (c *composeRun) clear() {
	if c.shown {
		fmt.Fprint(c.log.out, "\r\x1b[K") //nolint:errcheck // as println
		c.shown = false
	}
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
