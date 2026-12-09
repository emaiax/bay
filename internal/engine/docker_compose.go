package engine

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// docker compose always gets -p and COMPOSE_PROJECT_NAME, so an inherited value never selects the project.

// ComposeConfig reads no env_file of a service, so one that does not exist yet, as in the export of --dry-run, is no
// error.
func (docker Docker) ComposeConfig(ctx context.Context, project, dir, file string, unset []string) (parser.Compose, error) {
	var args []string
	if file != "" {
		args = []string{"-f", file}
	}
	out, err := docker.compose(ctx, project, dir, unset, append(args, "config", "--no-env-resolution", "--format", "json")...)
	if err != nil {
		return parser.Compose{}, err
	}
	return parser.Parse([]byte(out))
}

// PlainComposeConfig runs with no -p and no COMPOSE_PROJECT_NAME, so the project comes from the files.
func (docker Docker) PlainComposeConfig(ctx context.Context, dir string) (parser.Compose, error) {
	out, err := docker.run(ctx, dir, []env{{name: "COMPOSE_PROJECT_NAME", unset: true}}, "compose", "config", "--format", "json")
	if err != nil {
		return parser.Compose{}, err
	}
	return parser.Parse([]byte(out))
}

func (docker Docker) compose(ctx context.Context, project, dir string, unset []string, args ...string) (string, error) {
	return docker.run(ctx, dir, composeEnv(project, unset), append([]string{"compose", "-p", project}, args...)...)
}

// composeEnv sets the project of a Compose call and unsets the variables of unset, but for the ones it sets. It turns
// off the hints of the Docker CLI, which call an up that bay recovers from, as one that stops on a job, an error to
// fix, and would take the last lines of an error.
func composeEnv(project string, unset []string) []env {
	vars := []env{{name: "COMPOSE_PROJECT_NAME", value: project}, {name: "DOCKER_CLI_HINTS", value: "false"}}
	for _, name := range unset {
		if !changes(vars, name) {
			vars = append(vars, env{name: name, unset: true})
		}
	}
	return vars
}

func (docker Docker) ComposeDown(ctx context.Context, project, dir string, unset []string) (err error) {
	defer docker.did("compose down", "--remove-orphans")(&err)
	return docker.watched(ctx, project, dir, unset, "down", "--remove-orphans")
}

// ComposeUp runs up -d --wait, which fails once a job exits, even with 0. Then it waits for the rest with --no-deps,
// since without it Compose starts the job again for a service that depends on it.
func (docker Docker) ComposeUp(ctx context.Context, project, dir string, unset []string, services ...string) (err error) {
	// The call names its flags and the services it starts: the line of its step names the project.
	defer docker.did("compose up", strings.TrimSpace("-d --wait "+strings.Join(services, " ")))(&err)
	// One block of output for the call: the second up, past an exited job, takes the resources of the first one on.
	event, done := docker.progress(project)
	defer done()
	upErr := docker.up(ctx, project, dir, unset, event, services)
	if upErr == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// The states of the failed up, read once for both: neither needs the OOM flag
	states, err := docker.states(ctx, project, false)
	if err != nil {
		return err
	}
	jobs, failed := exited(states, services)
	if len(jobs) == 0 || len(failed) > 0 {
		return errors.New(failure(upErr, failed))
	}
	rest := rest(states, services, jobs)
	if len(rest) == 0 {
		return nil
	}
	return docker.up(ctx, project, dir, unset, event, rest, "--no-deps")
}

// ComposeUpNoWait runs up -d alone: Compose returns once it started the containers, so no exited job can fail it.
func (docker Docker) ComposeUpNoWait(ctx context.Context, project, dir string, unset []string) (err error) {
	defer docker.did("compose up", "-d")(&err)
	event, done := docker.progress(project)
	defer done()
	return docker.short(ctx, project, dir, unset, event, "up", "-d")
}

func (docker Docker) up(ctx context.Context, project, dir string, unset []string, event func(ComposeLine), services []string,
	flags ...string) error {
	return docker.short(ctx, project, dir, unset, event, append(append([]string{"up", "-d", "--wait"}, flags...), services...)...)
}

// short runs an up through show, and keeps only the last lines of its error.
func (docker Docker) short(ctx context.Context, project, dir string, unset []string, event func(ComposeLine),
	args ...string) error {
	err := docker.show(ctx, project, dir, unset, event, args...)
	if err != nil && ctx.Err() == nil {
		return errors.New(lastLines(err.Error()))
	}
	return err
}

// progress gives where the events of a Compose call that changes state go, and done that ends its output. event is nil
// under --quiet.
func (docker Docker) progress(project string) (func(ComposeLine), func()) {
	if docker.log == nil {
		return nil, func() {}
	}
	return docker.log.Progress(project)
}

// watched runs a Compose call that changes state through show, as one block of output.
func (docker Docker) watched(ctx context.Context, project, dir string, unset []string, args ...string) error {
	event, done := docker.progress(project)
	defer done()
	return docker.show(ctx, project, dir, unset, event, args...)
}

// show runs a Compose call that changes state, which can build and wait for minutes, with its events through event.
// With no event, under --quiet, the output goes only in the error. The variables of unset leave its environment.
func (docker Docker) show(ctx context.Context, project, dir string, unset []string, event func(ComposeLine),
	args ...string) error {
	if event == nil {
		_, err := docker.compose(ctx, project, dir, unset, args...)
		return err
	}
	err := docker.stream(ctx, project, dir, unset, event, args...)
	if errors.Is(err, errNoJSON) {
		// A Compose too old for --progress json runs as under --quiet: its output goes only in the error.
		docker.log.Debug("docker compose has no --progress json, so bay does not show its output")
		_, err = docker.compose(ctx, project, dir, unset, args...)
	}
	return err
}

// refusesJSON says a line is the error of a Compose that has no --progress, or no json mode for it.
func refusesJSON(line string) bool {
	return strings.Contains(line, "unknown flag: --progress") || strings.Contains(line, `unsupported --progress value "json"`)
}

// errNoJSON says that Compose refused --progress json, before it did anything.
var errNoJSON = errors.New("docker compose has no --progress json")

// stream runs Compose with --progress json and hands each line to event as it comes, so bay draws the output itself.
// The error keeps the last lines.
func (docker Docker) stream(ctx context.Context, project, dir string, unset []string, event func(ComposeLine),
	args ...string) error {
	args = append([]string{"compose", "-p", project, "--progress", "json"}, args...)
	cmd, err := docker.command(ctx, dir, composeEnv(project, unset), args...)
	if err != nil {
		return err
	}
	pipeReader, pipeWriter := io.Pipe()
	cmd.Stdout, cmd.Stderr = pipeWriter, pipeWriter
	forget, err := docker.groups.start(ctx, cmd)
	if err != nil {
		return started(err)
	}
	defer forget()
	var lines []string
	refused := false
	done := make(chan struct{})
	go func() {
		// A Reader, not a Scanner: a line past the 64KB of a Scanner would stop the reads and hang up.
		reader := bufio.NewReader(pipeReader)
		for {
			line, err := reader.ReadString('\n')
			if composeLine := parseComposeLine(strings.TrimRight(line, "\r\n")); composeLine != (ComposeLine{}) {
				switch {
				case composeLine.ID == "" && refusesJSON(composeLine.Message):
					refused = true
				default:
					event(composeLine)
				}
				lines = append(lines[max(len(lines)-4, 0):], composeLine.String())
			}
			if err != nil {
				break
			}
		}
		close(done)
	}()
	err = cmd.Wait()
	pipeWriter.Close() //nolint:errcheck // closing the write end of a pipe only ends the reader
	<-done
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if refused {
		return errNoJSON
	}
	if len(lines) == 0 {
		return fmt.Errorf("docker %s: %w", strings.Join(args, " "), err)
	}
	return fmt.Errorf("docker %s: %s", strings.Join(args, " "), strings.Join(lines, "\n"))
}

// parseComposeLine reads one line of --progress json: a resource with its state, an error or a warning of Compose, or,
// for a line that is none of these, the line as a message.
func parseComposeLine(line string) ComposeLine {
	var raw struct {
		ID       string `json:"id"`
		ParentID string `json:"parent_id"`
		Status   string `json:"status"`
		Text     string `json:"text"`
		Details  string `json:"details"`
		Error    bool   `json:"error"`
		Message  string `json:"message"`
		Msg      string `json:"msg"`
		Level    string `json:"level"`
	}
	if json.Unmarshal([]byte(line), &raw) != nil {
		return ComposeLine{Message: line}
	}
	switch {
	case raw.ID != "":
		return ComposeLine{ID: raw.ID, Parent: raw.ParentID, Status: raw.Status, Text: raw.Text, Details: raw.Details}
	case raw.Error && raw.Message != "":
		return ComposeLine{Message: raw.Message, Level: "error"}
	case raw.Error && raw.Msg == "":
		// An interrupted Compose ends with an error that says nothing: the log has no line to give it.
		return ComposeLine{}
	case raw.Msg != "":
		return ComposeLine{Message: raw.Msg, Level: raw.Level}
	}
	return ComposeLine{Message: line}
}

type exitedContainer struct{ service, status string }

// exited gives each exited container as the jobs that exited 0 and the others. A job that a given service depends on
// counts too, since Compose started it. A failure counts only in the given services.
func exited(states []ContainerState, services []string) (jobs, failed []exitedContainer) {
	for _, containerState := range states {
		if containerState.State != "exited" {
			continue
		}
		exited := exitedContainer{containerState.Service, containerState.Status}
		switch {
		case strings.HasPrefix(containerState.Status, "Exited (0)"):
			jobs = append(jobs, exited)
		case len(services) == 0 || slices.Contains(services, containerState.Service):
			failed = append(failed, exited)
		}
	}
	return jobs, failed
}

// rest gives the services still to wait for once the jobs exited 0: the others may still be starting.
func rest(states []ContainerState, services []string, jobs []exitedContainer) []string {
	var names []string
	for _, containerState := range states {
		isJob := slices.ContainsFunc(jobs, func(other exitedContainer) bool { return other.service == containerState.Service })
		if !isJob && !slices.Contains(names, containerState.Service) && (len(services) == 0 || slices.Contains(services, containerState.Service)) {
			names = append(names, containerState.Service)
		}
	}
	return names
}

var digits = regexp.MustCompile(`\d+`)

// failure is the end of the output of Compose, and the services that exited with an error, which Compose may not name
// last.
func failure(err error, failed []exitedContainer) string {
	text := lastLines(err.Error())
	if len(failed) == 0 {
		return text
	}
	names := make([]string, len(failed))
	for i, exited := range failed {
		names[i] = exited.service + " (" + digits.FindString(exited.status) + ")"
	}
	return text + "\nExited: " + strings.Join(names, ", ")
}

// lastLines keeps the last 5 lines of an error of Compose, which prints every step before the error.
func lastLines(message string) string {
	lines := strings.SplitAfter(message, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > 5 {
		lines = lines[len(lines)-5:]
	}
	return strings.TrimSpace(strings.Join(lines, ""))
}

func (docker Docker) ComposeStop(ctx context.Context, project, dir string, unset []string) (err error) {
	defer docker.did("compose stop", "")(&err)
	return docker.watched(ctx, project, dir, unset, "stop")
}
