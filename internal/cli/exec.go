package cli

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"syscall"
	"unicode"
)

// runExec replaces bay with the command after --, in the worktree and with its variables. It returns only when the
// command cannot start.
func runExec(runner *runner, ctx context.Context, opts *options, args []string) error {
	cargo, err := runner.cargo(ctx, opts, args)
	if err != nil {
		return err
	}
	vars, err := cargo.Vars(ctx)
	if err != nil {
		return err
	}
	environ := cargo.Environ(vars)
	pathVar := ""
	for _, entry := range environ {
		if value, ok := strings.CutPrefix(entry, "PATH="); ok {
			pathVar = value
		}
	}
	argv := execArgv(runner.command)
	if len(argv) == 0 {
		return errors.New(runner.command[0] + ": " + strerror(syscall.ENOENT) + " - ")
	}
	replace := runner.deps.Exec
	if replace == nil {
		replace = execIn
	}
	path, err := lookPath(argv[0], pathVar)
	if err == nil {
		err = replace(path, argv, environ, cargo.Dock.Path)
		// As execvp: a file with no #! line runs with sh.
		if errors.Is(err, syscall.ENOEXEC) {
			err = replace("/bin/sh", append([]string{"sh", path}, argv[1:]...), environ, cargo.Dock.Path)
		}
	}
	// The error names the directory for a failed chdir, the whole string for the shell form, else the program.
	name := argv[0]
	var pathErr *os.PathError
	switch {
	case errors.As(err, &pathErr) && pathErr.Op == "chdir":
		name = pathErr.Path
	case len(runner.command) == 1 && argv[0] == "/bin/sh":
		name = runner.command[0]
	}
	if errno, ok := errors.AsType[syscall.Errno](err); ok {
		return errors.New(runner.command[0] + ": " + strerror(errno) + " - " + name)
	}
	return err
}

func execIn(path string, argv, env []string, dir string) error {
	if err := os.Chdir(dir); err != nil {
		return err
	}
	return syscall.Exec(path, argv, env)
}

// lookPath finds name in the PATH of the command, as execvp does: a name with a slash is a path.
func lookPath(name, path string) (string, error) {
	if strings.Contains(name, "/") {
		return name, nil
	}
	for dir := range strings.SplitSeq(path, ":") {
		if dir == "" {
			dir = "."
		}
		file := dir + "/" + name
		// access(X_OK), as execvp: a file this user cannot run leaves the search to the next directory.
		if info, err := os.Stat(file); err == nil && info.Mode().IsRegular() && syscall.Access(file, 1) == nil {
			return file, nil
		}
	}
	return "", syscall.ENOENT
}

// strerror is the message of errno as C gives it, with a capital: No such file or directory.
func strerror(errno syscall.Errno) string {
	message := []rune(errno.Error())
	message[0] = unicode.ToUpper(message[0])
	return string(message)
}

// shellMeta and shellWords decide that a single string runs with /bin/sh: it holds a metacharacter or starts with
// a shell word.
const shellMeta = "*?{}[]<>()~&|\\$;'`\"\n#"

var shellWords = []string{"case", "do", "done", "elif", "else", "esac", "fi", "for", "if", "in", "then", "until",
	"while", "!", ".", ":", "break", "continue", "eval", "exec", "exit", "export", "readonly", "return", "set",
	"shift", "times", "trap", "unset"}

// execArgv gives the argv bay exec runs: a single string goes to /bin/sh when it needs a shell, and is split on
// spaces and tabs otherwise, none for a blank one. Two or more strings run as they are.
func execArgv(command []string) []string {
	if len(command) != 1 {
		return command
	}
	words := strings.FieldsFunc(command[0], func(char rune) bool { return char == ' ' || char == '\t' })
	if len(words) == 0 {
		return nil
	}
	// A = in the first word sets a variable, unless a / comes before it: bin/x=y is a path.
	first, _, _ := strings.Cut(words[0], "/")
	if strings.ContainsAny(command[0], shellMeta) || slices.Contains(shellWords, words[0]) || strings.Contains(first, "=") {
		return []string{"/bin/sh", "-c", command[0]}
	}
	return words
}
