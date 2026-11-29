package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Event is one line of docker events. Name is the name of the object: a volume has it as its ID, a container and a
// network as the attribute name.
type Event struct {
	Time         time.Time
	Type, Action string
	Name         string
	Attributes   map[string]string
}

// Events gives each event of the containers, volumes and networks to fn as docker reports it, until ctx ends, fn
// fails or, with until set, the window ends. since and until take what docker events takes: a time, or a duration back
// from now.
func (d Docker) Events(ctx context.Context, since, until string, fn func(Event) error) error {
	args := []string{"events", "--format", "{{json .}}", "--filter", "type=container", "--filter", "type=volume",
		"--filter", "type=network"}
	if since != "" {
		args = append(args, "--since", since)
	}
	if until != "" {
		args = append(args, "--until", until)
	}
	if d.log != nil {
		d.log.Debug("docker " + strings.Join(args, " ") + " (in " + d.cwd + ")")
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = d.cwd
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 10 * time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("docker not found in PATH")
		}
		return err
	}
	// A Reader, not a Scanner: a line past the buffer of a Scanner would stop the reads and leave docker blocked.
	reader := bufio.NewReader(out)
	var failed error
	for failed == nil {
		line, readErr := reader.ReadBytes('\n')
		if e, ok := parseEvent(line); ok {
			if failed = fn(e); failed != nil {
				stop()
			}
		}
		if readErr != nil {
			break
		}
	}
	err = cmd.Wait()
	switch {
	case failed != nil:
		return failed
	case ctx.Err() != nil:
		return ctx.Err()
	case err != nil && stderr.Len() > 0:
		return fmt.Errorf("docker events: %s", strings.TrimSpace(stderr.String()))
	case err != nil:
		return fmt.Errorf("docker events: %w", err)
	}
	return nil
}

// parseEvent reads one line of docker events, false when it is no event.
func parseEvent(line []byte) (Event, bool) {
	var raw struct {
		Type, Action string
		Actor        struct {
			ID         string
			Attributes map[string]string
		}
		TimeNano int64 `json:"timeNano"`
	}
	if json.Unmarshal(line, &raw) != nil || raw.Type == "" {
		return Event{}, false
	}
	name := raw.Actor.Attributes["name"]
	if raw.Type == "volume" || name == "" {
		name = raw.Actor.ID
	}
	return Event{Time: time.Unix(0, raw.TimeNano), Type: raw.Type, Action: raw.Action, Name: name,
		Attributes: raw.Actor.Attributes}, true
}
