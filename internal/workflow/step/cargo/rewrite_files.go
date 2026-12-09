package cargo

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/emaiax/bay/internal/workflow/run"

	"github.com/emaiax/bay/internal/bay"
)

// RewriteFiles writes each dotenv file from the one of the worktree, of main, or none, with the ports of main
// moved, the vars set, and the block of bay at the end.
var RewriteFiles = run.WorkflowStep{
	Label: "cargo rewrite files",
	Run:   runRewriteFiles,
	Plan:  planRewriteFiles,
}

func runRewriteFiles(ctx context.Context, state *run.State) error {
	defer state.Hangar.ForgetCompose()
	var files []rewrittenFile
	err := state.Cargo.EachDotenv(ctx, func(dotenv bay.Dotenv) error {
		if err := state.Cargo.WriteDotenv(dotenv); err != nil {
			return err
		}
		files = append(files, rewrittenFile{dotenv.Name, dotenv.Swaps, setVars(dotenv.Item)})
		return nil
	})
	if len(files) > 0 {
		state.Console.List(state.Label, "bay block in "+run.Counted(len(files), "file"), "", rewritten(files))
	}
	return err
}

// rewrittenFile is a dotenv file the step wrote, with the swaps of its ports and the count of the vars it set.
type rewrittenFile struct {
	name  string
	swaps []string
	vars  int
}

// rewritten gives a line per file the step wrote, the names in one column: each port it moved, then the vars it set,
// as apps/sol/.env  :18080 -> :26604, :18081 -> :26605, 5 vars.
func rewritten(files []rewrittenFile) []string {
	width := 0
	for _, written := range files {
		width = max(width, utf8.RuneCountInString(written.name))
	}
	lines := make([]string, len(files))
	for i, written := range files {
		// A port that shows under two hosts, as localhost and 127.0.0.1, is one swap: its times add up.
		var parts []string
		times := map[string]int{}
		for _, swap := range written.swaps {
			short, count := shortSwap(swap)
			if times[short] == 0 {
				parts = append(parts, short)
			}
			times[short] += count
		}
		for partIndex, part := range parts {
			if times[part] > 1 {
				parts[partIndex] = fmt.Sprintf("%s ×%d", part, times[part])
			}
		}
		if written.vars > 0 {
			parts = append(parts, run.Plain(run.Counted(written.vars, "var")))
		}
		if len(parts) == 0 {
			parts = []string{"bay block only"}
		}
		lines[i] = fmt.Sprintf("%-*s  %s", width, written.name, strings.Join(parts, ", "))
	}
	return lines
}

// shortSwap gives a swap of a port by its ports alone, :18080 -> :24137, when the host stays, and how many times it
// happened, from its ×N. A swap that moves the host too stays whole.
func shortSwap(swap string) (string, int) {
	times := 1
	if base, count, ok := strings.Cut(swap, " ×"); ok {
		if parsed, err := strconv.Atoi(count); err == nil {
			swap, times = base, parsed
		}
	}
	from, into, ok := strings.Cut(swap, " -> ")
	fromColon, intoColon := strings.LastIndexByte(from, ':'), strings.LastIndexByte(into, ':')
	if !ok || fromColon < 0 || intoColon < 0 || from[:fromColon] != into[:intoColon] {
		return swap, times
	}
	return from[fromColon:] + " -> " + into[intoColon:], times
}

// setVars counts the vars an item sets in its file: a name listed twice sets one var, with its last value.
func setVars(item bay.Item) int {
	var names []string
	for _, variable := range item.Vars {
		if !slices.Contains(names, variable.Name) {
			names = append(names, variable.Name)
		}
	}
	return len(names)
}

// swapSummary says what a dotenv file gets: the bay block, the ports it moves and the vars it sets. One port is one port, even
// when it shows as localhost:8080 and as 127.0.0.1:8080, or moves its host in a URL only.
func swapSummary(swaps []string, vars int) string {
	var ports []string
	for _, swap := range swaps {
		from, _, _ := strings.Cut(swap, " -> ")
		if port := from[strings.LastIndexByte(from, ':')+1:]; !slices.Contains(ports, port) {
			ports = append(ports, port)
		}
	}
	parts := []string{"bay block"}
	if len(ports) > 0 {
		parts = append(parts, run.Counted(len(ports), "port")+" moved")
	}
	if vars > 0 {
		parts = append(parts, run.Counted(vars, "var")+" set")
	}
	if len(parts) == 1 {
		return "bay block only"
	}
	return strings.Join(parts, ", ")
}

func planRewriteFiles(ctx context.Context, state *run.State) error {
	return state.Cargo.EachDotenv(ctx, func(dotenv bay.Dotenv) error {
		lines := []string{"would write " + dotenv.Name + ": " + run.Plain(swapSummary(dotenv.Swaps, setVars(dotenv.Item)))}
		for _, swap := range dotenv.Swaps {
			lines = append(lines, "  "+swap)
		}
		if len(dotenv.Item.Vars) > 0 {
			names := make([]string, len(dotenv.Item.Vars))
			for i, variable := range dotenv.Item.Vars {
				names[i] = variable.Name
			}
			lines = append(lines, "  set "+strings.Join(names, ", "))
		}
		state.Console.Plan(lines...)
		return nil
	})
}
