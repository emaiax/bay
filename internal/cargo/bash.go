package cargo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

// Shell runs the before and after commands of a cargo, each with bash -c from the checkout root, with the variables of
// the stack.
type Shell struct {
	// Env is the whole environment of bash, as KEY=value.
	Env []string
	Dir string
	In  io.Reader
	Out io.Writer
	Err io.Writer
	// Debug logs each command before it runs, or is nil.
	Debug func(line string)
	// Begin hears each command before it runs, for the log to show it, and gives what hears that it ended, or is nil.
	Begin func(command string) (end func())
}

// Run runs each command of the hook name in order. The first that fails stops the list.
func (s Shell) Run(ctx context.Context, name string, commands []string) error {
	for _, command := range commands {
		if s.Debug != nil {
			s.Debug(name + ": " + command + " (in " + s.Dir + ")")
		}
		end := func() {}
		if s.Begin != nil {
			end = s.Begin(command)
		}
		cmd := s.bash(ctx, command)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = s.In, s.Out, s.Err
		err := cmd.Run()
		end()
		var exit *exec.ExitError
		switch {
		case err == nil:
			continue
		case ctx.Err() != nil:
			return ctx.Err()
		case errors.Is(err, exec.ErrNotFound):
			return errBashNotFound
		case errors.As(err, &exit):
			return fmt.Errorf("%s failed with %s: %s", name, status(exit), command)
		default:
			return fmt.Errorf("%s failed: %s: %w", name, command, err)
		}
	}
	return nil
}

// Expand gives value as bash expands it for a command: $((BAY_PORT_APP_4000 + 1)) becomes a number.
func (s Shell) Expand(ctx context.Context, value string) (string, error) {
	escaped := strings.NewReplacer(`"`, `\"`, `\`, `\\`).Replace(value)
	cmd := s.bash(ctx, `printf '%s' "`+escaped+`"`)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if errors.Is(err, exec.ErrNotFound) {
			return "", errBashNotFound
		}
		return "", fmt.Errorf("bash could not expand %s: %s", value, strings.TrimSpace(stderr.String()))
	}
	return out.String(), nil
}

var errBashNotFound = errors.New("bash not found in PATH")

func (s Shell) bash(ctx context.Context, command string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "bash", "-c", command)
	cmd.Env, cmd.Dir = s.Env, s.Dir
	return cmd
}

// status writes the exit of a process: pid 42 exit 1, pid 42 SIGKILL (signal 9).
func status(exit *exec.ExitError) string {
	pid := exit.Pid()
	ws, ok := exit.Sys().(syscall.WaitStatus)
	if !ok || !ws.Signaled() {
		return fmt.Sprintf("pid %d exit %d", pid, exit.ExitCode())
	}
	line := fmt.Sprintf("pid %d signal %d", pid, int(ws.Signal()))
	if name := signalName(ws.Signal()); name != "" {
		line = fmt.Sprintf("pid %d SIG%s (signal %d)", pid, name, int(ws.Signal()))
	}
	if ws.CoreDump() {
		line += " (core dumped)"
	}
	return line
}

// signalName is the name of sig without SIG, KILL for SIGKILL, or "" for a number the system does not name.
func signalName(sig syscall.Signal) string { return strings.TrimPrefix(unix.SignalName(sig), "SIG") }
