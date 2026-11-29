package step

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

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
	return eachDotenv(ctx, st, func(name string, _ bay.Item, text string, mode fs.FileMode, swaps []string) error {
		err := inWorktree(st, name, func(root *os.Root) error {
			if err := root.MkdirAll(filepath.Dir(name), 0o777); err != nil {
				return err
			}
			// A file that was in mode share is a link to the one of main: bay replaces the link, never writes through it.
			if info, err := root.Lstat(name); err == nil && info.Mode()&fs.ModeSymlink != 0 {
				if err := root.Remove(name); err != nil {
					return err
				}
			}
			if err := root.WriteFile(name, []byte(text), mode); err != nil {
				return err
			}
			// The umask and a file the worktree had already would change the mode.
			return root.Chmod(name, mode)
		})
		if err != nil {
			return err
		}
		if len(swaps) > 0 {
			name += " (" + strings.Join(swaps, ", ") + ")"
		}
		st.Say(s, name)
		return nil
	})
}

func (CargoRewriteFiles) DryRun(ctx context.Context, st *bay.State) error {
	return eachDotenv(ctx, st, func(name string, item bay.Item, _ string, _ fs.FileMode, swaps []string) error {
		lines := []string{"would write " + name + ": the bay block"}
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

// eachDotenv gives each dotenv file with its item, its new text, the mode of the file it comes from and its port swaps.
// A file git does not ignore stops bay, and the vars expand under --dry-run too, so the plan fails where the run would.
func eachDotenv(ctx context.Context, st *bay.State, yield func(string, bay.Item, string, fs.FileMode, []string) error) error {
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
				text, mode, err := source(st, from)
				if err != nil {
					return err
				}
				text, swaps, err := cargo.Render(text, from, ports, vars, block)
				if err != nil {
					return err
				}
				if err := yield(file, item, text, mode, swaps); err != nil {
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
		ports = append(ports, cargo.Port{From: m.From, To: m.To})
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

// source gives the file the worktree has, the one of main, or nothing, with its mode, and stops on a directory. With
// no file, the mode is 0600: a dotenv holds secrets.
func source(st *bay.State, name string) (string, fs.FileMode, error) {
	path, err := cargo.Source(name, st.Stack.Tree, st.Workspace.Repo.Main)
	if err != nil || path == "" {
		return "", 0o600, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", 0, err
	}
	data, err := os.ReadFile(path)
	return string(data), info.Mode().Perm(), err
}

// pairTarget stops bay on a target it cannot write: a directory of the worktree, or a file that git could commit,
// which would block bay undock.
func pairTarget(ctx context.Context, st *bay.State, name string) error {
	if info, err := os.Stat(filepath.Join(st.Stack.Tree, name)); err == nil && info.IsDir() {
		return config.Error{Message: "files: " + name + " is a directory in the worktree. Name one file"}
	}
	return ignored(ctx, st, name)
}
