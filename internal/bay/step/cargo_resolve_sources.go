package step

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// CargoResolveSources follows the dock of each --inherit <id>=share@<dock> to the dock that runs the item, once, and
// sets state.Sources. bay reset --keep-volumes keeps the recorded source of an item that keeps share.
type CargoResolveSources struct{ pipeline.ReadOnly }

func (CargoResolveSources) Label() string { return "cargo resolve sources" }

func (s CargoResolveSources) Run(ctx context.Context, st *bay.State) error {
	named := st.Answers.Named()
	self := resetting(st)
	sources := worktree.Sources{}
	var lines []string
	if self != nil {
		// In the order of the config, so the log lines keep one order.
		for _, item := range st.Workspace.Config.Cargo {
			id := item.ID
			source, recorded := self.Sources[id]
			mode, _ := st.Modes.Get(id)
			if _, given := named[id]; given || mode != "share" || !recorded {
				continue
			}
			if source.From != "" {
				reason, err := st.Workspace.StillRuns(ctx, id, source.From)
				if err != nil {
					return err
				}
				if reason != "" {
					return bay.Errorf("%s shares from %s, which %s. Pass --inherit %s=share or %s=share@<dock>", id,
						source.From, reason, id, id)
				}
			}
			sources[id] = source
			lines = append(lines, id+" from "+sourceLine(source)+", kept")
		}
	}
	for _, item := range st.Workspace.Config.Cargo {
		dock := named[item.ID]
		if dock == "" {
			continue
		}
		source, err := resolveSource(ctx, st.Workspace, item.ID, dock, self)
		if err != nil {
			return err
		}
		if source.From != "" || len(source.Via) > 0 {
			sources[item.ID] = source
		}
		lines = append(lines, item.ID+" from "+sourceLine(source))
	}
	if len(sources) > 0 {
		st.Sources = sources
	} else {
		st.Sources = nil
	}
	if st.Stack.Checkout.Docked() && !st.Stack.Checkout.Main() {
		st.Stack.Checkout.Sources = st.Sources
	}
	// Every share from main is the common case: only --verbose shows it, with the items it shares.
	if len(lines) == 0 {
		if st.DryRun {
			st.Skip(s, "every share from main")
			return nil
		}
		var shared []string
		// Only services resolve a source: volumes and files always share from main.
		for _, item := range st.Workspace.Config.Cargo.Of(cargo.ServiceCargo.List) {
			if mode, _ := st.Modes.Get(item.ID); mode == "share" {
				shared = append(shared, item.ID)
			}
		}
		if len(shared) == 0 {
			st.Idle(s, "no service in mode share")
			return nil
		}
		st.Workspace.Log.List(s.Label(), "quiet: from dock "+bay.Name("main"), "", shared)
		return nil
	}
	st.Workspace.Log.List(s.Label(), bay.Counted(len(lines), "share")+" not from main", "", lines)
	return nil
}

// resetting is the worktree bay reset makes again, which no chain may come back to, or nil for bay dock, whose worktree
// no other dock can share from yet.
func resetting(st *bay.State) *worktree.Checkout {
	if st.Reset != nil {
		return st.Reset
	}
	if c := st.Stack.Checkout; c.Docked() && !c.Main() {
		return &c
	}
	return nil
}

// branchOf is the branch a state file records for the checkout, which names it in the sources of other docks.
func branchOf(c worktree.Checkout) string { return cmp.Or(c.Created, c.Branch) }

// sourceLine names a source as the logs and the plan print it: feat/api, or main through feat/megazord.
func sourceLine(source worktree.Source) string {
	line := cmp.Or(source.From, "main")
	if len(source.Via) > 0 {
		line += " through " + strings.Join(source.Via, ", ")
	}
	return line
}

// resolveSource gives the source of item id that share@<dock> names: the dock itself when it runs the item fresh, or
// what its state file records when it shares the item, with the dock added to Via.
func resolveSource(ctx context.Context, ws *bay.Workspace, id, dock string, self *worktree.Checkout) (worktree.Source,
	error) {
	given := id + "=share@" + dock
	checkouts := ws.Checkouts()
	named, err := checkouts.Find(ctx, dock, "")
	if ambiguous := (worktree.AmbiguousError{}); errors.As(err, &ambiguous) {
		return worktree.Source{}, ambiguous
	}
	if err != nil {
		return worktree.Source{}, bay.Errorf("%s: %s", given, err)
	}
	branch := branchOf(named)
	switch {
	case named.Main():
		return worktree.Source{}, bay.Errorf("%s: %s is main. Use %s=share", given, dock, id)
	case self != nil && named.Path == self.Path:
		return worktree.Source{}, bay.Errorf("%s: that is the dock bay reset makes again", given)
	}
	mode, _ := named.Modes.Get(id)
	switch mode {
	case "fresh":
		return worktree.Source{From: branch}, nil
	case "share":
	default:
		return worktree.Source{}, bay.Errorf("%s: %s does not run %s. Share it from a dock that runs it fresh", given,
			branch, id)
	}
	recorded := named.Sources[id]
	source := worktree.Source{From: recorded.From, Via: append(slices.Clone(recorded.Via), branch)}
	if self != nil && slices.Contains(append([]string{source.From}, source.Via...), branchOf(*self)) {
		return worktree.Source{}, bay.Errorf("%s: the chain %s comes back to %s", given,
			strings.Join(append(slices.Clone(source.Via), cmp.Or(source.From, "main")), " → "), branchOf(*self))
	}
	if source.From == "" {
		return source, nil
	}
	reason, err := ws.StillRuns(ctx, id, source.From)
	if err != nil {
		return worktree.Source{}, err
	}
	if reason != "" {
		return worktree.Source{}, bay.Errorf("%s: %s shares %s from %s, which %s. Run bay reset %s to give it another "+
			"source", given, branch, id, source.From, reason, branch)
	}
	return source, nil
}
