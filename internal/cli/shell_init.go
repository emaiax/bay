package cli

import (
	"context"
	"fmt"
	"path/filepath"
)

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

func runShellInit(runner *runner, _ context.Context, _ *options, args []string) error {
	var script string
	switch args[0] {
	case "bash", "zsh":
		script = fmt.Sprintf(posixInit, args[0])
	case "fish":
		script = fishInit
	default:
		return takesOneOf("shell-init", initShells)
	}
	_, err := fmt.Fprint(runner.deps.Out, script)
	return err
}
