package engine

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

// copyImage copies a volume: cp -a keeps owners, modes and links.
const copyImage = "busybox:1.36"

// ComposeUp runs up -d --wait, which fails once a job exits, even with 0. Then it waits for the rest with --no-deps,
// since without it Compose starts the job again for a service that depends on it.
func (d Docker) ComposeUp(ctx context.Context, project, dir string, unset []string, services ...string) (err error) {
	// The call names its flags and the services it starts: the line of its step names the project.
	defer d.did("compose up", strings.TrimSpace("-d --wait "+strings.Join(services, " ")))(&err)
	// One block of output for the call: the second up, past an exited job, takes the resources of the first one on.
	event, done := d.progress(project)
	defer done()
	upErr := d.up(ctx, project, dir, unset, event, services)
	if upErr == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	jobs, failed, err := d.exited(ctx, project, services)
	if err != nil {
		return err
	}
	if len(jobs) == 0 || len(failed) > 0 {
		return errors.New(failure(upErr, failed))
	}
	rest, err := d.rest(ctx, project, services, jobs)
	if err != nil || len(rest) == 0 {
		return err
	}
	return d.up(ctx, project, dir, unset, event, rest, "--no-deps")
}

// ComposeUpNoWait runs up -d alone: Compose returns once it started the containers, so no exited job can fail it.
func (d Docker) ComposeUpNoWait(ctx context.Context, project, dir string, unset []string) (err error) {
	defer d.did("compose up", "-d")(&err)
	event, done := d.progress(project)
	defer done()
	return d.short(ctx, project, dir, unset, event, "up", "-d")
}

func (d Docker) up(ctx context.Context, project, dir string, unset []string, event func(ComposeLine), services []string,
	flags ...string) error {
	return d.short(ctx, project, dir, unset, event, append(append([]string{"up", "-d", "--wait"}, flags...), services...)...)
}

// short runs an up through show, and keeps only the last lines of its error.
func (d Docker) short(ctx context.Context, project, dir string, unset []string, event func(ComposeLine),
	args ...string) error {
	err := d.show(ctx, project, dir, unset, event, args...)
	if err != nil && ctx.Err() == nil {
		return errors.New(lastLines(err.Error()))
	}
	return err
}

// progress gives where the events of a Compose call that changes state go, and done that ends its output. event is nil
// under --quiet.
func (d Docker) progress(project string) (func(ComposeLine), func()) {
	if d.log == nil {
		return nil, func() {}
	}
	return d.log.Progress(project)
}

// watched runs a Compose call that changes state through show, as one block of output.
func (d Docker) watched(ctx context.Context, project, dir string, unset []string, args ...string) error {
	event, done := d.progress(project)
	defer done()
	return d.show(ctx, project, dir, unset, event, args...)
}

// show runs a Compose call that changes state, which can build and wait for minutes, with its events through event.
// With no event, under --quiet, the output goes only in the error. The variables of unset leave its environment.
func (d Docker) show(ctx context.Context, project, dir string, unset []string, event func(ComposeLine),
	args ...string) error {
	if event == nil {
		_, err := d.compose(ctx, project, dir, unset, args...)
		return err
	}
	err := d.stream(ctx, project, dir, unset, event, args...)
	if errors.Is(err, errNoJSON) {
		// A Compose too old for --progress json runs as under --quiet: its output goes only in the error.
		d.log.Debug("docker compose has no --progress json, so bay does not show its output")
		_, err = d.compose(ctx, project, dir, unset, args...)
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
func (d Docker) stream(ctx context.Context, project, dir string, unset []string, event func(ComposeLine),
	args ...string) error {
	args = append([]string{"compose", "-p", project, "--progress", "json"}, args...)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("%s does not exist", dir)
	}
	d.log.Debug("docker " + strings.Join(args, " ") + " (in " + dir + ")")
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = dir
	cmd.Env = environ(cmd.Environ(), composeEnv(project, unset))
	r, w := io.Pipe()
	cmd.Stdout, cmd.Stderr = w, w
	forget, err := d.groups.start(ctx, cmd)
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("docker not found in PATH")
		}
		return err
	}
	defer forget()
	var lines []string
	refused := false
	done := make(chan struct{})
	go func() {
		// A Reader, not a Scanner: a line past the 64KB of a Scanner would stop the reads and hang up.
		reader := bufio.NewReader(r)
		for {
			line, err := reader.ReadString('\n')
			if e := parseComposeLine(strings.TrimRight(line, "\r\n")); e != (ComposeLine{}) {
				switch {
				case e.ID == "" && refusesJSON(e.Message):
					refused = true
				default:
					event(e)
				}
				lines = append(lines[max(len(lines)-4, 0):], e.String())
			}
			if err != nil {
				break
			}
		}
		close(done)
	}()
	err = cmd.Wait()
	w.Close() //nolint:errcheck // closing the write end of a pipe only ends the reader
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
func (d Docker) exited(ctx context.Context, project string, services []string) (jobs, failed []exitedContainer, err error) {
	states, err := d.ContainerStates(ctx, project)
	if err != nil {
		return nil, nil, err
	}
	for _, s := range states {
		if s.State != "exited" {
			continue
		}
		c := exitedContainer{s.Service, s.Status}
		switch {
		case strings.HasPrefix(s.Status, "Exited (0)"):
			jobs = append(jobs, c)
		case len(services) == 0 || slices.Contains(services, s.Service):
			failed = append(failed, c)
		}
	}
	return jobs, failed, nil
}

// rest gives the services still to wait for once the jobs exited 0: the others may still be starting.
func (d Docker) rest(ctx context.Context, project string, services []string, jobs []exitedContainer) ([]string, error) {
	states, err := d.ContainerStates(ctx, project)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, s := range states {
		isJob := slices.ContainsFunc(jobs, func(j exitedContainer) bool { return j.service == s.Service })
		if !isJob && !slices.Contains(names, s.Service) && (len(services) == 0 || slices.Contains(services, s.Service)) {
			names = append(names, s.Service)
		}
	}
	return names, nil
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
	for i, f := range failed {
		names[i] = f.service + " (" + digits.FindString(f.status) + ")"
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

func (d Docker) ComposeStop(ctx context.Context, project, dir string, unset []string) (err error) {
	defer d.did("compose stop", "")(&err)
	return d.watched(ctx, project, dir, unset, "stop")
}

func (d Docker) Stop(ctx context.Context, containers []string) (err error) {
	if len(containers) == 0 {
		return nil
	}
	defer d.did("stop", count(containers))(&err)
	_, err = d.run(ctx, "", nil, append([]string{"stop"}, containers...)...)
	return err
}

func (d Docker) Start(ctx context.Context, containers []string) (err error) {
	if len(containers) == 0 {
		return nil
	}
	defer d.did("start", count(containers))(&err)
	_, err = d.run(ctx, "", nil, append([]string{"start"}, containers...)...)
	return err
}

func (d Docker) CreateVolume(ctx context.Context, name, project, key string) (err error) {
	defer d.did("volume create", name)(&err)
	_, err = d.run(ctx, "", nil, "volume", "create", "--label", "com.docker.compose.project="+project,
		"--label", "com.docker.compose.volume="+key, name)
	return err
}

func (d Docker) CopyVolume(ctx context.Context, from, to string) (err error) {
	defer d.did("volume copy", from+" to "+to)(&err)
	_, err = d.run(ctx, "", nil, "run", "--rm", "-v", from+":/from:ro", "-v", to+":/to", copyImage, "cp", "-a",
		"/from/.", "/to/")
	return err
}

func (d Docker) CreateNetwork(ctx context.Context, network string) (bool, error) {
	done := d.did("network create", network)
	defer d.ended()
	_, stderr, err := d.capture(ctx, "", nil, "network", "create", network)
	switch {
	case err != nil:
		return false, err
	case stderr == nil:
		done(&err)
		return true, nil
	case strings.Contains(*stderr, "already exists"):
		return false, nil
	}
	return false, fmt.Errorf("docker network create %s: %s", network, strings.TrimSpace(*stderr))
}

func (d Docker) Connect(ctx context.Context, network, container string, aliases []string) (bool, error) {
	args := []string{"network", "connect"}
	for _, a := range aliases {
		args = append(args, "--alias", a)
	}
	// The subject names what joins the network: the service, by its alias, or the container.
	subject := network + " " + container
	if len(aliases) > 0 {
		subject = network + " " + aliases[0]
	}
	done := d.did("network connect", subject)
	defer d.ended()
	_, stderr, err := d.capture(ctx, "", nil, append(args, network, container)...)
	switch {
	case err != nil:
		return false, err
	case stderr == nil:
		done(&err)
		return true, nil
	case strings.Contains(*stderr, "already exists"):
		if d.log != nil && !quiet(ctx) {
			d.log.Unchanged("docker", "network connect", subject, "already connected")
		}
		return false, nil
	}
	return false, fmt.Errorf("docker network connect %s %s: %s", network, container, strings.TrimSpace(*stderr))
}
