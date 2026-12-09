package cli

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/emaiax/bay/internal/bay/config"
)

// spec is one bay command: how it is called, what bay help says of it, and what it runs.
type spec struct {
	// name is what the person types. method is the name the error for a wrong number of arguments prints: run_bay
	// for run.
	name, method string
	usage, desc  string
	min, max     int
	// arg is what the shell completes for the arguments.
	arg argKind
	// group is where bay help lists the command, bayCommands unless it says otherwise.
	group group
	// hidden keeps the command out of bay help, as completion is.
	hidden  bool
	options []option
	run     func(runner *runner, ctx context.Context, opts *options, args []string) error
}

// The options of bay dock, bay run and bay reset, which differ only in what they do with the worktree.
var createOptions = []option{
	{name: "inherit", banner: "ID=MODE", desc: "The mode of an ask item"},
	{name: "inherits", banner: "ID=MODE,...", desc: "The modes of ask items, split at commas"},
	{name: "yes", desc: "Answer every question with its default"},
	{name: "dry-run", desc: "Run the checks and print the plan, without creating anything"},
}

// waitOption is the switch of bay run and bay start that waits for the containers, on unless containers.wait: false.
// Its default follows the config, so the shell completes both --wait and --no-wait.
var waitOption = option{name: "wait", forms: []string{"wait", "no-wait"},
	desc: "Wait for the containers to run and pass their healthchecks, on unless containers.wait is false: --no-wait returns once they start"}

// specs are the 19 commands of bay and the hidden shell-init, in a fixed order: they register with Cobra in it, the
// methods notFound searches and the suggestions for a typo follow it, and bay help lists each group in it.
func specs() []spec {
	return []spec{
		{name: "init", usage: "init", desc: "Write a draft config of the repo from docker compose config", run: runInit,
			options: []option{
				{name: "global", desc: "Write ~/.config/bay/<repo>.yaml instead of .bay.yaml"},
				{name: "dry-run", desc: "Print the draft instead of writing it"},
			}},
		{name: "dock", arg: argBranch, usage: "dock BRANCH", desc: "Create the worktree of BRANCH and its Compose project", min: 1, max: 1,
			options: createOptions, run: runDock},
		{name: "undock", arg: argDock, usage: "undock [BRANCH | DOCK]", desc: "Take the Compose project of the worktree down, and the worktree and branch bay dock created",
			max: 1, run: runUndock, options: []option{
				{name: "remove-worktree", plain: true, desc: "Remove the worktree and its branch, even one bay dock did not create"},
				{name: "keep-worktree", plain: true, desc: "Keep the worktree and its branch, even ones bay dock created"},
				{name: "worktree", hidden: true, desc: "The old name of --remove-worktree"},
				{name: "force", desc: "Remove with uncommitted or unpushed work, a broken project, or docks that share from it"},
				{name: "dry-run", desc: "Run the checks and print what would be removed, without removing it"},
			}},
		{name: "run", arg: argBranch, method: "run_bay", usage: "run BRANCH", desc: "bay dock, then start the containers", min: 1, max: 1,
			options: append(slices.Clone(createOptions), waitOption), run: runRun},
		{name: "reset", arg: argDock, usage: "reset [BRANCH | DOCK]", max: 1, run: runReset,
			desc: "Remove the Compose project of a worktree and make it again, asking every mode again",
			options: append(slices.Clone(createOptions), option{name: "keep-volumes",
				desc: "Keep the volumes: rewrite the files, override and state file from the current config"},
				option{name: "hooks", defaultOn: true, desc: "Run the before and after commands of the items, on by default: --skip-hooks runs none"},
				option{name: "force", desc: "Reset with docks that share from it, a failed before.undock command, or a broken project"})},
		{name: "prune", usage: "prune", desc: "Remove the worktrees whose branch is merged",
			options: []option{{name: "yes", desc: "Remove without a question"}}, run: runPrune},
		{name: "link", arg: argDock, usage: "link [BRANCH | DOCK]", desc: "Connect the containers of main in mode share to the network of the worktree",
			max: 1, run: runLink},
		{name: "ls", usage: "ls", desc: "List main and the docked worktrees", run: runLs, options: []option{
			{name: "volumes", desc: "Add the size of the volumes, slow: docker system df reads them all"},
			{name: "modes", desc: "Add the mode of each item"},
			{name: "path", desc: "Add the path of each worktree"},
			{name: "containers", desc: "List the containers of each worktree under its row"},
			{name: "all", desc: "Add the worktrees bay has no state file for"},
		}},
		{name: "switch", arg: argWorktree, usage: "switch [BRANCH | DOCK]", max: 1, run: runSwitch,
			desc:    "Print the path of a worktree, picked from a menu without one, for the function of bay shell-init to cd into",
			options: []option{{name: "all", desc: "List every worktree in the menu, docked or not"}}},
		{name: "shell-init", method: "shell_init", usage: "shell-init SHELL", min: 1, max: 1, hidden: true, run: runShellInit,
			desc: "Print the bay function of bash, zsh or fish, which cds into the path bay switch prints"},
		{name: "env", arg: argDock, usage: "env [BRANCH | DOCK]", desc: "Print the variables of the worktree", max: 1,
			options: []option{{name: "export", desc: "Print one export line for eval"}}, run: runEnv},
		{name: "print-urls", arg: argDock, method: "print_urls", usage: "print-urls [BRANCH | DOCK]", desc: "Print the URLs of the worktree, by service",
			max: 1, run: runPrintURLs},
		{name: "inspect", arg: argDock, usage: "inspect [BRANCH | DOCK]", desc: "Print the state of a docked worktree, or of main and the docks that share from it", max: 1,
			options: []option{{name: "json", desc: "Print the state file as it is, or for main its branch, dock, project, host, path and the docks that share from it"}}, run: runInspect},
		{name: "version", usage: "version", desc: "Print the version of bay", run: runVersion},
		// help takes a second argument, a subcommand, which bay has no use for.
		{name: "help", arg: argCommand, usage: "help [COMMAND]", desc: "Describe available commands or one specific command", max: 2, run: runHelp},
		{name: "start", arg: argDock, group: engineCommands, usage: "start [BRANCH | DOCK]", desc: "Connect the services of main and start the containers of the worktree",
			max: 1, options: []option{waitOption}, run: runStart},
		{name: "stop", arg: argDock, group: engineCommands, usage: "stop [BRANCH | DOCK]", desc: "Stop the containers of the worktree and keep them", max: 1,
			run: runStop},
		{name: "ps", arg: argDock, group: engineCommands, usage: "ps [BRANCH | DOCK]", desc: "List the containers of the worktree, running or not", max: 1,
			options: []option{{name: "share", desc: "Add the containers of main that the worktree uses in mode share"}},
			run:     runPs},
		{name: "events", arg: argDock, group: engineCommands, usage: "events [BRANCH | DOCK]", max: 1, run: runEvents,
			desc: "Print the events of the containers, volumes and networks of the worktree as Docker reports them",
			options: []option{
				{name: "since", banner: "TIME", desc: "Start from TIME, a date or a duration back from now, as docker events takes it"},
				{name: "until", banner: "TIME", desc: "Stop at TIME instead of waiting for more"},
			}},
		{name: "exec", arg: argDock, group: engineCommands, usage: "exec [BRANCH | DOCK] -- COMMAND...", desc: "Run COMMAND in the worktree with its variables", max: 1,
			run: runExec},
	}
}

// find gives the command of exactly that name, or of its method, so print_urls runs too. bay p runs nothing: a
// prefix never picks a command, and bay "" runs nothing: no command has an empty name or method.
func find(name string) (spec, bool) {
	all := specs()
	index := slices.IndexFunc(all, func(command spec) bool { return command.name == name || command.methodName() == name })
	if index < 0 {
		return spec{}, false
	}
	return all[index], true
}

// notFound is the error of a command bay does not have, with the commands it may have meant, looked up among the
// methods, help first, then the commands in the order they are declared.
func notFound(name string) error {
	methods := []string{"help"}
	for _, spec := range specs() {
		if spec.name != "help" && !spec.hidden {
			methods = append(methods, spec.methodName())
		}
	}
	return usageError{fmt.Sprintf("Could not find command %q.", name) + didYouMean(suggest(name, methods))}
}

// checkArgs gives the error for the wrong number of arguments, which names the method of the command.
func (command spec) checkArgs(_ *cobra.Command, args []string) error {
	if len(args) >= command.min && len(args) <= command.max {
		return nil
	}
	method := command.methodName()
	called := "no arguments"
	if len(args) > 0 {
		quoted := make([]string, len(args))
		for i, arg := range args {
			quoted[i] = config.Quote(arg)
		}
		called = "arguments [" + strings.Join(quoted, ", ") + "]"
	}
	return usageError{fmt.Sprintf("ERROR: \"bay %s\" was called with %s\nUsage: \"bay %s\"", method, called, command.usage)}
}

func runVersion(runner *runner, _ context.Context, _ *options, _ []string) error {
	_, err := fmt.Fprintln(runner.deps.Out, version(runner.deps.Release, runner.deps.Revision))
	return err
}

func runHelp(runner *runner, _ context.Context, _ *options, args []string) error {
	if len(args) == 0 {
		return rootHelp(runner.deps.Out, specs(), runner.deps.Width())
	}
	spec, ok := find(args[0])
	if !ok {
		return notFound(args[0])
	}
	return commandHelp(runner.deps.Out, spec)
}

// methodName is the method of the command, its name when it sets none: print_urls for print-urls, dock for dock.
func (command spec) methodName() string { return cmp.Or(command.method, command.name) }
