package bay

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/dock"
)

// Each dotenv file of the cargo, with the ports of main moved and the vars set

// Dotenv is one dotenv file of the cargo: its name in the dock, its item, its new text and the swaps of its ports
type Dotenv struct {
	Name  string
	Item  Item
	Text  string
	Swaps []string
}

// EachDotenv gives yield each dotenv file of the cargo, one at a time. A file git does not ignore stops it, and the
// vars expand under --dry-run too, so the plan fails where the run would
func (loaded Cargo) EachDotenv(ctx context.Context, yield func(Dotenv) error) error {
	var inputs *dotenvInputs
	for _, item := range loaded.Cargo("files") {
		if !item.Dotenv {
			continue
		}

		for index, name := range item.Names {
			names := []string{name}
			if cargo.IsGlob(name) {
				var err error
				if names, err = cargo.Files(loaded.Hangar.Repo.MainPath, name); err != nil {
					return err
				}
			}

			check := loaded.CheckIgnored
			if item.Paired(index) {
				check = loaded.CheckPairTarget
			}

			for _, file := range names {
				if err := check(ctx, file); err != nil {
					return err
				}

				if inputs == nil {
					read, err := loaded.dotenvInputs(ctx)
					if err != nil {
						return err
					}
					inputs = &read
				}

				dotenv, err := loaded.dotenv(ctx, *inputs, item, index, file)
				if err != nil {
					return err
				}
				if err := yield(dotenv); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// dotenv renders the file of item at index, named file in the dock. A pair reads its source, never the target of main
func (loaded Cargo) dotenv(ctx context.Context, inputs dotenvInputs, item Item, index int, file string) (Dotenv, error) {
	vars := make([]cargo.Var, len(item.Vars))
	for i, variable := range item.Vars {
		value, err := inputs.shell.Expand(ctx, variable.Value)
		if err != nil {
			return Dotenv{}, err
		}
		vars[i] = cargo.Var{Name: variable.Name, Value: value}
	}

	from := file
	if item.Paired(index) {
		from = item.Sources[index]
	}

	text, err := loaded.dotenvSource(from)
	if err != nil {
		return Dotenv{}, err
	}

	text, swaps, err := cargo.Render(text, from, hosted(inputs.ports, item.Host), vars, inputs.block)
	if err != nil {
		return Dotenv{}, err
	}

	return Dotenv{Name: file, Item: item, Text: text, Swaps: swaps}, nil
}

// WriteDotenv writes dotenv into the dock. A file that was in mode share is a link to the one of main: bay replaces
// the link, never writes through it
func (loaded Cargo) WriteDotenv(dotenv Dotenv) error {
	file := filepath.Join(loaded.Dock.Path, dotenv.Name)
	if err := os.MkdirAll(filepath.Dir(file), 0o777); err != nil {
		return err
	}

	if info, err := os.Lstat(file); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		if err := os.Remove(file); err != nil {
			return err
		}
	}

	return os.WriteFile(file, []byte(dotenv.Text), 0o666)
}

// dotenvInputs is what each dotenv file takes: the moved ports, the shell that expands the vars, and the bay block
type dotenvInputs struct {
	ports []cargo.Port
	shell cargo.Shell
	block []cargo.Var
}

// dotenvInputs reads the inputs once. The ports come from the config of main: the one of the dock reads the very
// files WriteDotenv writes
func (loaded Cargo) dotenvInputs(ctx context.Context) (dotenvInputs, error) {
	main, err := loaded.Hangar.MainCompose(ctx)
	if err != nil {
		return dotenvInputs{}, err
	}

	sources, err := loaded.PortSources(ctx)
	if err != nil {
		return dotenvInputs{}, err
	}

	var ports []cargo.Port
	for _, move := range dock.Moved(main, loaded.Offset(), loaded.OffServices(), sources).PortMap() {
		// The host bay print-urls gives the port: the one of the dock, or of the dock that shares the service
		if move.Host == "" {
			move.Host = loaded.Host()
		}
		ports = append(ports, move)
	}

	// Compose reads the source path only once it exists, as for Vars
	info, err := os.Stat(loaded.SourcePath())
	vars, err := loaded.VarsWith(ctx, sources, err == nil && info.IsDir())
	if err != nil {
		return dotenvInputs{}, err
	}

	var block []cargo.Var
	for _, variable := range Block(vars) {
		// A stale BAY_PORT_* of the shell goes in empty
		block = append(block, cargo.Var{Name: variable.Name, Value: variable.Value})
	}

	return dotenvInputs{ports: ports, shell: cargo.Shell{Env: loaded.VarsEnviron(vars), Dir: loaded.SourcePath()},
		block: block}, nil
}

// hosted gives ports that move the host of a URL only for an item with host: true
func hosted(ports []cargo.Port, host bool) []cargo.Port {
	if host {
		return ports
	}

	plain := make([]cargo.Port, len(ports))
	for i, port := range ports {
		plain[i] = cargo.Port{From: port.From, To: port.To}
	}

	return plain
}

// dotenvSource gives the file the dock has, the one of main, or nothing, and stops on a directory
func (loaded Cargo) dotenvSource(name string) (string, error) {
	path, err := cargo.Source(name, loaded.SourcePath(), loaded.Hangar.Repo.MainPath)
	if err != nil || path == "" {
		return "", err
	}

	data, err := os.ReadFile(path)

	return string(data), err
}
