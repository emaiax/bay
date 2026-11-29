package cli

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/worktree"
)

// argKind is what the shell completes for the arguments of a command.
type argKind int

const (
	argNone     argKind = iota
	argCheckout         // [BRANCH | DOCK]: the docked checkouts
	argBranch           // BRANCH: the branches of the repo
	argCommand          // help: the commands
	argWorktree         // switch: the docked checkouts, then the branch of each undocked worktree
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
func (r *runner) completionArgs(argv []string) []string {
	if argv[0] == "completion" || len(argv) < 3 {
		return argv
	}
	last := len(argv) - 1
	name, words := commandOf(argv[1:])
	s, ok := find(name)
	if !ok {
		return argv
	}
	// A help flag makes helpOf rewrite the line, which drops the word being typed. The word goes here too, or Cobra
	// would complete it as an option.
	if !slices.Equal(helpOf(argv[1:]), argv[1:]) {
		r.refused = true
		return []string{argv[0], name, ""}
	}
	opts := append(slices.Clone(globalOptions), s.options...)
	words = words[:len(words)-1]
	options := words
	dash := slices.Index(words, "--")
	if dash >= 0 {
		options = words[:dash]
	}
	r.refused = dash >= 0 && name != "exec" ||
		slices.ContainsFunc(options, func(a string) bool { return strings.HasPrefix(a, "-") && !known(a, opts) })
	if r.refused {
		return []string{argv[0], name, ""}
	}
	r.afterDash = dash >= 0
	return append(append([]string{argv[0], name}, boolValues(normalize(words), opts)...), argv[last])
}

// known says whether arg is an option of opts, in any spelling bay takes: --dry_run, --no-yes, --yes=false.
func known(arg string, opts []option) bool {
	flag, _, _ := strings.Cut(normalize([]string{arg})[0], "=")
	return slices.ContainsFunc(opts, func(o option) bool {
		return flag == "--"+o.name || o.banner == "" && (flag == "--no-"+o.name || flag == "--skip-"+o.name)
	})
}

// completeArgs completes the arguments of a command from git alone, so a TAB never waits on Docker or the network.
// After the -- of exec, the shell completes the command as it would without bay.
func (r *runner) completeArgs(s spec) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		none := cobra.ShellCompDirectiveNoFileComp
		if r.refused {
			return nil, none
		}
		if r.afterDash {
			return nil, cobra.ShellCompDirectiveDefault
		}
		switch {
		case s.arg == argCommand && len(args) == 0:
			var names []cobra.Completion
			for _, c := range specs() {
				if c.hidden {
					continue
				}
				names = append(names, cobra.CompletionWithDesc(c.name, c.desc))
			}
			return names, none
		case len(args) >= s.max:
			return nil, none
		case s.arg == argCheckout:
			return r.checkouts(cmd.Context(), false), none
		case s.arg == argWorktree:
			return r.checkouts(cmd.Context(), true), none
		case s.arg == argBranch:
			return r.branches(cmd.Context()), none
		}
		return nil, none
	}
}

// checkouts are the branch and the dock of each docked checkout, main first. A detached main has no branch, its dock
// only, while a detached worktree keeps the branch of its state file, which bay still takes. With undocked, the branch
// of each worktree with no state file follows.
func (r *runner) checkouts(ctx context.Context, undocked bool) []cobra.Completion {
	repo, err := worktree.FindRepo(ctx, r.deps.Cwd)
	if err != nil {
		return nil
	}
	checkouts := repo.Checkouts()
	main, err := checkouts.Main(ctx)
	if err != nil {
		return nil
	}
	all, err := checkouts.All(ctx)
	if err != nil {
		return nil
	}
	var out []cobra.Completion
	for _, c := range append([]worktree.Checkout{main}, all...) {
		dock := strconv.Itoa(c.Dock)
		name := c.Branch
		if name != "" {
			out = append(out, cobra.CompletionWithDesc(name, "dock "+dock))
		} else {
			name = "detached " + c.DetachedAt
		}
		out = append(out, cobra.CompletionWithDesc(dock, name))
	}
	if undocked {
		for _, c := range checkouts.Undocked {
			if c.Branch != "" {
				out = append(out, cobra.CompletionWithDesc(c.Branch, "no dock"))
			}
		}
	}
	return out
}

// branches are the local branches and those of origin, by their name on origin, for bay dock and bay run.
func (r *runner) branches(ctx context.Context) []cobra.Completion {
	repo, err := worktree.FindRepo(ctx, r.deps.Cwd)
	if err != nil {
		return nil
	}
	refs, err := worktree.NewGit(repo.Main).Read(ctx, "for-each-ref", "--format=%(refname)",
		"refs/heads", "refs/remotes/origin")
	if err != nil {
		return nil
	}
	var out []cobra.Completion
	seen := map[string]bool{"HEAD": true}
	for _, ref := range strings.Fields(refs) {
		name, ok := strings.CutPrefix(ref, "refs/heads/")
		if !ok {
			name = strings.TrimPrefix(ref, "refs/remotes/origin/")
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// completeModes gives <id>=<mode> for each mode of each ask item of the config. With several, after the comma of
// --inherits, each one keeps what comes before it.
func (r *runner) completeModes(several bool) cobra.CompletionFunc {
	return func(cmd *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		directive := cobra.ShellCompDirectiveNoFileComp
		repo, err := worktree.FindRepo(cmd.Context(), r.deps.Cwd)
		if err != nil {
			return nil, directive
		}
		cfg, err := config.For(repo.Main, r.deps.Home)
		if err != nil {
			return nil, directive
		}
		prefix := ""
		if i := strings.LastIndex(toComplete, ","); several && i >= 0 {
			prefix = toComplete[:i+1]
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
