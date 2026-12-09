package cli

import (
	"strings"
	"time"
)

// call is one engine call. why says why it changed nothing, as already connected, in place of its time.
type call struct {
	tool, kind, subject string
	took                time.Duration
	why                 string
}

// Calling takes an engine call as it starts, for the live line to show what the step waits on.
func (log *Log) Calling(tool, kind, subject string) {
	if !log.on("info") || len(log.steps) == 0 {
		return
	}
	log.calling, log.headed, log.acted = &call{tool: tool, kind: kind, subject: subject}, nil, true
	now := time.Now()
	log.living(func(live *liveLine) { live.call, live.callSince = "↳ "+command(tool, kind, subject), now })
}

// Ended forgets the call that ran, which had nothing to report.
func (log *Log) Ended() {
	log.calling = nil
	log.living(func(live *liveLine) { live.call = "" })
}

// Engine takes one call of the engine at info: tool docker, kind network connect, subject the network and what joins
// it. Each call gets a line of its own, so grep finds every name: in the tree when the step ends, off a terminal before
// the next line of the step.
func (log *Log) Engine(tool, kind, subject string, took time.Duration) {
	log.Ended()
	// The line of a Compose call heads its output already, with its time.
	if call := log.headed; call != nil && call.tool == tool && call.kind == kind && call.subject == subject {
		log.headed = nil
		return
	}
	log.call(call{tool: tool, kind: kind, subject: subject, took: took})
}

// Unchanged takes a call of the engine that changed nothing, with why in place of its time, as a network connect of a
// container on the network already.
func (log *Log) Unchanged(tool, kind, subject, why string) {
	log.Ended()
	log.call(call{tool: tool, kind: kind, subject: subject, why: why})
}

func (log *Log) call(call call) {
	if !log.on("info") || len(log.steps) == 0 {
		return
	}
	log.calls = append(log.calls, call)
}

// process is the line of a process bay ran under its step, an engine call or a hook command: a green ↳, the command
// gray, and its time, or why it changed nothing, in color. It has no time while it runs.
func (log *Log) process(command, end, color string) string {
	line := "    " + log.paint(log.out, green, "↳", " ") + log.paint(log.out, gray, command, "")
	if end == "" {
		return line
	}
	return line + "  " + log.paint(log.out, color, end, "")
}

// command is an engine call as a line names it: docker network connect x_bay terra, or docker compose stop with no
// subject.
func command(tool, kind, subject string) string {
	return strings.TrimSpace(tool + " " + kind + " " + subject)
}
