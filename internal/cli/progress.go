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

// under starts each line a tool printed inside a step: column 4 under the step, column 6 under the line of its call.
const (
	under  = "    "
	deeper = "      "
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
func (log *Log) Progress(project string) (func(engine.ComposeLine), func()) {
	if !log.on("info") {
		return nil, func() {}
	}
	if !log.tree {
		log.flush()
	} else if count := len(log.steps); count > 0 && log.open != log.steps[count-1].label {
		log.headline(log.steps[count-1].label, nil)
	}
	if log.tree {
		// The engine calls of the step so far came before Compose.
		log.flush()
	}
	run := &composeRun{log: log, project: project, start: log.now(), call: log.calling}
	// The line of the step waits: this call draws its own.
	log.Pause()
	if log.live {
		run.stop, run.ended = make(chan struct{}), make(chan struct{})
		go run.tick()
	}
	return run.event, run.done
}

// tick redraws the live line, so the spinner and the time move while Compose waits on a healthcheck.
func (run *composeRun) tick() {
	defer close(run.ended)
	every(run.stop, func() {
		run.mu.Lock()
		run.frame++
		run.draw()
		run.mu.Unlock()
	})
}

func (run *composeRun) event(line engine.ComposeLine) {
	run.mu.Lock()
	defer run.mu.Unlock()
	log := run.log
	if line.ID == "" {
		if log.tree {
			// A job that exited 0 ends its resource: up --wait left it waiting.
			if name, ok := run.job(line.Message); ok {
				resource := run.items[slices.IndexFunc(run.items, func(item *resource) bool { return item.id == "Container "+name })]
				resource.status, resource.text = "Done", "Exited"
				return
			}
			run.messages = append(run.messages, line)
			return
		}
		run.message(line)
		return
	}
	now := log.now()
	resourceID := line.ID
	if line.Parent != "" {
		resourceID = line.Parent
	}
	index := slices.IndexFunc(run.items, func(resource *resource) bool { return resource.id == resourceID })
	if index < 0 {
		run.items = append(run.items, &resource{id: resourceID, name: run.name(resourceID), first: now})
		index = len(run.items) - 1
	}
	resource := run.items[index]
	resource.last = now
	// A layer of an image keeps its image running; only the image says when it is done.
	if line.Parent != "" && resource.status == "" {
		resource.status, resource.text = "Working", "Pulling"
	}
	if line.Parent == "" {
		resource.status, resource.text, resource.details = line.Status, line.Text, line.Details
		if !log.tree && line.Status != "Working" {
			log.Info(log.columns("compose", resource.name, resource.state()))
		}
	}
	run.draw()
}

// message prints a line of Compose that names no resource: under the step in the tree, a line of its own elsewhere.
func (run *composeRun) message(line engine.ComposeLine) {
	log := run.log
	if !log.tree {
		log.Info(log.columns("compose", "", line.Message))
		return
	}
	mark, color := "·", green
	switch line.Level {
	case "warning", "warn":
		mark, color = "!", yellow
	case "error":
		// up --wait fails on any container that exited 0, and ComposeUp takes each one as a job and goes on without
		// it: no failure to mark.
		if !exitedZero.MatchString(line.Message) {
			mark, color = "!", red
		}
	}
	log.tell(run.indent() + log.paint(log.out, color, mark, " ") + log.paint(log.out, gray, line.Message, ""))
}

// job gives the container of a message of a job that exited 0, when Compose named it before.
func (run *composeRun) job(message string) (string, bool) {
	if !exitedZero.MatchString(message) {
		return "", false
	}
	name := strings.Fields(message)[1]
	return name, slices.ContainsFunc(run.items, func(resource *resource) bool { return resource.id == "Container "+name })
}

// indent is where the output of the call starts: deeper when the line of the call heads it.
func (run *composeRun) indent() string {
	if run.call != nil {
		return deeper
	}
	return under
}

// done ends the call: the live line goes, and in the tree each resource prints with its last state and its time.
func (run *composeRun) done() {
	if run.stop != nil {
		close(run.stop)
		<-run.ended
	}
	run.mu.Lock()
	defer run.mu.Unlock()
	run.clear()
	log := run.log
	defer log.Resume()
	if !log.tree {
		return
	}
	if run.call != nil {
		// The line of the call heads its output, with its time: the engine reports the same call next, which it drops.
		took := log.now().Sub(run.start)
		log.tell(log.process(command(run.call.tool, run.call.kind, run.call.subject), duration(took), timeColor(took)))
		log.headed = run.call
	}
	for _, line := range run.messages {
		run.message(line)
	}
	width := 0
	for _, resource := range run.items {
		width = max(width, len([]rune(resource.name)))
	}
	for _, resource := range run.items {
		spent := ""
		if elapsed := resource.last.Sub(resource.first); elapsed >= 100*time.Millisecond {
			spent = "  " + duration(elapsed)
		}
		log.tell(run.indent() + log.paint(log.out, green, "·", " ") + log.paint(log.out, gray, fmt.Sprintf("%-*s  ", width, resource.name), "") +
			log.paint(log.out, resource.color(), resource.state(), "") + log.paint(log.out, gray, spent, ""))
	}
}

// color is the color of the state of a resource by its outcome: green once it reached a state it stays in, red for an
// error, yellow for a warning, and gray while it works or for a job that exited 0.
func (resource *resource) color() string {
	switch {
	case resource.status == "Error":
		return red
	case resource.status == "Warning":
		return yellow
	case resource.status == "Working" || resource.text == "Exited":
		return gray
	}
	return green
}

// state is the last text of a resource, and for an error or a warning the details where Compose says why.
func (resource *resource) state() string {
	if (resource.status == "Error" || resource.status == "Warning") && resource.details != "" {
		return resource.text + ": " + resource.details
	}
	return resource.text
}

// draw puts the live line under the step: a spinner, how many resources are done, the ones that still run, and the
// time since the call started.
func (run *composeRun) draw() {
	log := run.log
	if !log.live || len(run.items) == 0 && len(run.messages) == 0 {
		return
	}
	var running []string
	done := 0
	for _, resource := range run.items {
		if resource.status == "Working" {
			running = append(running, resource.name)
		} else {
			done++
		}
	}
	var parts []string
	// The tree prints warnings and errors once the call ends: the last one shows now.
	for _, line := range slices.Backward(run.messages) {
		if (line.Level == "warning" || line.Level == "warn" || line.Level == "error") && !exitedZero.MatchString(line.Message) {
			parts = append(parts, "! "+line.Message)
			break
		}
	}
	if len(run.items) > 0 {
		parts = append(parts, fmt.Sprintf("%d of %d done", done, len(run.items)))
	}
	text := strings.Join(parts, ", ")
	if len(running) > 0 {
		text += ", " + strings.ToLower(run.items[slices.IndexFunc(run.items, func(resource *resource) bool {
			return resource.status == "Working"
		})].text) + ": " + fold(running)
	}
	text += "  " + duration(log.now().Sub(run.start))
	// The call that runs leads the line, as its line leads the output once it ends.
	lead := under
	if run.call != nil {
		lead = "    "
		text = "↳ " + command(run.call.tool, run.call.kind, run.call.subject) + ": " + text
	}
	_, width := log.size()
	if runes := []rune(lead + "⠋ " + text); len(runes) > width {
		text = string([]rune(text)[:max(0, width-len([]rune(lead))-3)]) + "…"
	}
	// The line of the step is paused: this one takes its place on the screen, which every line of the log clears.
	log.lv.mu.Lock()
	defer log.lv.mu.Unlock()
	fmt.Fprint(log.out, "\r\x1b[K"+log.paint(log.out, gray, lead, "")+ //nolint:errcheck // as println
		log.paint(log.out, yellow, spinner[run.frame%len(spinner)], " ")+log.paint(log.out, gray, text, ""))
	log.lv.shown = true
}

// clear takes the live line off the screen, for a line to print in its place.
func (run *composeRun) clear() {
	run.log.living(func(*liveLine) { run.log.clearLive() })
}

// name is a resource as a person reads it: the service of a container, without the project and the first replica,
// and the kind and the name of anything else, without the project.
func (run *composeRun) name(resourceID string) string {
	kind, name, ok := strings.Cut(resourceID, " ")
	if !ok {
		return resourceID
	}
	if kind == "Container" {
		name = strings.TrimSuffix(strings.TrimPrefix(name, run.project+"-"), "-1")
		return name
	}
	return strings.ToLower(kind) + " " + strings.TrimPrefix(name, run.project+"_")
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
