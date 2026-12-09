package step

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/emaiax/bay/internal/bay"
	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/config"
	"github.com/emaiax/bay/internal/worktree"
)

// CargoRewriteFiles writes each dotenv file from the one of the worktree, of main, or none, with the ports of main
// moved, the vars set, and the block of bay at the end.
type CargoRewriteFiles struct{}

func (CargoRewriteFiles) Label() string { return "cargo rewrite files" }

func (s CargoRewriteFiles) Run(ctx context.Context, st *bay.State) error {
	var files []wrote
	err := eachDotenv(ctx, st, func(name string, item bay.Item, text string, swaps []string) error {
		file := filepath.Join(st.Stack.Path(), name)
		if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
			return err
		}
		// A file that was in mode share is a link to the one of main: bay replaces the link, never writes through it.
		if info, err := os.Lstat(file); err == nil && info.Mode()&fs.ModeSymlink != 0 {
			if err := os.Remove(file); err != nil {
				return err
			}
		}
		if err := os.WriteFile(file, []byte(text), 0o666); err != nil {
			return err
		}
		files = append(files, wrote{name, swaps, setVars(item)})
		return nil
	})
	if len(files) > 0 {
		st.Workspace.Log.List(s.Label(), "bay block in "+bay.Counted(len(files), "file"), "", rewritten(files))
	}
	return err
}

// wrote is a dotenv file the step wrote, with the swaps of its ports and the count of the vars it set.
type wrote struct {
	name  string
	swaps []string
	vars  int
}

// rewritten gives a line per file the step wrote, the names in one column: each port it moved, then the vars it set,
// as apps/sol/.env  :18080 -> :26604, :18081 -> :26605, 5 vars.
func rewritten(files []wrote) []string {
	width := 0
	for _, f := range files {
		width = max(width, utf8.RuneCountInString(f.name))
	}
	lines := make([]string, len(files))
	for i, f := range files {
		// A port that shows under two hosts, as localhost and 127.0.0.1, is one swap: its times add up.
		var parts []string
		times := map[string]int{}
		for _, swap := range f.swaps {
			short, n := shortSwap(swap)
			if times[short] == 0 {
				parts = append(parts, short)
			}
			times[short] += n
		}
		for k, p := range parts {
			if times[p] > 1 {
				parts[k] = fmt.Sprintf("%s ×%d", p, times[p])
			}
		}
		if f.vars > 0 {
			parts = append(parts, bay.Plain(bay.Counted(f.vars, "var")))
		}
		if len(parts) == 0 {
			parts = []string{"bay block only"}
		}
		lines[i] = fmt.Sprintf("%-*s  %s", width, f.name, strings.Join(parts, ", "))
	}
	return lines
}

// shortSwap gives a swap of a port by its ports alone, :18080 -> :24137, when the host stays, and how many times it
// happened, from its ×N. A swap that moves the host too stays whole.
func shortSwap(swap string) (string, int) {
	n := 1
	if base, count, ok := strings.Cut(swap, " ×"); ok {
		if c, err := strconv.Atoi(count); err == nil {
			swap, n = base, c
		}
	}
	from, to, ok := strings.Cut(swap, " -> ")
	i, j := strings.LastIndexByte(from, ':'), strings.LastIndexByte(to, ':')
	if !ok || i < 0 || j < 0 || from[:i] != to[:j] {
		return swap, n
	}
	return from[i:] + " -> " + to[j:], n
}

// setVars counts the vars an item sets in its file: a name listed twice sets one var, with its last value.
func setVars(item bay.Item) int {
	var names []string
	for _, v := range item.Vars {
		if !slices.Contains(names, v.Name) {
			names = append(names, v.Name)
		}
	}
	return len(names)
}

// got says what a dotenv file gets: the bay block, the ports it moves and the vars it sets. One port is one port, even
// when it shows as localhost:8080 and as 127.0.0.1:8080, or moves its host in a URL only.
func got(swaps []string, vars int) string {
	var ports []string
	for _, swap := range swaps {
		from, _, _ := strings.Cut(swap, " -> ")
		if port := from[strings.LastIndexByte(from, ':')+1:]; !slices.Contains(ports, port) {
			ports = append(ports, port)
		}
	}
	parts := []string{"bay block"}
	if len(ports) > 0 {
		parts = append(parts, bay.Counted(len(ports), "port")+" moved")
	}
	if vars > 0 {
		parts = append(parts, bay.Counted(vars, "var")+" set")
	}
	if len(parts) == 1 {
		return "bay block only"
	}
	return strings.Join(parts, ", ")
}

func (CargoRewriteFiles) DryRun(ctx context.Context, st *bay.State) error {
	return eachDotenv(ctx, st, func(name string, item bay.Item, _ string, swaps []string) error {
		lines := []string{"would write " + name + ": " + bay.Plain(got(swaps, setVars(item)))}
		for _, swap := range swaps {
			lines = append(lines, "  "+swap)
		}
		if len(item.Vars) > 0 {
			names := make([]string, len(item.Vars))
			for i, v := range item.Vars {
				names[i] = v.Name
			}
			lines = append(lines, "  set "+strings.Join(names, ", "))
		}
		st.Workspace.Log.Plan(lines...)
		return nil
	})
}

// eachDotenv gives each dotenv file with its item, its new text and its port swaps. A file git does not ignore stops
// bay, and the vars expand under --dry-run too, so the plan fails where the run would.
func eachDotenv(ctx context.Context, st *bay.State, yield func(string, bay.Item, string, []string) error) error {
	ws, stack := st.Workspace, st.Stack
	var ports []cargo.Port
	var shell cargo.Shell
	var block []cargo.Var
	ready := false
	for _, item := range stack.Cargo("files") {
		if !item.Dotenv {
			continue
		}
		for n, name := range item.Names {
			names := []string{name}
			if cargo.IsGlob(name) {
				var err error
				if names, err = cargo.Files(ws.Repo.Main, name); err != nil {
					return err
				}
			}
			check := ignored
			if item.Paired(n) {
				check = pairTarget
			}
			for _, file := range names {
				if err := check(ctx, st, file); err != nil {
					return err
				}
				if !ready {
					var err error
					if ports, shell, block, err = dotenvInputs(ctx, st); err != nil {
						return err
					}
					ready = true
				}
				vars := make([]cargo.Var, len(item.Vars))
				for i, v := range item.Vars {
					value, err := shell.Expand(ctx, v.Value)
					if err != nil {
						return err
					}
					vars[i] = cargo.Var{Name: v.Name, Value: value}
				}
				// A pair reads its source, never the target of main.
				from := file
				if item.Paired(n) {
					from = item.Sources[n]
				}
				text, err := source(st, from)
				if err != nil {
					return err
				}
				text, swaps, err := cargo.Render(text, from, hosted(ports, item.Host), vars, block)
				if err != nil {
					return err
				}
				if err := yield(file, item, text, swaps); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// dotenvInputs gives what each dotenv file takes. The ports come from the config of main: the one of the worktree reads
// the very files this step writes.
func dotenvInputs(ctx context.Context, st *bay.State) ([]cargo.Port, cargo.Shell, []cargo.Var, error) {
	stack := st.Stack
	main, err := st.Workspace.MainCompose(ctx)
	if err != nil {
		return nil, cargo.Shell{}, nil, err
	}
	sources, err := stack.PortSources(ctx)
	if err != nil {
		return nil, cargo.Shell{}, nil, err
	}
	var ports []cargo.Port
	for _, m := range main.Moved(stack.Offset(), stack.OffServices(), sources).PortMap() {
		// The host bay print-urls gives the port: the one of the worktree, or of the dock that shares the service.
		host := m.Host
		if host == "" {
			host = stack.Host()
		}
		ports = append(ports, cargo.Port{From: m.From, To: m.To, Host: host})
	}
	// Compose reads the tree only once it exists, as for Vars.
	info, err := os.Stat(stack.Tree)
	vars, err := stack.VarsWith(ctx, sources, err == nil && info.IsDir())
	if err != nil {
		return nil, cargo.Shell{}, nil, err
	}
	var block []cargo.Var
	for _, v := range worktree.Block(vars) {
		// A stale BAY_PORT_* of the shell goes in empty.
		block = append(block, cargo.Var{Name: v.Name, Value: v.Value})
	}
	return ports, cargo.Shell{Env: stack.VarsEnviron(vars), Dir: stack.Tree}, block, nil
}

// hosted gives ports that move the host of a URL only for an item with host: true.
func hosted(ports []cargo.Port, host bool) []cargo.Port {
	if host {
		return ports
	}
	out := make([]cargo.Port, len(ports))
	for i, p := range ports {
		out[i] = cargo.Port{From: p.From, To: p.To}
	}
	return out
}

// ignored stops bay on a file that git could commit: bay never writes one.
func ignored(ctx context.Context, st *bay.State, name string) error {
	checkout := st.Stack.Checkout
	if info, err := os.Stat(st.Stack.Path()); err != nil || !info.IsDir() {
		var err error
		if checkout, err = st.Workspace.Checkouts().Main(ctx); err != nil {
			return err
		}
	}
	ok, err := checkout.Ignored(ctx, name)
	if err != nil {
		return bay.Exit1(err)
	}
	if !ok {
		return config.Error{Message: "files: git does not ignore " + name + ", and bay writes only files that git ignores"}
	}
	return nil
}

// source gives the file the worktree has, the one of main, or nothing, and stops on a directory.
func source(st *bay.State, name string) (string, error) {
	path, err := cargo.Source(name, st.Stack.Tree, st.Workspace.Repo.Main)
	if err != nil || path == "" {
		return "", err
	}
	data, err := os.ReadFile(path)
	return string(data), err
}

// pairTarget stops bay on a target it cannot write: a directory of the worktree, or a file that git could commit,
// which would block bay undock.
func pairTarget(ctx context.Context, st *bay.State, name string) error {
	if info, err := os.Stat(filepath.Join(st.Stack.Tree, name)); err == nil && info.IsDir() {
		return config.Error{Message: "files: " + name + " is a directory in the worktree. Name one file"}
	}
	return ignored(ctx, st, name)
}
