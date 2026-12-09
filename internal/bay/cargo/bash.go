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

// Shell runs the before and after commands of a cargo, each with bash -c from the worktree root, with the variables of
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
func (shell Shell) Run(ctx context.Context, name string, commands []string) error {
	for _, command := range commands {
		if shell.Debug != nil {
			shell.Debug(name + ": " + command + " (in " + shell.Dir + ")")
		}
		end := func() {}
		if shell.Begin != nil {
			end = shell.Begin(command)
		}
		process := shell.bash(ctx, command)
		process.Stdin, process.Stdout, process.Stderr = shell.In, shell.Out, shell.Err
		err := process.Run()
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
func (shell Shell) Expand(ctx context.Context, value string) (string, error) {
	escaped := strings.NewReplacer(`"`, `\"`, `\`, `\\`).Replace(value)
	process := shell.bash(ctx, `printf '%s' "`+escaped+`"`)
	var out, stderr bytes.Buffer
	process.Stdout, process.Stderr = &out, &stderr
	if err := process.Run(); err != nil {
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

func (shell Shell) bash(ctx context.Context, command string) *exec.Cmd {
	process := exec.CommandContext(ctx, "bash", "-c", command)
	process.Env, process.Dir = shell.Env, shell.Dir
	return process
}

// status writes the exit of a process: pid 42 exit 1, pid 42 SIGKILL (signal 9).
func status(exit *exec.ExitError) string {
	pid := exit.Pid()
	wait, ok := exit.Sys().(syscall.WaitStatus)
	if !ok || !wait.Signaled() {
		return fmt.Sprintf("pid %d exit %d", pid, exit.ExitCode())
	}
	line := fmt.Sprintf("pid %d signal %d", pid, int(wait.Signal()))
	if name := signalName(wait.Signal()); name != "" {
		line = fmt.Sprintf("pid %d SIG%s (signal %d)", pid, name, int(wait.Signal()))
	}
	if wait.CoreDump() {
		line += " (core dumped)"
	}
	return line
}

// signalName is the name of sig without SIG, KILL for SIGKILL, or "" for a number the system does not name.
func signalName(caught syscall.Signal) string {
	return strings.TrimPrefix(unix.SignalName(caught), "SIG")
}
