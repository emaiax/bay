// Package cli is how bay talks to the person: the commands, their flags and help, the exit codes, and the log.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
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

// Version is the version bay prints: the release, v0.0.0 without one, then +<revision> when the commit is known.
func Version(release, revision string) string {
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

func (e usageError) Error() string { return e.message }

// abortedError is a command or prompt cancelled by Ctrl-C. It exits 130.
type abortedError struct{ message string }

func (e abortedError) Error() string { return e.message }

// helpFlags are the arguments that ask for help.
var helpFlags = []string{"-h", "-?", "--help", "-D"}

// Run runs one command and returns its exit code: 0 for success, 1 for an error, 2 for wrong usage or an invalid
// config. With --debug, .bay.env gets written at the end, after an error too.
func Run(ctx context.Context, argv []string, deps Deps) int {
	debug := badArgument(argv) < 0 && !completing(argv) && debugOn(argv)
	log := NewLog(deps.Out, deps.Err, "info", debug, deps.Env["NO_COLOR"] == "")
	if debug {
		log.Level = "debug"
	}
	r := &runner{deps: deps, log: log}
	code, message := r.execute(ctx, argv)
	if debug {
		r.writeDebug(ctx, argv, code, message)
	}
	return code
}

// debugOn says whether --debug is on: the last of --debug, --no-debug and --skip-debug wins, with any value after
// it, so --no-debug true turns it on.
func debugOn(argv []string) bool {
	on := false
	for _, arg := range boolValues(normalize(beforeDash(argv)), globalOptions) {
		name, value, hasValue := strings.Cut(arg, "=")
		if name != "--debug" && name != "--no-debug" && name != "--skip-debug" {
			continue
		}
		switch {
		case hasValue && slices.Contains(boolWords[:4], value):
			on = true
		case hasValue && slices.Contains(boolWords[4:], value):
			on = false
		default:
			on = name == "--debug"
		}
	}
	return on
}

// badArgument gives the index of the first argument before -- that is not valid UTF-8, a usage error, or -1.
// The command of exec takes any bytes.
func badArgument(argv []string) int {
	return slices.IndexFunc(beforeDash(argv), func(arg string) bool { return !utf8.ValidString(arg) })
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
	state any
	ws    *bay.Workspace
	// afterDash says the word to complete comes after the -- of exec.
	afterDash bool
	// refused says bay would refuse the line to complete, so it completes nothing.
	refused bool
}

func (r *runner) execute(ctx context.Context, argv []string) (int, string) {
	if len(argv) == 0 {
		if err := rootHelp(r.deps.Err, specs(), r.deps.Width()); err != nil {
			return 1, err.Error()
		}
		return 2, ""
	}
	err := r.dispatch(ctx, argv)
	switch {
	case err == nil:
		// The tree of the steps ends with the time of each phase.
		r.log.Close()
		return 0, ""
	case errors.Is(err, errPruneFailed):
		r.log.Close()
		return 1, ""
	case errors.Is(err, syscall.EPIPE):
		// The reader closed stdout, as head does: the output is cut short, so it fails, with nothing to say.
		return 1, err.Error()
	}
	if r.log.held {
		// The URLs failed after the steps ended: the time still ends the tree, before the error.
		r.log.Close()
	}
	r.log.Error(err.Error())
	code := ExitCode(err)
	if code == 1 && errors.Is(ctx.Err(), context.Canceled) {
		code = 130
	}
	return code, err.Error()
}

// ExitCode is the exit code of the error a command returned.
func ExitCode(err error) int {
	var usage usageError
	var cfg config.Error
	var ambiguous worktree.AmbiguousError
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

func (r *runner) dispatch(ctx context.Context, argv []string) error {
	if bad := badArgument(argv); bad >= 0 {
		return usageError{fmt.Sprintf("argument %d is not valid UTF-8", bad+1)}
	}
	// A command line to complete holds what the person typed so far, --help and -- too.
	if completing(argv) {
		if argv[0] == "completion" && (len(argv) < 2 || !slices.Contains(shells, argv[1])) {
			return takesOneOf("completion", shells)
		}
		root := r.root()
		root.SetArgs(r.completionArgs(argv))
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
		args, r.command = args[:split], args[split+1:]
	}
	if slices.Contains(args, "--") {
		return usageError{"unknown option --"}
	}
	spec, ok := find(name)
	if !ok {
		return notFound(name)
	}
	r.args = boolValues(normalize(args), append(slices.Clone(globalOptions), spec.options...))
	root := r.root()
	root.SetArgs(append([]string{spec.name}, r.args...))
	_, err := root.ExecuteContextC(ctx)
	return err
}

// commandOf gives the command bay runs for argv and its arguments. A help flag runs help, through helpOf, and so does a
// first argument that is an option, with every argument, as the default command. --version names version.
func commandOf(argv []string) (string, []string) {
	argv = helpOf(argv)
	switch {
	case argv[0] == "--version":
		return "version", argv[1:]
	case strings.HasPrefix(argv[0], "-"):
		return "help", argv
	}
	return argv[0], argv[1:]
}

// helpOf turns bay <command> --help into bay help <command>. A --help after the -- of exec belongs to the command.
func helpOf(argv []string) []string {
	if argv[0] == "help" || !slices.ContainsFunc(beforeDash(argv), func(a string) bool { return slices.Contains(helpFlags, a) }) {
		return argv
	}
	if slices.Contains(helpFlags, argv[0]) {
		return []string{"help"}
	}
	return []string{"help", argv[0]}
}

func beforeDash(argv []string) []string {
	if i := slices.Index(argv, "--"); i >= 0 {
		return argv[:i]
	}
	return argv
}

// normalize writes --dry_run as --dry-run, so both spellings work. The value after = stays as given.
func normalize(args []string) []string {
	out := slices.Clone(args)
	for i, a := range out {
		if strings.HasPrefix(a, "--") {
			name, value, hasValue := strings.Cut(a, "=")
			out[i] = strings.ReplaceAll(name, "_", "-")
			if hasValue {
				out[i] += "=" + value
			}
		}
	}
	return out
}

// boolWords are the words taken as the value of a boolean switch given right after it: true first, then false.
var boolWords = []string{"true", "TRUE", "t", "T", "false", "FALSE", "f", "F"}

// boolValues joins a boolean switch and a true or false word after it, as in `--yes false`. The word is the value
// of the option whatever the form, so --no-yes true sets yes.
func boolValues(args []string, opts []option) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if name, ok := boolSwitch(a, opts); ok && i+1 < len(args) && slices.Contains(boolWords, args[i+1]) {
			out = append(out, "--"+name+"="+args[i+1])
			i++
			continue
		}
		out = append(out, a)
	}
	return out
}

func boolSwitch(arg string, opts []option) (string, bool) {
	for _, o := range opts {
		if o.banner == "" && slices.Contains([]string{"--" + o.name, "--no-" + o.name, "--skip-" + o.name}, arg) {
			return o.name, true
		}
	}
	return "", false
}

// root builds the Cobra command of this run. bay chooses the command and prints help itself, so Cobra only parses the
// flags of that command and checks its arguments.
func (r *runner) root() *cobra.Command {
	root := &cobra.Command{
		Use:                "bay",
		SilenceErrors:      true,
		SilenceUsage:       true,
		DisableSuggestions: true,
		// bay completion prints the script of a shell. bay help leaves it out, as it lists only specs.
		CompletionOptions: cobra.CompletionOptions{HiddenDefaultCmd: true},
	}
	root.SetOut(r.deps.Out)
	root.SetErr(r.deps.Err)
	opts := &options{}
	for _, o := range globalOptions {
		addOption(root.PersistentFlags(), o, opts)
	}
	for _, s := range specs() {
		cmd := &cobra.Command{Use: s.usage, Short: s.desc, Args: s.checkArgs, DisableFlagsInUseLine: true, Hidden: s.hidden,
			ValidArgsFunction: r.completeArgs(s)}
		for _, o := range s.options {
			addOption(cmd.Flags(), o, opts)
		}
		for name, several := range map[string]bool{"inherit": false, "inherits": true} {
			if cmd.Flags().Lookup(name) != nil {
				_ = cmd.RegisterFlagCompletionFunc(name, r.completeModes(several))
			}
		}
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			return s.run(r, cmd.Context(), opts, args)
		}
		cmd.SetFlagErrorFunc(r.flagError)
		if s.name == "help" {
			root.SetHelpCommand(cmd)
		} else {
			root.AddCommand(cmd)
		}
	}
	root.SetFlagErrorFunc(r.flagError)
	return root
}

// options holds the flags of the command that runs.
type options struct {
	bools   map[string]bool
	strings map[string][]string
}

// on says whether a switch that is on by default stays on: only its --no- or --skip- form, or a false value, turns it
// off. The other switches are off until given.
func on(opts *options, name string) bool {
	v, given := opts.bools[name]
	return !given || v
}

// addOption adds a flag and, for a boolean, its --no- and --skip- forms, which set it to false. The last one given wins.
func addOption(flags *pflag.FlagSet, o option, opts *options) {
	if o.banner != "" {
		if opts.strings == nil {
			opts.strings = map[string][]string{}
		}
		flags.Var(&stringsValue{opts.strings, o.name}, o.name, o.desc)
		return
	}
	if opts.bools == nil {
		opts.bools = map[string]bool{}
	}
	shown := o.forms
	switch {
	case o.hidden:
		shown = []string{}
	case shown != nil:
	case o.defaultOn:
		shown = []string{"skip-" + o.name}
	default:
		shown = []string{o.name}
	}
	for name, on := range map[string]bool{o.name: true, "no-" + o.name: false, "skip-" + o.name: false} {
		flags.Var(&switchValue{opts.bools, o.name, on}, name, o.desc)
		flag := flags.Lookup(name)
		// The shell completes only the shown forms: bay help prints its own list, so Hidden changes nothing else.
		flag.NoOptDefVal, flag.Hidden = noValue, !slices.Contains(shown, name)
	}
}

// noValue is what Cobra passes for a switch given with no value.
const noValue = "\x00"

// switchValue sets one boolean option: on for --name, off for --no-name and --skip-name. A value takes over in either
// form, so --no-yes=true is yes, and only the words of boolWords are values.
type switchValue struct {
	values map[string]bool
	name   string
	on     bool
}

func (v *switchValue) Set(s string) error {
	switch {
	case s == noValue:
		v.values[v.name] = v.on
	case slices.Contains(boolWords[:4], s):
		v.values[v.name] = true
	case slices.Contains(boolWords[4:], s):
		v.values[v.name] = false
	default:
		return errors.New("not true or false")
	}
	return nil
}

func (v *switchValue) String() string   { return "" }
func (v *switchValue) Type() string     { return "bool" }
func (v *switchValue) IsBoolFlag() bool { return true }

// stringsValue collects each value of a string option, without splitting at commas.
type stringsValue struct {
	values map[string][]string
	name   string
}

func (v *stringsValue) Set(s string) error {
	v.values[v.name] = append(v.values[v.name], s)
	return nil
}

func (v *stringsValue) String() string { return "" }
func (v *stringsValue) Type() string   { return "string" }

// flagError gives the usage error of a flag Cobra could not parse. An unknown one lists every unknown switch.
func (r *runner) flagError(cmd *cobra.Command, err error) error {
	if _, ok := errors.AsType[*pflag.NotExistError](err); !ok {
		if noValue, ok := errors.AsType[*pflag.ValueRequiredError](err); ok {
			return usageError{fmt.Sprintf("No value provided for option '--%s'", noValue.GetFlag().Name)}
		}
		if badValue, ok := errors.AsType[*pflag.InvalidValueError](err); ok {
			return usageError{fmt.Sprintf("Expected true or false for option '--%s', got %q", badValue.GetFlag().Name, badValue.GetValue())}
		}
		return usageError{err.Error()}
	}
	var unknown []string
	for _, a := range r.args {
		name, _, _ := strings.Cut(a, "=")
		if !strings.HasPrefix(name, "-") || name == "-" {
			continue
		}
		long := strings.TrimLeft(name, "-")
		if strings.HasPrefix(name, "--") && cmd.Flags().Lookup(long) != nil {
			continue
		}
		unknown = append(unknown, config.Quote(name))
	}
	return usageError{"Unknown switches " + strings.Join(unknown, ", ")}
}

// writeDebug writes .bay.env in the root of the checkout of the current directory, or in it when it is in none.
func (r *runner) writeDebug(ctx context.Context, argv []string, code int, message string) {
	// The file matters most after Ctrl-C, which cancels ctx: its git calls must still run.
	ctx = context.WithoutCancel(ctx)
	root, ok := worktree.Toplevel(ctx, r.deps.Cwd)
	if !ok {
		root = r.deps.Cwd
	}
	debug := pipeline.Debug{Root: root, State: r.state}
	// The variables of the stack, as bay env prints them, when the command had one.
	if st, ok := r.state.(*bay.State); ok && st.Stack.Workspace != nil {
		debug.Vars = func() ([]string, error) {
			vars, err := st.Stack.Vars(ctx)
			lines := make([]string, 0, len(vars))
			for _, v := range vars.Shown() {
				lines = append(lines, v.Name+"="+v.Value)
			}
			return lines, err
		}
	}
	path, err := debug.Write(argv, code, message)
	if err != nil {
		r.log.Error(err.Error())
		return
	}
	if repo, err := worktree.FindRepo(ctx, r.deps.Cwd); err == nil {
		if err := repo.Exclude("/" + pipeline.File); err != nil {
			r.log.Debug(err.Error())
		}
	}
	r.log.Debug("wrote " + path)
}
