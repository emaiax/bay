package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/charmbracelet/huh"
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

// ask runs one question. Ctrl-C exits 130; end of input exits 1.
func ask(input io.Reader, out io.Writer, title string, field huh.Field) error {
	err := huh.NewForm(huh.NewGroup(field)).WithInput(input).WithOutput(out).WithShowHelp(false).Run()
	switch {
	case errors.Is(err, huh.ErrUserAborted):
		return abortedError{message: title + ": no answer"}
	case errors.Is(err, io.EOF):
		return bay.Error{Message: title + ": no answer"}
	}
	return err
}

// question asks for the mode of an ask item: a menu of choices, with the cursor on the default.
func question(input io.Reader, out io.Writer, choices func(cargo.Item) ([]choice, string, error)) func(cargo.Item) (string,
	error) {
	return func(item cargo.Item) (string, error) {
		list, mode, err := choices(item)
		if err != nil {
			return "", err
		}
		options := make([]huh.Option[string], 0, len(list))
		for _, choice := range list {
			options = append(options, huh.NewOption(choice.Label, choice.Value))
		}
		field := huh.NewSelect[string]().Title(item.ID).Options(options...).Value(&mode)
		err = ask(input, out, item.ID, field)
		return mode, err
	}
}

// choice is one answer of the mode question: what the menu shows, and the mode it gives: share@<dock> for a dock,
// share@ for main.
type choice struct{ Label, Value string }

// modeChoices labels the answers bay.ModeOptions gives for an ask item, and the one the cursor starts on. self is the
// worktree bay reset makes again, or nil for bay dock
func modeChoices(item cargo.Item, docks []bay.Dock, self *bay.Dock) ([]choice, string) {
	options, start := bay.ModeOptions(item, docks, self)
	list := make([]choice, len(options))
	for i, option := range options {
		label := option.Value
		switch {
		case option.From != nil:
			label = fmt.Sprintf("share from dock %d · %s", option.From.Slot, cmp.Or(option.From.Created, option.From.Branch))
			if option.End != nil {
				label += fmt.Sprintf(" → dock %d", option.End.Slot)
			}
		case option.Value == "share@":
			label = "share from main"
		}
		list[i] = choice{label, option.Value}
	}
	return list, start
}

// confirm asks a yes or no question, yes by default.
func confirm(input io.Reader, out io.Writer) func(string) (bool, error) {
	return func(question string) (bool, error) {
		yes := true
		field := huh.NewConfirm().Title(question).Affirmative("Yes").Negative("No").Value(&yes)
		err := ask(input, out, question, field)
		return yes, err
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
