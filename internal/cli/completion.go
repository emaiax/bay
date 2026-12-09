package cli

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/config"
)

// argKind is what the shell completes for the arguments of a command.
type argKind int

const (
	argNone     argKind = iota
	argDock             // [BRANCH | DOCK]: the docks
	argBranch           // BRANCH: the branches of the repo
	argCommand          // help: the commands
	argWorktree         // switch: the docks, then the branch of each undocked worktree
)

// shells are the shells bay completion writes a script for.
var shells = []string{"bash", "zsh", "fish", "powershell"}

// takesOneOf is the usage error of a command given a shell it has nothing for.
func takesOneOf(command string, list []string) error {
	return usageError{command + " takes one of " + strings.Join(list, ", ")}
}

// completing says whether argv asks for a completion script or for the completions of a command line. Both go to
// Cobra with every command registered, which bay dispatch otherwise skips.
func completing(argv []string) bool {
	return len(argv) > 0 &&
		slices.Contains([]string{"completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd}, argv[0])
}

// completionArgs reads the line to complete as dispatch reads a command line, through commandOf, --dry_run and --yes
// false too. A line bay would refuse, with an unknown option or a -- outside exec, completes nothing. The word being
// typed stays as it is.
func (runner *runner) completionArgs(argv []string) []string {
	if argv[0] == "completion" || len(argv) < 3 {
		return argv
	}
	last := len(argv) - 1
	name, words := commandOf(argv[1:])
	spec, ok := find(name)
	if !ok {
		return argv
	}
	// A help flag makes helpOf rewrite the line, which drops the word being typed. The word goes here too, or Cobra
	// would complete it as an option.
	if !slices.Equal(helpOf(argv[1:]), argv[1:]) {
		runner.refused = true
		return []string{argv[0], name, ""}
	}
	opts := append(slices.Clone(globalOptions), spec.options...)
	words = words[:len(words)-1]
	options := words
	dash := slices.Index(words, "--")
	if dash >= 0 {
		options = words[:dash]
	}
	runner.refused = dash >= 0 && name != "exec" ||
		slices.ContainsFunc(options, func(arg string) bool { return strings.HasPrefix(arg, "-") && !known(arg, opts) })
	if runner.refused {
		return []string{argv[0], name, ""}
	}
	runner.afterDash = dash >= 0
	return append(append([]string{argv[0], name}, boolValues(normalize(words), opts)...), argv[last])
}

// known says whether arg is an option of opts, in any spelling bay takes: --dry_run, --no-yes, --yes=false.
func known(arg string, opts []option) bool {
	flag, _, _ := strings.Cut(normalize([]string{arg})[0], "=")
	return slices.ContainsFunc(opts, func(opt option) bool {
		return flag == "--"+opt.name || opt.banner == "" && (flag == "--no-"+opt.name || flag == "--skip-"+opt.name)
	})
}

// completeArgs completes the arguments of a command from git alone, so a TAB never waits on Docker or the network.
// After the -- of exec, the shell completes the command as it would without bay.
func (runner *runner) completeArgs(command spec) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		none := cobra.ShellCompDirectiveNoFileComp
		if runner.refused {
			return nil, none
		}
		if runner.afterDash {
			return nil, cobra.ShellCompDirectiveDefault
		}
		switch {
		case command.arg == argCommand && len(args) == 0:
			var names []cobra.Completion
			for _, spec := range specs() {
				if spec.hidden {
					continue
				}
				names = append(names, cobra.CompletionWithDesc(spec.name, spec.desc))
			}
			return names, none
		case len(args) >= command.max:
			return nil, none
		case command.arg == argDock:
			return runner.docks(cmd.Context(), false), none
		case command.arg == argWorktree:
			return runner.docks(cmd.Context(), true), none
		case command.arg == argBranch:
			return runner.branches(cmd.Context()), none
		}
		return nil, none
	}
}

// docks are the branch and the slot of each dock, main first. A detached main has only its slot, while a detached
// dock keeps the branch of its state file, which bay still takes. With undocked, the branch of each worktree with no
// state file follows
func (runner *runner) docks(ctx context.Context, undocked bool) []cobra.Completion {
	repo, err := bay.FindRepo(ctx, runner.deps.Cwd, runner.deps.Environ())
	if err != nil {
		return nil
	}
	docks, worktrees, err := repo.AllDocks(ctx, undocked)
	if err != nil {
		return nil
	}
	var out []cobra.Completion
	for _, docked := range docks {
		dock := strconv.Itoa(docked.Slot)
		name := docked.Branch
		if name != "" {
			out = append(out, cobra.CompletionWithDesc(name, "dock "+dock))
		} else {
			name = "detached " + docked.DetachedAt()
		}
		out = append(out, cobra.CompletionWithDesc(dock, name))
	}
	for _, worktree := range worktrees {
		if worktree.Branch != "" {
			out = append(out, cobra.CompletionWithDesc(worktree.Branch, "no dock"))
		}
	}
	return out
}

// branches are the local branches and those of origin, by their name on origin, for bay dock and bay run.
func (runner *runner) branches(ctx context.Context) []cobra.Completion {
	repo, err := bay.FindRepo(ctx, runner.deps.Cwd, runner.deps.Environ())
	if err != nil {
		return nil
	}
	names, err := repo.Branches(ctx)
	if err != nil {
		return nil
	}
	return names
}

// completeModes gives <id>=<mode> for each mode of each ask item of the config. With several, after the comma of
// --inherits, each one keeps what comes before it.
func (runner *runner) completeModes(several bool) cobra.CompletionFunc {
	return func(cmd *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		directive := cobra.ShellCompDirectiveNoFileComp
		repo, err := bay.FindRepo(cmd.Context(), runner.deps.Cwd, runner.deps.Environ())
		if err != nil {
			return nil, directive
		}
		cfg, err := config.For(repo.MainPath, runner.deps.Home)
		if err != nil {
			return nil, directive
		}
		prefix := ""
		if comma := strings.LastIndex(toComplete, ","); several && comma >= 0 {
			prefix = toComplete[:comma+1]
		}
		var out []cobra.Completion
		for _, item := range cfg.Cargo {
			for _, mode := range item.Ask {
				out = append(out, prefix+item.ID+"="+mode)
			}
		}
		if several {
			directive |= cobra.ShellCompDirectiveNoSpace
		}
		return out, directive
	}
}
