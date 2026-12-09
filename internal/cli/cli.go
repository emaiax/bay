// Package cli is how bay talks to the person: the commands, their flags and help, the exit codes, and the log.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"syscall"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/workflow/run"
	"github.com/spf13/cobra"
)

// Deps is the process as bay sees it, which cmd/bay builds and a test fakes.
type Deps struct {
	Cwd, Home string
	Env       map[string]string
	In        io.Reader
	Out, Err  io.Writer
	// Width gives the columns of the terminal, which bay help cuts the list of commands to.
	Width func() int
	// Release is the release bay was built from, such as v0.1.0, or "".
	Release string
	// Revision is the short commit bay was built from, or "".
	Revision string
	// Engine replaces the engine the config names, for a test.
	Engine engine.Engine
	// Groups are the process groups of the docker calls, which main signals. Nil runs each call as any other.
	Groups *engine.Groups
	// Exec replaces bay with a command, for bay exec: syscall.Exec in dir unless a test sets it.
	Exec func(path string, argv, env []string, dir string) error
}

// Environ gives Env as KEY=value, by name, for the processes bay starts
func (deps Deps) Environ() []string {
	environ := make([]string, 0, len(deps.Env))
	for _, name := range slices.Sorted(maps.Keys(deps.Env)) {
		environ = append(environ, name+"="+deps.Env[name])
	}
	return environ
}

// version is the version bay prints: the release, v0.0.0 without one, then +<revision> when the commit is known.
func version(release, revision string) string {
	if release == "" {
		release = "v0.0.0"
	}
	if revision == "" {
		return release
	}
	return release + "+" + revision
}

// usageError is wrong usage of bay: an unknown command or option, or the wrong number of arguments. It exits 2.
type usageError struct{ message string }

func (usageErr usageError) Error() string { return usageErr.message }

// abortedError is a command or prompt cancelled by Ctrl-C. It exits 130.
type abortedError struct{ message string }

func (aborted abortedError) Error() string { return aborted.message }

// Run runs one command and returns its exit code: 0 for success, 1 for an error, 2 for wrong usage or an invalid
// config. With --debug, .bay.env gets written at the end, after an error too.
func Run(ctx context.Context, argv []string, deps Deps) int {
	debug := badArgument(argv) < 0 && !completing(argv) && debugOn(argv)
	log := newLog(deps.Out, deps.Err, "info", debug, deps.Env["NO_COLOR"] == "")
	log.in, log.home = deps.In, deps.Env["HOME"]
	if debug {
		log.Level = "debug"
	}
	runner := &runner{deps: deps, log: log}
	code, message := runner.execute(ctx, argv)
	// A command that passed fails when --debug could not write .bay.env; a failed one keeps its code
	if debug && !runner.writeDebug(ctx, argv, code, message) && code == 0 {
		code = 1
	}
	return code
}

// runner is one run of bay: what its commands share.
type runner struct {
	deps Deps
	log  *Log
	// args are the arguments of the command that runs, after its name.
	args []string
	// command is what bay exec runs, the arguments after --.
	command []string
	// state is the state of the workflow that ran, for .bay.env.
	state  any
	hangar *bay.Hangar
	// afterDash says the word to complete comes after the -- of exec.
	afterDash bool
	// refused says bay would refuse the line to complete, so it completes nothing.
	refused bool
}

func (runner *runner) execute(ctx context.Context, argv []string) (int, string) {
	if len(argv) == 0 {
		if err := rootHelp(runner.deps.Err, specs(), runner.deps.Width()); err != nil {
			return 1, err.Error()
		}
		return 2, ""
	}
	err := runner.dispatch(ctx, argv)
	switch {
	case err == nil:
		// The tree of the steps ends with the time of each phase.
		runner.log.Close()
		return 0, ""
	case errors.Is(err, errPruneFailed):
		runner.log.Close()
		return 1, ""
	case errors.Is(err, syscall.EPIPE):
		// The reader closed stdout, as head does: the output is cut short, so it fails, with nothing to say.
		return 1, err.Error()
	}
	if runner.log.held {
		// The URLs failed after the steps ended: the time still ends the tree, before the error.
		runner.log.Close()
	}
	runner.log.Error(err.Error())
	code := exitCodeOf(err)
	if code == 1 && errors.Is(ctx.Err(), context.Canceled) {
		code = 130
	}
	return code, err.Error()
}

// exitCodeOf is the exit code of the error a command returned.
func exitCodeOf(err error) int {
	var usage usageError
	var cfg config.Error
	var ambiguous bay.AmbiguousError
	var aborted abortedError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &aborted), errors.Is(err, context.Canceled):
		return 130
	case errors.As(err, &usage), errors.As(err, &cfg), errors.As(err, &ambiguous):
		return 2
	}
	return 1
}

func (runner *runner) dispatch(ctx context.Context, argv []string) error {
	if bad := badArgument(argv); bad >= 0 {
		return usageError{fmt.Sprintf("argument %d is not valid UTF-8", bad+1)}
	}
	// A command line to complete holds what the person typed so far, --help and -- too.
	if completing(argv) {
		if argv[0] == "completion" && (len(argv) < 2 || !slices.Contains(shells, argv[1])) {
			return takesOneOf("completion", shells)
		}
		root := runner.root()
		root.SetArgs(runner.completionArgs(argv))
		_, err := root.ExecuteContextC(ctx)
		return err
	}
	name, args := commandOf(argv)
	if name == "exec" {
		split := slices.Index(args, "--")
		switch {
		case split < 0:
			return usageError{"exec needs -- before the command"}
		case split == len(args)-1:
			return usageError{"exec needs a command after --"}
		}
		args, runner.command = args[:split], args[split+1:]
	}
	if slices.Contains(args, "--") {
		return usageError{"unknown option --"}
	}
	spec, ok := find(name)
	if !ok {
		return notFound(name)
	}
	runner.args = boolValues(normalize(args), append(slices.Clone(globalOptions), spec.options...))
	root := runner.root()
	root.SetArgs(append([]string{spec.name}, runner.args...))
	_, err := root.ExecuteContextC(ctx)
	return err
}

// root builds the Cobra command of this run. bay chooses the command and prints help itself, so Cobra only parses the
// flags of that command and checks its arguments.
func (runner *runner) root() *cobra.Command {
	root := &cobra.Command{
		Use:                "bay",
		SilenceErrors:      true,
		SilenceUsage:       true,
		DisableSuggestions: true,
		// bay completion prints the script of a shell. bay help leaves it out, as it lists only specs.
		CompletionOptions: cobra.CompletionOptions{HiddenDefaultCmd: true},
	}
	root.SetOut(runner.deps.Out)
	root.SetErr(runner.deps.Err)
	opts := &options{}
	for _, opt := range globalOptions {
		addOption(root.PersistentFlags(), opt, opts)
	}
	for _, spec := range specs() {
		cmd := &cobra.Command{Use: spec.usage, Short: spec.desc, Args: spec.checkArgs, DisableFlagsInUseLine: true, Hidden: spec.hidden,
			ValidArgsFunction: runner.completeArgs(spec)}
		for _, opt := range spec.options {
			addOption(cmd.Flags(), opt, opts)
		}
		for name, several := range map[string]bool{"inherit": false, "inherits": true} {
			if cmd.Flags().Lookup(name) != nil {
				// It fails only for a flag that specs registers twice: a bug, not a state of the user
				if err := cmd.RegisterFlagCompletionFunc(name, runner.completeModes(several)); err != nil {
					panic(err)
				}
			}
		}
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			return spec.run(runner, cmd.Context(), opts, args)
		}
		cmd.SetFlagErrorFunc(runner.flagError)
		if spec.name == "help" {
			root.SetHelpCommand(cmd)
		} else {
			root.AddCommand(cmd)
		}
	}
	root.SetFlagErrorFunc(runner.flagError)
	return root
}

// writeDebug writes .bay.env in the root of the worktree of the current directory, or in it when it is in none, and
// says whether it could
func (runner *runner) writeDebug(ctx context.Context, argv []string, code int, message string) bool {
	// The file matters most after Ctrl-C, which cancels ctx: its git calls must still run.
	ctx = context.WithoutCancel(ctx)
	debug := pipeline.Debug{Root: bay.WorktreeRoot(ctx, runner.deps.Cwd, runner.deps.Environ()), State: runner.state}
	// The variables of the stack, as bay env prints them, when the command had one.
	if state, ok := runner.state.(*run.State); ok && state.Cargo.Hangar != nil {
		debug.Vars = func() ([]string, error) {
			vars, err := state.Cargo.Vars(ctx)
			lines := make([]string, 0, len(vars))
			for _, variable := range vars.Shown() {
				lines = append(lines, variable.Name+"="+variable.Value)
			}
			return lines, err
		}
	}
	path, err := debug.Write(argv, code, message)
	if err != nil {
		runner.log.Error(err.Error())
		return false
	}
	if repo, err := bay.FindRepo(ctx, runner.deps.Cwd, runner.deps.Environ()); err == nil {
		if err := repo.Exclude("/" + pipeline.File); err != nil {
			runner.log.Debug(err.Error())
		}
	}
	runner.log.Debug("wrote " + path)
	return true
}
