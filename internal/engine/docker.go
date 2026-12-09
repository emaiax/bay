package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Docker is the Docker CLI and its Compose plugin. It is the only code that runs docker, one file per group.
type Docker struct {
	log Logger
	// cwd is where a call that names no directory runs, the current directory of bay.
	cwd string
	// groups are the process groups of the calls that run, nil in a test that needs none.
	groups *Groups
}

// NewDocker gives the Docker engine, which logs each command to log and runs in cwd when a call names no directory.
func NewDocker(log Logger, cwd string) Docker { return Docker{log: log, cwd: cwd} }

// Grouped gives d with each docker call in a process group of groups.
func (d Docker) Grouped(groups *Groups) Docker {
	d.groups = groups
	return d
}

// did starts the clock of a call. Deferred with the error of the call, it tells the log, at info, what the call did
// once it worked: its kind, its subject and its time.
func (d Docker) did(kind, subject string) func(err *error) {
	if d.log != nil {
		d.log.Calling("docker", kind, subject)
	}
	started := time.Now()
	return func(err *error) {
		switch {
		case d.log == nil:
		case *err == nil:
			d.log.Engine("docker", kind, subject, time.Since(started))
		default:
			d.log.Ended()
		}
	}
}

// ended tells the log that a call ended without done, as one that found nothing to change. After done it does nothing.
func (d Docker) ended() {
	if d.log != nil {
		d.log.Ended()
	}
}

// count is the subject of a call on containers by ID, which says nothing to a reader: how many.
func count(containers []string) string {
	if len(containers) == 1 {
		return "1 container"
	}
	return fmt.Sprintf("%d containers", len(containers))
}

// env is a change to the environment of one docker call: a value, or unset when Unset is true.
type env struct {
	name, value string
	unset       bool
}

// run gives the output of docker, or an error with its stderr.
func (d Docker) run(ctx context.Context, dir string, vars []env, args ...string) (string, error) {
	out, stderr, err := d.capture(ctx, dir, vars, args...)
	if err != nil {
		return "", err
	}
	if stderr != nil {
		return "", fmt.Errorf("docker %s: %s", strings.Join(args, " "), strings.TrimSpace(*stderr))
	}
	return out, nil
}

// capture runs docker and gives its output, and its stderr when it failed. The error is for a docker that could not
// run at all.
func (d Docker) capture(ctx context.Context, dir string, vars []env, args ...string) (string, *string, error) {
	if dir == "" {
		dir = d.cwd
	}
	// exec fails the same way for a missing dir and a missing docker, so check the dir first to blame the right one.
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return "", nil, fmt.Errorf("%s does not exist", dir)
	}
	if d.log != nil {
		d.log.Debug("docker " + strings.Join(args, " ") + " (in " + dir + ")")
	}
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Dir = dir
	if len(vars) > 0 {
		cmd.Env = environ(cmd.Environ(), vars)
	}
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	forget, err := d.groups.start(ctx, cmd)
	if err == nil {
		err = cmd.Wait()
	}
	forget()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out.String(), nil, nil
	case errors.Is(err, exec.ErrNotFound):
		return "", nil, errors.New("docker not found in PATH")
	case ctx.Err() != nil:
		return "", nil, ctx.Err()
	case errors.As(err, &exit):
		s := stderr.String()
		return out.String(), &s, nil
	}
	return "", nil, fmt.Errorf("docker %s: %w", strings.Join(args, " "), err)
}

func environ(base []string, vars []env) []string {
	out := base[:0:0]
	for _, kv := range base {
		name, _, _ := strings.Cut(kv, "=")
		if !changes(vars, name) {
			out = append(out, kv)
		}
	}
	for _, v := range vars {
		if !v.unset {
			out = append(out, v.name+"="+v.value)
		}
	}
	return out
}

func changes(vars []env, name string) bool {
	for _, v := range vars {
		if v.name == name {
			return true
		}
	}
	return false
}
