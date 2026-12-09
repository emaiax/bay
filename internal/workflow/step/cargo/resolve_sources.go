package cargo

import (
	"cmp"
	"context"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/bay/cargo"
)

// ResolveSources follows the dock of each --inherit <id>=share@<dock> to the dock that runs the item, once, and
// sets state.Sources. bay reset --keep-volumes keeps the recorded source of an item that keeps share.
var ResolveSources = run.WorkflowStep{
	Label:    "cargo resolve sources",
	ReadOnly: true,
	Run:      runResolveSources,
}

func runResolveSources(ctx context.Context, state *run.State) error {
	named := state.Hooks.Answers.Named()
	self := resetting(state)
	sources := bay.Sources{}
	var lines []string
	if self != nil {
		// In the order of the config, so the log lines keep one order.
		for _, item := range state.Hangar.Config.Cargo {
			itemID := item.ID
			source, recorded := self.Sources[itemID]
			mode, _ := state.Items.Modes.Get(itemID)
			if _, given := named[itemID]; given || mode != "share" || !recorded {
				continue
			}
			if err := state.Hangar.CheckKeptSource(ctx, itemID, source); err != nil {
				return err
			}
			sources[itemID] = source
			lines = append(lines, itemID+" from "+sourceLine(source)+", kept")
		}
	}
	for _, item := range state.Hangar.Config.Cargo {
		dock := named[item.ID]
		if dock == "" {
			continue
		}
		source, err := state.Hangar.ResolveSource(ctx, item.ID, dock, self)
		if err != nil {
			return err
		}
		if source.From != "" || len(source.Via) > 0 {
			sources[item.ID] = source
		}
		lines = append(lines, item.ID+" from "+sourceLine(source))
	}
	if len(sources) > 0 {
		state.Items.Sources = sources
	} else {
		state.Items.Sources = nil
	}
	if !state.Cargo.Dock.IsMain() {
		state.Cargo.Dock.Sources = state.Items.Sources
	}
	// Every share from main is the common case: only --verbose shows it, with the items it shares.
	if len(lines) == 0 {
		if state.DryRun {
			state.Skip("every share from main")
			return nil
		}
		var shared []string
		// Only services resolve a source: volumes and files always share from main.
		for _, item := range state.Hangar.Config.Cargo.Of(cargo.ServiceCargo.List) {
			if mode, _ := state.Items.Modes.Get(item.ID); mode == "share" {
				shared = append(shared, item.ID)
			}
		}
		if len(shared) == 0 {
			state.Idle("no service in mode share")
			return nil
		}
		state.Console.List(state.Label, "quiet: from dock "+run.Name("main"), "", shared)
		return nil
	}
	state.Console.List(state.Label, run.Counted(len(lines), "share")+" not from main", "", lines)
	return nil
}

// resetting is the worktree bay reset makes again, which no chain may come back to, or nil for bay dock, whose worktree
// no other dock can share from yet.
func resetting(state *run.State) *bay.Dock {
	if state.Worktree.Reset != nil {
		return state.Worktree.Reset
	}
	if dock := state.Cargo.Dock; !dock.IsMain() {
		return &dock
	}
	return nil
}

// sourceLine names a source as the logs and the plan print it: feat/api, or main through feat/megazord.
func sourceLine(source bay.Source) string {
	line := cmp.Or(source.From, "main")
	if len(source.Via) > 0 {
		line += " through " + strings.Join(source.Via, ", ")
	}
	return line
}
