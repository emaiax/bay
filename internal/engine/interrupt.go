package engine

import (
	"context"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// Groups is the docker calls that run, each in a process group of its own, so the Ctrl-C of the terminal reaches bay
// alone and bay sends each signal once to the docker CLI and the plugin it runs. docs/spec/runtime.md says which.
type Groups struct {
	mu   sync.Mutex
	pids map[int]struct{}
}

// NewGroups gives the groups of one run of bay.
func NewGroups() *Groups { return &Groups{pids: map[int]struct{}{}} }

// start starts cmd in a group of its own, which an end of ctx interrupts as a whole. The group counts from the start on,
// so no signal comes between the two. Without groups, cmd starts as any other.
func (groups *Groups) start(ctx context.Context, cmd *exec.Cmd) (func(), error) {
	if groups == nil {
		return func() {}, cmd.Start()
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGINT) }
	// A graceful stop of Compose may take its 10s per container. Past that, or once a cancelled call ended, whatever is
	// left of the group dies: a plugin that outlived the CLI, or a child that holds the pipe open.
	cmd.WaitDelay = 30 * time.Second
	groups.mu.Lock()
	defer groups.mu.Unlock()
	if err := cmd.Start(); err != nil {
		return func() {}, err
	}
	pid := cmd.Process.Pid
	groups.pids[pid] = struct{}{}
	return func() {
		groups.mu.Lock()
		delete(groups.pids, pid)
		groups.mu.Unlock()
		if ctx.Err() != nil {
			syscall.Kill(-pid, syscall.SIGKILL) //nolint:errcheck // a group with nothing left is gone already
		}
	}, nil
}

// Signal sends sig to each group that runs, and says whether one ran.
func (groups *Groups) Signal(sig syscall.Signal) bool {
	if groups == nil {
		return false
	}
	groups.mu.Lock()
	defer groups.mu.Unlock()
	for pid := range groups.pids {
		syscall.Kill(-pid, sig) //nolint:errcheck // a group that ended has nothing left to signal
	}
	return len(groups.pids) > 0
}
