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
	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/worktree"
)

// The questions of bay, which huh draws on the input and the error stream of bay. They run only when stdin is a
// terminal: elsewhere each takes its default, so scripts never hang.

// inputTerminal says whether r is attached to a terminal.
func inputTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

// ask runs one question. Ctrl-C exits 130; end of input exits 1.
func ask(in io.Reader, out io.Writer, title string, field huh.Field) error {
	err := huh.NewForm(huh.NewGroup(field)).WithInput(in).WithOutput(out).WithShowHelp(false).Run()
	switch {
	case errors.Is(err, huh.ErrUserAborted):
		return abortedError{message: title + ": no answer"}
	case errors.Is(err, io.EOF):
		return bay.Error{Message: title + ": no answer"}
	}
	return err
}

// Question asks for the mode of an ask item: a menu of choices, with the cursor on the default.
func Question(in io.Reader, out io.Writer, choices func(cargo.Item) ([]Choice, string, error)) func(cargo.Item) (string,
	error) {
	return func(item cargo.Item) (string, error) {
		list, mode, err := choices(item)
		if err != nil {
			return "", err
		}
		options := make([]huh.Option[string], 0, len(list))
		for _, c := range list {
			options = append(options, huh.NewOption(c.Label, c.Value))
		}
		field := huh.NewSelect[string]().Title(item.ID).Options(options...).Value(&mode)
		err = ask(in, out, item.ID, field)
		return mode, err
	}
}

// Choice is one answer of the mode question: what the menu shows, and the mode it gives: share@<dock> for a dock,
// share@ for main.
type Choice struct{ Label, Value string }

// ModeChoices gives the answers for an ask item and the one the cursor starts on. self is the worktree bay reset makes
// again, whose recorded mode and source are the default, or nil for bay dock.
func ModeChoices(item cargo.Item, docks []worktree.Checkout, self *worktree.Checkout) ([]Choice, string) {
	docks = slices.SortedFunc(slices.Values(docks), func(a, b worktree.Checkout) int { return a.Dock - b.Dock })
	dockOf := func(branch string) (worktree.Checkout, bool) {
		// Is("") matches any checkout with no Created, and "" is main.
		if branch == "" {
			return worktree.Checkout{}, false
		}
		i := slices.IndexFunc(docks, func(c worktree.Checkout) bool { return c.Docked() && !c.Main() && c.Is(branch) })
		if i < 0 {
			return worktree.Checkout{}, false
		}
		return docks[i], true
	}
	// The branch a chain records, as step.branchOf gives it.
	isSelf := func(branch string) bool { return self != nil && branch == cmp.Or(self.Created, self.Branch) }
	var list []Choice
	for _, mode := range item.Ask {
		if mode != "share" {
			list = append(list, Choice{mode, mode})
			continue
		}
		list = append(list, Choice{"share from main", "share@"})
		if item.Kind != cargo.ServiceCargo {
			continue
		}
		for _, c := range docks {
			if label, ok := sourceChoice(item.ID, c, self, dockOf, isSelf); ok {
				list = append(list, Choice{label, fmt.Sprintf("share@%d", c.Dock)})
			}
		}
	}
	offered := func(v string) bool { return slices.ContainsFunc(list, func(c Choice) bool { return c.Value == v }) }
	var starts []string
	if self != nil {
		if recorded, ok := self.Modes.Get(item.ID); ok && recorded == "share" {
			// The dock the source was named by: the last one its chain went through, or the end of the chain.
			source := self.Sources[item.ID]
			named := source.From
			if len(source.Via) > 0 {
				named = source.Via[len(source.Via)-1]
			}
			if c, ok := dockOf(named); ok {
				starts = append(starts, fmt.Sprintf("share@%d", c.Dock))
			}
			starts = append(starts, "share@")
		} else if ok {
			starts = append(starts, recorded)
		}
	}
	if item.Mode == "share" {
		starts = append(starts, "share@")
	}
	for _, v := range append(starts, item.Mode) {
		if offered(v) {
			return list, v
		}
	}
	return list, item.Mode
}

// sourceChoice gives the menu line of dock c as a source of item id, and false when bay would refuse it: not docked,
// the worktree bay reset makes again, not running the item, sharing it from main, or a chain that ends in no fresh
// dock or goes through self.
func sourceChoice(id string, c worktree.Checkout, self *worktree.Checkout, dockOf func(string) (worktree.Checkout, bool),
	isSelf func(string) bool) (string, bool) {
	name := cmp.Or(c.Created, c.Branch)
	if !c.Docked() || c.Main() || (self != nil && c.Path == self.Path) {
		return "", false
	}
	label := fmt.Sprintf("share from dock %d · %s", c.Dock, name)
	switch mode, _ := c.Modes.Get(id); mode {
	case "fresh":
		return label, true
	case "share":
	default:
		return "", false
	}
	source := c.Sources[id]
	end, ok := dockOf(source.From)
	if source.From == "" || !ok || isSelf(source.From) || slices.ContainsFunc(source.Via, isSelf) {
		return "", false
	}
	if mode, _ := end.Modes.Get(id); mode != "fresh" {
		return "", false
	}
	return label + fmt.Sprintf(" → dock %d", end.Dock), true
}

// Confirm asks a yes or no question, yes by default.
func Confirm(in io.Reader, out io.Writer) func(string) (bool, error) {
	return func(question string) (bool, error) {
		yes := true
		field := huh.NewConfirm().Title(question).Affirmative("Yes").Negative("No").Value(&yes)
		err := ask(in, out, question, field)
		return yes, err
	}
}

// pick asks for the mode of an ask item, unless --yes or no terminal takes the mode of the config. The docks it offers
// as sources are read once, at the first question that can share a service.
func (r *runner) pick(ctx context.Context, opts *options, ws *bay.Workspace, self *worktree.Checkout) func(cargo.Item) (
	string, error) {
	if !opts.bools["yes"] && inputTerminal(r.deps.In) {
		var docks []worktree.Checkout
		read := false
		return r.paused(Question(r.deps.In, r.deps.Err, func(item cargo.Item) ([]Choice, string, error) {
			if !read && item.Kind == cargo.ServiceCargo && slices.Contains(item.Ask, "share") {
				var err error
				if docks, err = ws.Checkouts().All(ctx); err != nil {
					return nil, "", err
				}
				read = true
			}
			list, mode := ModeChoices(item, docks, self)
			return list, mode, nil
		}))
	}
	return func(item cargo.Item) (string, error) { return item.Mode, nil }
}

// confirm answers yes with --yes, asks on a terminal, and answers no elsewhere.
func (r *runner) confirm(opts *options) func(string) (bool, error) {
	switch {
	case opts.bools["yes"]:
		return func(string) (bool, error) { return true, nil }
	case inputTerminal(r.deps.In):
		ask := Confirm(r.deps.In, r.deps.Err)
		return func(question string) (bool, error) {
			r.log.Pause()
			defer r.log.Resume()
			return ask(question)
		}
	}
	return func(string) (bool, error) { return false, nil }
}

// paused asks with the live line of the log off the screen, which would draw over the question.
func (r *runner) paused(ask func(cargo.Item) (string, error)) func(cargo.Item) (string, error) {
	return func(item cargo.Item) (string, error) {
		r.log.Pause()
		defer r.log.Resume()
		return ask(item)
	}
}
