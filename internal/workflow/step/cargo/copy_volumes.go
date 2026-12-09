package cargo

import (
	"context"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// CopyVolumes copies each volume in mode copy from main, with the containers of main that use it stopped, and
// names the volumes that docker compose up creates empty: the fresh ones. The names are checked first, so a copy that
// cannot happen never stops main. A volume main does not have is not copied: docker run would make it empty in main.
var CopyVolumes = run.WorkflowStep{
	Label: "cargo copy volumes",
	Run:   runCopyVolumes,
	Plan:  planCopyVolumes,
}

func runCopyVolumes(ctx context.Context, state *run.State) error {
	copies, users, err := state.Cargo.VolumeCopies(ctx)
	if err != nil {
		return err
	}
	// The fresh volumes only inform: a config or a volume list that cannot be read now fails docker compose up later.
	fresh, err := state.Cargo.FreshVolumes(ctx, copies)
	if ctx.Err() != nil {
		// Ctrl-C stops the step before it stops any container of main.
		return ctx.Err()
	}
	if err != nil {
		state.Console.Debug("cargo copy volumes cannot name the fresh volumes: " + err.Error())
		fresh = nil
	}
	// A volume main does not have starts empty, as a fresh one.
	var lines []string
	copied := 0
	for _, volume := range copies {
		if volume.Missing {
			lines = append(lines, "[fresh] "+volume.Key+": not in main")
		} else {
			copied++
		}
	}
	for _, key := range fresh {
		lines = append(lines, "[fresh] "+key)
	}
	if copied == 0 && len(lines) == 0 {
		state.Skip("no volume")
		return nil
	}
	state.Say(copySummary(copied, len(lines)))
	if copied > 0 {
		events := bay.CopyEvents{
			// A line of its own for the stop, so its call is not taken for part of the first copy.
			Stopped: func(containers []string) {
				state.Say(append([]string{"stop " + run.Counted(len(containers), "container") + " of main during the copy"},
					tagged("stopped", containers)...)...)
			},
			Copied: func(key string) { state.Say("[copied] " + key) },
			Started: func(containers []string) {
				state.Say(append([]string{"start " + run.Counted(len(containers), "container") + " of main again"},
					tagged("running", containers)...)...)
			},
		}
		if err := state.Cargo.CopyVolumes(ctx, copies, users, events); err != nil {
			return err
		}
	}
	state.Say(lines...)
	return nil
}

// copySummary is the line of the step: how many volumes it copied from main, and how many compose up creates.
func copySummary(copied, fresh int) string {
	var parts []string
	if copied > 0 {
		parts = append(parts, run.Count(strconv.Itoa(copied))+" copied from main")
	}
	if fresh > 0 {
		parts = append(parts, run.Count(strconv.Itoa(fresh))+" fresh that compose up creates")
	}
	return strings.Join(parts, ", ")
}

// tagged gives one item per container, tagged with what it is now: [stopped] shop-db-1
func tagged(tag string, containers []string) []string {
	items := make([]string, len(containers))
	for index, container := range containers {
		items[index] = "[" + tag + "] " + container
	}
	return items
}

func planCopyVolumes(ctx context.Context, state *run.State) error {
	copies, users, err := state.Cargo.VolumeCopies(ctx)
	if err != nil || copies == nil {
		if copies == nil && err == nil {
			state.Skip("no volume in mode copy")
		}
		return err
	}
	log := state.Console
	if len(users) > 0 {
		log.Plan("would stop " + strings.Join(users, ", ") + " in main during the copy, if running")
	}
	lines := make([]string, len(copies))
	for i, volume := range copies {
		lines[i] = "would copy volume " + volume.From + " to " + volume.To
		if volume.Missing {
			// As the run says it: [fresh] <key>: not in main.
			lines[i] = "would leave " + volume.Key + " fresh: not in main"
		}
	}
	log.Plan(lines...)
	return nil
}
