package cli

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// helpFlags are the arguments that ask for help.
var helpFlags = []string{"-h", "-?", "--help", "-D"}

// debugOn says whether --debug is on: the last of --debug, --no-debug and --skip-debug wins, with any value after
// it, so --no-debug true turns it on.
func debugOn(argv []string) bool {
	enabled := false
	for _, arg := range boolValues(normalize(beforeDash(argv)), globalOptions) {
		name, value, hasValue := strings.Cut(arg, "=")
		if name != "--debug" && name != "--no-debug" && name != "--skip-debug" {
			continue
		}
		switch {
		case hasValue && slices.Contains(boolWords[:4], value):
			enabled = true
		case hasValue && slices.Contains(boolWords[4:], value):
			enabled = false
		default:
			enabled = name == "--debug"
		}
	}
	return enabled
}

// badArgument gives the index of the first argument before -- that is not valid UTF-8, a usage error, or -1.
// The command of exec takes any bytes.
func badArgument(argv []string) int {
	return slices.IndexFunc(beforeDash(argv), func(arg string) bool { return !utf8.ValidString(arg) })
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
	if argv[0] == "help" || !slices.ContainsFunc(beforeDash(argv), func(arg string) bool { return slices.Contains(helpFlags, arg) }) {
		return argv
	}
	if slices.Contains(helpFlags, argv[0]) {
		return []string{"help"}
	}
	return []string{"help", argv[0]}
}

func beforeDash(argv []string) []string {
	if dash := slices.Index(argv, "--"); dash >= 0 {
		return argv[:dash]
	}
	return argv
}

// normalize writes --dry_run as --dry-run, so both spellings work. The value after = stays as given.
func normalize(args []string) []string {
	out := slices.Clone(args)
	for i, arg := range out {
		if strings.HasPrefix(arg, "--") {
			name, value, hasValue := strings.Cut(arg, "=")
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
		arg := args[i]
		if name, ok := boolSwitch(arg, opts); ok && i+1 < len(args) && slices.Contains(boolWords, args[i+1]) {
			out = append(out, "--"+name+"="+args[i+1])
			i++
			continue
		}
		out = append(out, arg)
	}
	return out
}

func boolSwitch(arg string, opts []option) (string, bool) {
	for _, opt := range opts {
		if opt.banner == "" && slices.Contains([]string{"--" + opt.name, "--no-" + opt.name, "--skip-" + opt.name}, arg) {
			return opt.name, true
		}
	}
	return "", false
}
