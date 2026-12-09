package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/cargo"
)

// The questions of bay, which huh draws on the input and the error stream of bay. They run only when stdin is a
// terminal: elsewhere each takes its default, so scripts never hang.

// inputTerminal says whether reader is attached to a terminal.
func inputTerminal(reader io.Reader) bool {
	file, ok := reader.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(file.Fd()))
}

// choose runs one question of bay: the title says what is chosen and the description gives its context, then a blank
// line and the options, with the cursor on start. name is the subject of the error: Ctrl-C exits 130, end of input 1
func choose[T comparable](input io.Reader, out io.Writer, name, title, description string, options []huh.Option[T],
	start T) (T, error) {
	answer := start
	field := huh.NewSelect[T]().Options(options...).Value(&answer)
	// One blank line before the options, under the description or under the title when there is none
	if description == "" {
		field.Title(title + "\n")
	} else {
		field.Title(title).Description(description + "\n")
	}
	keys := huh.NewDefaultKeyMap()
	// A short menu, as the modes of an item or yes and no, has nothing to filter, so its help line leaves out the key
	keys.Select.Filter.SetEnabled(len(options) > 9)
	err := huh.NewForm(huh.NewGroup(field)).WithInput(input).WithOutput(out).WithKeyMap(keys).WithShowHelp(true).Run()
	switch {
	case errors.Is(err, huh.ErrUserAborted):
		return answer, abortedError{message: name + ": no answer"}
	case errors.Is(err, io.EOF):
		return answer, bay.Error{Message: name + ": no answer"}
	}
	return answer, err
}

// question asks for the mode of an ask item: what the item is and the mode of the config, then each mode with what
// the dock gets from it, the cursor on the default
func question(input io.Reader, out io.Writer, choices func(cargo.Item) ([]choice, string, error)) func(cargo.Item) (string,
	error) {
	return func(item cargo.Item) (string, error) {
		list, mode, err := choices(item)
		if err != nil {
			return "", err
		}
		width := 0
		for _, choice := range list {
			width = max(width, runewidth.StringWidth(choice.Label))
		}
		options := make([]huh.Option[string], 0, len(list))
		for _, choice := range list {
			label := choice.Label + strings.Repeat(" ", width-runewidth.StringWidth(choice.Label)) + "    " + choice.Gives
			options = append(options, huh.NewOption(label, choice.Value))
		}
		return choose(input, out, item.ID, item.ID+": how does this dock get it?", describe(item), options, mode)
	}
}

// describe says what an ask item holds and its mode in the config, as "services terra, proxima, barnard and 8 more ·
// .bay.yaml says share"
func describe(item cargo.Item) string {
	kind := item.Kind.List
	if len(item.Names) == 1 {
		kind = strings.TrimSuffix(kind, "s")
	}
	names := item.Names
	if len(names) > 3 {
		names = append(slices.Clone(names[:3]), fmt.Sprintf("%d more", len(item.Names)-3))
	}
	listed := strings.Join(names, ", ")
	if last := strings.LastIndex(listed, ", "); last >= 0 {
		listed = listed[:last] + " and " + listed[last+2:]
	}
	return kind + " " + listed + " · .bay.yaml says " + item.Mode
}

// choice is one answer of the mode question: what the menu shows, what the dock gets from it, and the mode it gives:
// share@<dock> for a dock, share@ for main.
type choice struct{ Label, Gives, Value string }

// modeChoices labels the answers bay.ModeOptions gives for an ask item, and the one the cursor starts on. self is the
// worktree bay reset makes again, or nil for bay dock
func modeChoices(item cargo.Item, docks []bay.Dock, self *bay.Dock) ([]choice, string) {
	options, start := bay.ModeOptions(item, docks, self)
	list := make([]choice, len(options))
	for i, option := range options {
		label, gives := option.Value, gets(item.Kind, option.Value)
		switch {
		case option.From != nil:
			label = fmt.Sprintf("share from dock %d · %s", option.From.Slot, cmp.Or(option.From.Created, option.From.Branch))
			runs := option.From
			if option.End != nil {
				label += fmt.Sprintf(" → dock %d", option.End.Slot)
				runs = option.End
			}
			gives = fmt.Sprintf("the containers of dock %d", runs.Slot)
		case option.Value == "share@":
			label = "share from main"
		}
		list[i] = choice{label, gives, option.Value}
	}
	return list, start
}

// gets says what a dock gets from an item of kind in mode, for the menu of modes
func gets(kind *cargo.Kind, mode string) string {
	switch kind {
	case cargo.FileCargo:
		return map[string]string{"share@": "a symlink to the file of main", "copy": "a copy of its own"}[mode]
	case cargo.VolumeCargo:
		return map[string]string{"share@": "the volume of main", "copy": "a copy of the data of main",
			"fresh": "an empty volume"}[mode]
	}
	return map[string]string{"share@": "the containers of main", "fresh": "containers of its own", "skip": "not at all"}[mode]
}

// confirm asks a yes or no question, no by default: Enter alone never removes anything
func confirm(input io.Reader, out io.Writer) func(string) (bool, error) {
	return func(question string) (bool, error) {
		options := []huh.Option[bool]{huh.NewOption("No, stop here", false), huh.NewOption("Yes, go on", true)}
		return choose(input, out, question, question, "", options, false)
	}
}

// pick asks for the mode of an ask item, unless --yes or no terminal takes the mode of the config. The docks it offers
// as sources are read once, at the first question that can share a service.
func (runner *runner) pick(ctx context.Context, opts *options, hangar *bay.Hangar, self *bay.Dock) func(cargo.Item) (
	string, error) {
	if !opts.bools["yes"] && inputTerminal(runner.deps.In) {
		var docks []bay.Dock
		read := false
		return runner.paused(question(runner.deps.In, runner.deps.Err, func(item cargo.Item) ([]choice, string, error) {
			if !read && item.Kind == cargo.ServiceCargo && slices.Contains(item.Ask, "share") {
				var err error
				if docks, err = hangar.Repo.Docks(ctx); err != nil {
					return nil, "", err
				}
				read = true
			}
			list, mode := modeChoices(item, docks, self)
			return list, mode, nil
		}))
	}
	return func(item cargo.Item) (string, error) { return item.Mode, nil }
}

// confirm answers yes with --yes, asks on a terminal, and answers no elsewhere.
func (runner *runner) confirm(opts *options) func(string) (bool, error) {
	switch {
	case opts.bools["yes"]:
		return func(string) (bool, error) { return true, nil }
	case inputTerminal(runner.deps.In):
		ask := confirm(runner.deps.In, runner.deps.Err)
		return func(question string) (bool, error) {
			runner.log.Pause()
			defer runner.log.Resume()
			return ask(question)
		}
	}
	return func(string) (bool, error) { return false, nil }
}

// paused asks with the live line of the log off the screen, which would draw over the question.
func (runner *runner) paused(ask func(cargo.Item) (string, error)) func(cargo.Item) (string, error) {
	return func(item cargo.Item) (string, error) {
		runner.log.Pause()
		defer runner.log.Resume()
		return ask(item)
	}
}
