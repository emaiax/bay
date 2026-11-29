package engine

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

// copyImage copies a volume: cp -a keeps owners, modes and links.
const copyImage = "busybox:1.36"

// ComposeUp runs up -d --wait, which fails once a job exits, even with 0. Then it waits for the rest with --no-deps,
// since without it Compose starts the job again for a service that depends on it.
func (d Docker) ComposeUp(ctx context.Context, project, dir string, unset []string, services ...string) (err error) {
	defer d.did("compose up", project)(&err)
	upErr := d.up(ctx, project, dir, unset, services)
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
	return d.up(ctx, project, dir, unset, rest, "--no-deps")
}

func (d Docker) up(ctx context.Context, project, dir string, unset, services []string, flags ...string) error {
	args := append(append([]string{"up", "-d", "--wait"}, flags...), services...)
	err := d.show(ctx, project, dir, unset, args...)
	if err != nil && ctx.Err() == nil {
		return errors.New(lastLines(err.Error()))
	}
	return err
}

// show runs a Compose call that changes state, which can build and wait for minutes, with its output where the log
// shows it. Under --quiet the output goes only in the error. The variables of unset leave its environment.
func (d Docker) show(ctx context.Context, project, dir string, unset []string, args ...string) error {
	var out io.Writer
	terminal := false
	if d.log != nil {
		out, terminal = d.log.Output()
	}
	if out == nil {
		_, err := d.compose(ctx, project, dir, unset, args...)
		return err
	}
	return d.stream(ctx, project, dir, unset, out, terminal, args...)
}

// stream runs Compose with its output on out as it comes. A terminal goes to Compose as is, for its live screen.
// Elsewhere each line passes, and the error keeps the last lines.
func (d Docker) stream(ctx context.Context, project, dir string, unset []string, out io.Writer, terminal bool,
	args ...string) error {
	args = append([]string{"compose", "-p", project}, args...)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("%s does not exist", dir)
	}
	d.log.Debug("docker " + strings.Join(args, " ") + " (in " + dir + ")")
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = dir
	cmd.Env = environ(cmd.Environ(), composeEnv(project, unset))
	// Ctrl-C interrupts Compose, as the shell would, so it can put the terminal back before it exits.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 10 * time.Second
	r, w := io.Pipe()
	cmd.Stdout, cmd.Stderr = w, w
	if terminal {
		cmd.Stdout, cmd.Stderr = out, out
	}
	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("docker not found in PATH")
		}
		return err
	}
	var lines []string
	done := make(chan struct{})
	go func() {
		// A Reader, not a Scanner: a line past the 64KB of a Scanner would stop the reads and hang up.
		reader := bufio.NewReader(r)
		for {
			line, err := reader.ReadString('\n')
			if line != "" {
				line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
				fmt.Fprintln(out, line) //nolint:errcheck // a line that fails to print has nowhere else to go
				lines = append(lines[max(len(lines)-4, 0):], line)
			}
			if err != nil {
				break
			}
		}
		close(done)
	}()
	err := cmd.Wait()
	w.Close() //nolint:errcheck // closing the write end of a pipe only ends the reader
	<-done
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// On the terminal the lines are on the screen already.
	if len(lines) == 0 {
		return fmt.Errorf("docker %s: %w", strings.Join(args, " "), err)
	}
	return fmt.Errorf("docker %s: %s", strings.Join(args, " "), strings.Join(lines, "\n"))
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
	defer d.did("compose stop", project)(&err)
	return d.show(ctx, project, dir, unset, "stop")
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
	done := d.did("network connect", network)
	_, stderr, err := d.capture(ctx, "", nil, append(args, network, container)...)
	switch {
	case err != nil:
		return false, err
	case stderr == nil:
		done(&err)
		return true, nil
	case strings.Contains(*stderr, "already exists"):
		return false, nil
	}
	return false, fmt.Errorf("docker network connect %s %s: %s", network, container, strings.TrimSpace(*stderr))
}
