package step

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/pipeline"
	"github.com/emaiax/bay/internal/worktree"
)

// WorktreeCheckConsumers keeps bay undock and bay reset off a dock that other docks share an item from, since they
// would lose it. With --force it warns and goes on.
type WorktreeCheckConsumers struct {
	pipeline.ReadOnly
	// Kept is bay reset --keep-volumes, whose containers stay: only an item that leaves fresh is lost.
	Kept bool
}

func (WorktreeCheckConsumers) Label() string { return "worktree check consumers" }

func (s WorktreeCheckConsumers) Run(ctx context.Context, st *bay.State) error {
	consumers, err := consumersOf(ctx, st.Workspace, st.Stack.Checkout, st.Pruning)
	if err != nil {
		return err
	}
	if s.Kept {
		for i := range consumers {
			consumers[i].items = slices.DeleteFunc(consumers[i].items, func(id string) bool {
				mode, _ := st.Modes.Get(id)
				return mode == "fresh"
			})
		}
		consumers = slices.DeleteFunc(consumers, func(c consumer) bool { return len(c.items) == 0 })
	}
	if len(consumers) == 0 {
		return nil
	}
	if st.Force {
		for _, c := range consumers {
			// A container the source makes again joins no other network, so the consumer links it once it runs.
			st.Workspace.Log.Warn(c.loses() + ". Run bay link " + c.branch + " once this dock runs it again, or bay reset " +
				c.branch)
		}
		return nil
	}
	lines := make([]string, len(consumers))
	for i, c := range consumers {
		lines[i] = c.line("this dock")
	}
	them := "it"
	if len(consumers) > 1 {
		them = "them"
	}
	return bay.Error{Message: strings.Join(lines, "\n") + ". Undock or reset " + them + " first, or pass --force"}
}

// consumer is a dock that shares items from another dock.
type consumer struct {
	branch string
	items  []string
}

func (c consumer) line(source string) string {
	return c.branch + " shares " + strings.Join(c.items, ", ") + " from " + source
}

func (c consumer) loses() string { return c.branch + " loses " + strings.Join(c.items, ", ") }

// consumersOf is consumersIn of the docked worktrees.
func consumersOf(ctx context.Context, ws *bay.Workspace, checkout worktree.Checkout, leaving []string) ([]consumer,
	error) {
	if !checkout.Docked() || checkout.Main() {
		return nil, nil
	}
	all, err := ws.Checkouts().All(ctx)
	if err != nil {
		return nil, err
	}
	return consumersIn(all, checkout, leaving), nil
}

// consumersIn gives the docks of all whose state file records checkout as the source of an item, with the items by id.
// A dock passed through is no source, and the docks at the paths of leaving, which bay prune removes too, count no
// more. An item the config no longer has counts: the override of the dock still shares it.
func consumersIn(all []worktree.Checkout, checkout worktree.Checkout, leaving []string) []consumer {
	source := branchOf(checkout)
	var consumers []consumer
	for _, c := range all {
		if c.Path == checkout.Path || slices.Contains(leaving, c.Path) {
			continue
		}
		var items []string
		for id, s := range c.Sources {
			if s.From == source {
				items = append(items, id)
			}
		}
		if len(items) > 0 {
			slices.Sort(items)
			consumers = append(consumers, consumer{cmp.Or(c.Branch, c.Created, c.Path), items})
		}
	}
	return consumers
}
