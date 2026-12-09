package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/charmbracelet/huh"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/worktree"
)

// runSwitch prints the path of a checkout for the function of shell-init to cd into: a command cannot change the
// directory of its shell. It reads git and the state files only, so the menu opens at once.
func runSwitch(r *runner, ctx context.Context, opts *options, args []string) error {
	repo, err := worktree.FindRepo(ctx, r.deps.Cwd)
	if err != nil {
		return bay.Error{Message: err.Error()}
	}
	checkouts := repo.Checkouts()
	var path string
	switch {
	case len(args) > 0:
		if path, err = findCheckout(ctx, checkouts, args[0], r.deps.Cwd); err != nil {
			return err
		}
	case !inputTerminal(r.deps.In):
		return usageError{"bay switch needs a branch or a dock when stdin is not a terminal"}
	default:
		if path, err = r.pickCheckout(ctx, checkouts, opts.bools["all"]); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(r.deps.Out, path); err != nil {
		return err
	}
	if isTerminal(r.deps.Out) {
		r.log.Info("bay switch prints the path. Run " + loadLine(r.deps.Env["SHELL"]) + " in your shell rc to cd there")
	}
	return nil
}

// findCheckout gives the path of a checkout as every command finds one, or of the undocked worktree of that branch,
// which the other commands have no use for.
func findCheckout(ctx context.Context, checkouts *worktree.Checkouts, arg, cwd string) (string, error) {
	checkout, err := checkouts.Find(ctx, arg, cwd)
	if ambiguous := (worktree.AmbiguousError{}); errors.As(err, &ambiguous) {
		return "", ambiguous
	}
	if err == nil {
		return checkout.Path, nil
	}
	// Find of a branch lists the worktrees, which fills Undocked. An empty arg names the checkout of cwd, never a
	// detached worktree, whose branch is empty too.
	if arg != "" {
		if i := slices.IndexFunc(checkouts.Undocked, func(c worktree.Checkout) bool { return c.Branch == arg }); i >= 0 {
			return checkouts.Undocked[i].Path, nil
		}
	}
	return "", bay.Error{Message: err.Error()}
}

// pickCheckout asks for a checkout in a menu drawn on stderr, with the cursor on the checkout of cwd.
func (r *runner) pickCheckout(ctx context.Context, checkouts *worktree.Checkouts, all bool) (string, error) {
	var home *string
	if h, ok := r.deps.Env["HOME"]; ok {
		home = &h
	}
	labels, paths, err := switchChoices(ctx, checkouts, all, home)
	if err != nil {
		return "", bay.Error{Message: err.Error()}
	}
	choices := make([]huh.Option[string], len(paths))
	for i := range paths {
		choices[i] = huh.NewOption(labels[i], paths[i])
	}
	path := worktree.Current(ctx, r.deps.Cwd)
	field := huh.NewSelect[string]().Title("Switch to").Options(choices...).Value(&path)
	return path, ask(r.deps.In, r.deps.Err, "switch", field)
}

// switchChoices gives a line and a path per checkout of the menu: main and the docked worktrees by dock, then with all
// the undocked ones by branch. A line has the dock, the branch and the path with ~, as bay ls --path prints them.
func switchChoices(ctx context.Context, checkouts *worktree.Checkouts, all bool, home *string) ([]string, []string, error) {
	main, err := checkouts.Main(ctx)
	if err != nil {
		return nil, nil, err
	}
	docked, err := checkouts.All(ctx)
	if err != nil {
		return nil, nil, err
	}
	list := append([]worktree.Checkout{main}, docked...)
	if all {
		list = append(list, checkouts.Undocked...)
	}
	sortCheckouts(list)
	rows := make([][]string, len(list))
	paths := make([]string, len(list))
	for i, c := range list {
		dock, branch := "-", branchCell(c)
		switch {
		case c.Main():
			dock, branch = "main", branch+" (main)"
		case c.Docked():
			dock = strconv.Itoa(c.Dock)
		}
		rows[i], paths[i] = []string{dock, branch, tilde(c.Path, home)}, c.Path
	}
	return Table(rows), paths, nil
}

// sortCheckouts puts the docked checkouts first by dock, then the others by branch, the detached ones last by folder.
func sortCheckouts(checkouts []worktree.Checkout) {
	slices.SortStableFunc(checkouts, func(a, b worktree.Checkout) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(detached(a), detached(b)), cmp.Compare(a.Branch, b.Branch),
			cmp.Compare(filepath.Base(a.Path), filepath.Base(b.Path)), cmp.Compare(a.Path, b.Path))
	})
}

// loadLine is the line of the shell rc that loads the function of bay shell-init, for the shell of $SHELL: zsh when
// bay has no function for it.
func loadLine(shell string) string {
	switch filepath.Base(shell) {
	case "fish":
		return "bay shell-init fish | source"
	case "bash":
		return `eval "$(bay shell-init bash)"`
	}
	return `eval "$(bay shell-init zsh)"`
}

// initShells are the shells bay shell-init writes a function for.
var initShells = []string{"bash", "zsh", "fish"}

// posixInit is the function of bash and zsh. It cds only into a directory, so the help of bay switch --help prints.
const posixInit = `# bay switch prints a path, and this function cds there. After bay undock or bay prune removes the
# worktree the shell is in, it cds to main.
# Load it with eval "$(bay shell-init %s)" in the shell rc.
bay() {
  if [ "$1" = undock ] || [ "$1" = prune ]; then
    local main rc
    main="$(command bay switch 0 2>/dev/null)"
    if [ -d "$main" ]; then
      BAY_SHELL_INIT=1 command bay "$@"
    else
      command bay "$@"
    fi
    rc=$?
    if [ ! -d "$PWD" ] && [ -d "$main" ]; then
      cd -- "$main"
    fi
    return $rc
  elif [ "$1" = switch ]; then
    local out
    out="$(command bay "$@")" || return
    if [ -d "$out" ]; then
      cd -- "$out"
    elif [ -n "$out" ]; then
      printf '%%s\n' "$out"
    fi
  else
    command bay "$@"
  fi
}
`

const fishInit = `# bay switch prints a path, and this function cds there. After bay undock or bay prune removes the
# worktree the shell is in, it cds to main.
# Load it with bay shell-init fish | source in config.fish.
function bay
    if test (count $argv) -gt 0; and contains -- "$argv[1]" undock prune
        set -l main (command bay switch 0 2>/dev/null)
        if test (count $main) -eq 1; and test -d "$main[1]"
            env BAY_SHELL_INIT=1 bay $argv
        else
            set main
            command bay $argv
        end
        set -l rc $status
        if not test -d "$PWD"; and test (count $main) -eq 1
            cd $main[1]
        end
        return $rc
    else if test (count $argv) -gt 0; and test "$argv[1]" = switch
        set -l out (command bay $argv); or return
        if test (count $out) -eq 1; and test -d "$out[1]"
            cd $out[1]
        else if test (count $out) -gt 0
            printf '%s\n' $out
        end
    else
        command bay $argv
    end
end
`

func runShellInit(r *runner, _ context.Context, _ *options, args []string) error {
	var script string
	switch args[0] {
	case "bash", "zsh":
		script = fmt.Sprintf(posixInit, args[0])
	case "fish":
		script = fishInit
	default:
		return takesOneOf("shell-init", initShells)
	}
	_, err := fmt.Fprint(r.deps.Out, script)
	return err
}
