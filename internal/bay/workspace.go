package bay

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/compose"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/worktree"
)

// Logger is the log of a command, which cli.Log is.
type Logger interface {
	Error(message string)
	Warn(message string)
	Info(message string)
	Debug(message string)
	Step(label, message string)
	// List logs a step that acts on several items: the summary, then each item with prefix cut off.
	List(label, summary, prefix string, items []string)
	Close()
	Plan(lines ...string)
	// Nest gives where a tool that a step runs writes, each line under the step label, and done ends it. It is nil
	// under --quiet, for the tool to write to the output of bay as is.
	Nest(label string) (w io.Writer, done func())
	// Command shows a command that the step label runs as a process of the step, its output under it, and gives what
	// ends it, which adds its time.
	Command(label, item, command string) (end func())
}

// Tilde writes the home directory of a path as ~, as a shell prints it, for a log line.
func (w *Workspace) Tilde(path string) string {
	if home, ok := w.Env["HOME"]; ok && home != "" && (path == home || strings.HasPrefix(path, home+"/")) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

// Workspace is what one command works with and no checkout changes: the repo, its config, the engine, the env, and
// where messages and output go. cli builds one per command.
type Workspace struct {
	Repo   worktree.Repo
	Config config.Config
	Engine engine.Engine
	Env    map[string]string
	Log    Logger
	Out    io.Writer
	// In and Err are the input and the error stream of bay. The before and after commands read In, and write to Out and
	// Err only under --quiet: Log.Nest takes their output otherwise.
	In  io.Reader
	Err io.Writer

	checkouts   *worktree.Checkouts
	mainCompose *compose.Compose
}

// Checkouts gives the checkouts of the repo, the same each call, so Broken holds what the last All skipped.
func (w *Workspace) Checkouts() *worktree.Checkouts {
	if w.checkouts == nil {
		w.checkouts = w.Repo.Checkouts()
	}
	return w.checkouts
}

// Stack gives the stack of branch, or of the checkout of cwd when branch is "".
func (w *Workspace) Stack(ctx context.Context, branch, cwd string) (Stack, error) {
	checkout, err := w.Checkouts().Find(ctx, branch, cwd)
	if ambiguous := (worktree.AmbiguousError{}); errors.As(err, &ambiguous) {
		// A usage error, which exits 2: Error would make it exit 1.
		return Stack{}, ambiguous
	}
	if err != nil {
		return Stack{}, Error{Message: err.Error()}
	}
	return w.StackFor(checkout, ""), nil
}

// StackFor gives the stack of a checkout. tree is where Compose reads the files when it is not the checkout, as the
// export of a ref under --dry-run.
func (w *Workspace) StackFor(checkout worktree.Checkout, tree string) Stack {
	if tree == "" {
		tree = checkout.Path
	}
	return Stack{Workspace: w, Checkout: checkout, Tree: tree}
}

// ComposeFiles are the Compose file of main and the name of its override.
func (w *Workspace) ComposeFiles() compose.Files { return compose.Files{Dir: w.Repo.Main} }

// MainCompose is the docker compose config of main, read on the first call only: bay env and bay ls never run Compose.
func (w *Workspace) MainCompose(ctx context.Context) (compose.Compose, error) {
	if w.mainCompose == nil {
		c, err := w.Engine.ComposeConfig(ctx, w.Config.Project, w.Repo.Main, "", nil)
		if err != nil {
			return compose.Compose{}, err
		}
		w.mainCompose = &c
	}
	return *w.mainCompose, nil
}

// DebugValue names the workspace in .bay.env by the main checkout.
func (w *Workspace) DebugValue() string { return w.Repo.Main }

// StillRuns says why the dock of branch from no longer serves item id as a source: "" when it is docked and runs the
// item fresh.
func (w *Workspace) StillRuns(ctx context.Context, id, from string) (string, error) {
	c, ok, err := w.DockOf(ctx, from)
	switch {
	case err != nil:
		return "", err
	case !ok:
		return "is no longer docked", nil
	}
	if mode, _ := c.Modes.Get(id); mode != "fresh" {
		return "no longer runs it fresh", nil
	}
	return "", nil
}

// DockOf gives the docked worktree whose state file records branch, which a source names. It never reads branch as a
// dock number, since a source always holds a branch.
func (w *Workspace) DockOf(ctx context.Context, branch string) (worktree.Checkout, bool, error) {
	all, err := w.Checkouts().All(ctx)
	if err != nil {
		return worktree.Checkout{}, false, err
	}
	i := slices.IndexFunc(all, func(c worktree.Checkout) bool { return c.Is(branch) })
	if i < 0 {
		return worktree.Checkout{}, false, nil
	}
	return all[i], true, nil
}
