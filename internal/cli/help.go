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
func (o option) usage() string {
	switch {
	case o.banner != "":
		return "[--" + o.name + "=" + o.banner + "]"
	case o.name == "force" || o.plain:
		return "[--" + o.name + "]"
	}
	return fmt.Sprintf("[--%s], [--no-%s], [--skip-%s]", o.name, o.name, o.name)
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
	{"bay start", "Start the stack of the checkout of the current directory"},
	{"bay env --export", "Print its variables as one export line for eval"},
	{"bay stop", "Stop its containers and keep them"},
	{"bay undock feat/warp-drive", "Remove the stack, and the worktree and branch bay dock created"},
}

// group is a block of bay help: bayCommands, what bay does on its own, or engineCommands, what runs the containers of
// one checkout.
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
func rootHelp(w io.Writer, commands []spec, width int) error {
	var lists [groups][][2]string
	widest := 0
	for _, c := range commands {
		if c.hidden {
			continue
		}
		lists[c.group] = append(lists[c.group], [2]string{"bay " + c.usage, "# " + c.desc})
		widest = max(widest, utf8.RuneCountInString("bay "+c.usage))
	}
	var b strings.Builder
	for g, list := range lists {
		if len(list) == 0 {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(cmp.Or(groupTitles[g], "Commands") + ":\n")
		table(&b, list, width, widest)
	}
	b.WriteString("\nOptions:\n")
	table(&b, optionRows(globalOptions), 0, 0)
	b.WriteString("\nUsage:\n")
	var usage [][2]string
	for _, u := range Usage {
		usage = append(usage, [2]string{u[0], "# " + u[1]})
	}
	table(&b, usage, 0, 0)
	_, err := io.WriteString(w, b.String())
	return err
}

// commandHelp is bay help <command>: its usage, its options then those of every command, and what it does.
func commandHelp(w io.Writer, c spec) error {
	var b strings.Builder
	b.WriteString("Usage:\n  bay " + c.usage + "\n\nOptions:\n")
	table(&b, optionRows(append(slices.Clone(c.options), globalOptions...)), 0, 0)
	b.WriteString("\n" + c.desc + "\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func optionRows(options []option) [][2]string {
	var rows [][2]string
	for _, o := range options {
		if !o.hidden {
			rows = append(rows, [2]string{o.usage(), "# " + o.desc})
		}
	}
	return rows
}

// table prints rows of two columns indented by two spaces, the first one at least widest wide. A width over 0 cuts a
// row longer than it to width minus the indent, ending in "...".
func table(b *strings.Builder, rows [][2]string, width, widest int) {
	const indent = 2
	for _, r := range rows {
		widest = max(widest, utf8.RuneCountInString(r[0]))
	}
	for _, r := range rows {
		line := r[0] + strings.Repeat(" ", widest+2-utf8.RuneCountInString(r[0])) + r[1]
		if runes := []rune(line); width > 0 && len(runes) > width {
			line = string(runes[:max(width-3-indent, 0)]) + "..."
		}
		b.WriteString(strings.Repeat(" ", indent) + line + "\n")
	}
}
