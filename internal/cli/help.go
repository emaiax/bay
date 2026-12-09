package cli

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"
)

// option is a flag as bay help lists it. A boolean takes --no-<name> and --skip-<name> too; a banner makes a string
// flag that takes a value each time it is given.
type option struct {
	name, desc, banner string
	// defaultOn is a switch that is on until --no- or --skip- turns it off, so the shell completes only --skip-.
	defaultOn bool
	// forms are the forms the shell completes, without --, when not the one that defaultOn picks.
	forms []string
	// plain is a switch that bay help lists with no negation, as force. hidden keeps an old name out of bay help and
	// out of what the shell completes, while bay still takes it.
	plain, hidden bool
}

// usage is the option as bay help prints it, with no negation for force.
func (opt option) usage() string {
	switch {
	case opt.banner != "":
		return "[--" + opt.name + "=" + opt.banner + "]"
	case opt.name == "force" || opt.plain:
		return "[--" + opt.name + "]"
	}
	return fmt.Sprintf("[--%s], [--no-%s], [--skip-%s]", opt.name, opt.name, opt.name)
}

// globalOptions are the options of every command: how much it logs.
var globalOptions = []option{
	{name: "verbose", desc: "Log each engine command, cargo command and compose up line, over verbosity"},
	{name: "quiet", desc: "Log only errors, in place of verbosity"},
	{name: "debug", desc: "Log as --verbose with the level of each line, and write .bay.env"},
}

// Usage holds the first commands to try, which bay help prints after the list of commands.
var Usage = [][2]string{
	{"bay dock feat/warp-drive", "Create the worktree of feat/warp-drive and its stack, containers down"},
	{"bay run feat/warp-drive", "The same, then start the containers"},
	{"bay ls", "List main and the worktrees, by dock"},
	{"bay start", "Start the stack of the worktree of the current directory"},
	{"bay env --export", "Print its variables as one export line for eval"},
	{"bay stop", "Stop its containers and keep them"},
	{"bay undock feat/warp-drive", "Remove the stack, and the worktree and branch bay dock created"},
}

// group is a block of bay help: bayCommands, what bay does on its own, or engineCommands, what runs the containers of
// one worktree.
type group int

const (
	bayCommands group = iota
	engineCommands
	groups
)

// groupTitles has a title for each group, "" for one without, which bay help still lists.
var groupTitles = [groups]string{bayCommands: "Bay commands", engineCommands: "Engine commands"}

// rootHelp is bay help with no command: each group of commands that has one, in the order of specs, cut to the width
// of the terminal and in one column, the options of every command, then Usage.
func rootHelp(writer io.Writer, commands []spec, width int) error {
	var lists [groups][][2]string
	widest := 0
	for _, spec := range commands {
		if spec.hidden {
			continue
		}
		lists[spec.group] = append(lists[spec.group], [2]string{"bay " + spec.usage, "# " + spec.desc})
		widest = max(widest, utf8.RuneCountInString("bay "+spec.usage))
	}
	var builder strings.Builder
	for group, list := range lists {
		if len(list) == 0 {
			continue
		}
		if builder.Len() > 0 {
			builder.WriteString("\n")
		}
		builder.WriteString(cmp.Or(groupTitles[group], "Commands") + ":\n")
		table(&builder, list, width, widest)
	}
	builder.WriteString("\nOptions:\n")
	table(&builder, optionRows(globalOptions), 0, 0)
	builder.WriteString("\nUsage:\n")
	var usage [][2]string
	for _, entry := range Usage {
		usage = append(usage, [2]string{entry[0], "# " + entry[1]})
	}
	table(&builder, usage, 0, 0)
	_, err := io.WriteString(writer, builder.String())
	return err
}

// commandHelp is bay help <command>: its usage, its options then those of every command, and what it does.
func commandHelp(writer io.Writer, command spec) error {
	var builder strings.Builder
	builder.WriteString("Usage:\n  bay " + command.usage + "\n\nOptions:\n")
	table(&builder, optionRows(append(slices.Clone(command.options), globalOptions...)), 0, 0)
	builder.WriteString("\n" + command.desc + "\n")
	_, err := io.WriteString(writer, builder.String())
	return err
}

func optionRows(options []option) [][2]string {
	var rows [][2]string
	for _, opt := range options {
		if !opt.hidden {
			rows = append(rows, [2]string{opt.usage(), "# " + opt.desc})
		}
	}
	return rows
}

// table prints rows of two columns indented by two spaces, the first one at least widest wide. A width over 0 cuts a
// row longer than it to width minus the indent, ending in "...".
func table(builder *strings.Builder, rows [][2]string, width, widest int) {
	const indent = 2
	for _, row := range rows {
		widest = max(widest, utf8.RuneCountInString(row[0]))
	}
	for _, row := range rows {
		line := row[0] + strings.Repeat(" ", widest+2-utf8.RuneCountInString(row[0])) + row[1]
		if runes := []rune(line); width > 0 && len(runes) > width {
			line = string(runes[:max(width-3-indent, 0)]) + "..."
		}
		builder.WriteString(strings.Repeat(" ", indent) + line + "\n")
	}
}
