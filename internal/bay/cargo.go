package bay

import (
	"cmp"
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/bay/dock"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/engine/compose/parser"
	"github.com/emaiax/bay/internal/git"
)

// Cargo is what runs in a dock: its Compose stack, and what follows from it: the project, the network, the ports and
// the variables.
type Cargo struct {
	Hangar  *Hangar
	Dock    Dock
	preview string // bay dock --dry-run: the files of the ref, as the worktree does not exist yet
}

// SourcePath is where Compose and the cargo read the files: the dock, or the preview of its ref under bay dock --dry-run.
func (loaded Cargo) SourcePath() string { return cmp.Or(loaded.preview, loaded.Dock.Path) }

// Preview is the cargo read from the files of its ref in dir, for bay dock --dry-run, before the worktree exists.
func (loaded Cargo) Preview(dir string) Cargo {
	loaded.preview = dir
	return loaded
}

// Project, Network and Host name the Compose project of the dock, its bay network and its host
func (loaded Cargo) Project() string { return loaded.Dock.Project(loaded.Hangar.Config.Project) }
func (loaded Cargo) Network() string { return networkOf(loaded.Project()) }
func (loaded Cargo) Host() string    { return loaded.Dock.Host(loaded.Hangar.Config.Project) }

// Owner gives whether an event is of the Compose project of the dock: a container by its label, a volume or a
// network by the prefix Compose gives its name. A volume with a name of its own is no project's.
func (loaded Cargo) Owner() func(engine.Event) bool {
	project := loaded.Project()
	prefix := project + "_"
	return func(event engine.Event) bool {
		if event.Type == "container" {
			return event.Attributes["com.docker.compose.project"] == project
		}
		return strings.HasPrefix(event.Name, prefix)
	}
}

// Item is one cargo item with the mode the dock gave it.
type Item struct {
	cargo.Item
	Mode string
}

// Cargo gives the items of list that the dock does not skip, with their mode, in the order of the config.
func (loaded Cargo) Cargo(list string) []Item {
	var items []Item
	for _, item := range loaded.Hangar.Config.Cargo.Of(list) {
		if mode, _ := loaded.Dock.Modes.Get(item.ID); mode != "skip" {
			items = append(items, Item{item, mode})
		}
	}
	return items
}

// Modes gives the modes of the dock by id.
func (loaded Cargo) Modes() map[string]string { return loaded.Dock.Modes.Map() }

// ShareServices are the services that main runs for the dock.
func (loaded Cargo) ShareServices() []string {
	return loaded.Hangar.Config.Cargo.ServicesIn(loaded.Modes(), "share")
}

// skipServices are the services that nobody runs for the dock.
func (loaded Cargo) skipServices() []string {
	return loaded.Hangar.Config.Cargo.ServicesIn(loaded.Modes(), "skip")
}

// OffServices are the services that do not start in the dock.
func (loaded Cargo) OffServices() []string {
	modes, items := loaded.Modes(), loaded.Hangar.Config.Cargo
	return dock.Plan{MainServices: items.ServicesIn(modes, "share"), Skip: items.ServicesIn(modes, "skip")}.Off()
}

// Environ gives the environment of a command run in the dock, as KEY=value: the one of bay with the variables of
// the stack set, and the stale BAY_* of the shell, the git variables of git.LocalEnv and DotenvNames unset.
func (loaded Cargo) Environ(vars Vars) []string { return loaded.environ(vars, loaded.DotenvNames()) }

// VarsEnviron is Environ that keeps DotenvNames, for the dotenv vars that bay expands as it writes that .env.
func (loaded Cargo) VarsEnviron(vars Vars) []string { return loaded.environ(vars, nil) }

func (loaded Cargo) environ(vars Vars, unset []string) []string {
	env := map[string]string{}
	maps.Copy(env, loaded.Hangar.Env)
	for _, name := range append(slices.Clone(git.LocalEnv), unset...) {
		delete(env, name)
	}
	for _, variable := range vars {
		if variable.Unset {
			delete(env, variable.Name)
		} else {
			env[variable.Name] = variable.Value
		}
	}
	list := make([]string, 0, len(env))
	for _, name := range slices.Sorted(maps.Keys(env)) {
		list = append(list, name+"="+env[name])
	}
	return list
}

// DotenvNames gives the names that the .env of a worktree sets. Compose takes a variable of its shell over the .env,
// so bay drops these from Compose and the commands it runs there, and the .env it wrote wins over a shell of main.
// Main gives none, as does a .env bay cannot read, which Compose reports itself. The names that docker and the shell
// read only from their own environment stay.
func (loaded Cargo) DotenvNames() []string {
	if loaded.Dock.IsMain() {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(loaded.Dock.Path, ".env"))
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(cargo.Names(string(data)), func(name string) bool {
		upper := strings.ToUpper(name)
		return name == "PATH" || name == "HOME" || strings.HasPrefix(name, "DOCKER_") || strings.HasSuffix(upper, "_PROXY")
	})
}

// Link is one TCP port the dock publishes, with its URL.
type Link struct {
	Service string
	Target  int
	URL     string
}

// Links gives each TCP port the dock publishes, in the order of the Compose file.
func (loaded Cargo) Links(ctx context.Context) ([]Link, error) {
	composed, err := loaded.Compose(ctx)
	if err != nil {
		return nil, err
	}
	var links []Link
	sources, err := loaded.PortSources(ctx)
	if err != nil {
		return nil, err
	}
	moved := dock.Moved(composed, loaded.Offset(), loaded.OffServices(), sources)
	if err := moved.CheckPorts(); err != nil {
		return nil, err
	}
	for _, port := range moved.TCPPorts() {
		links = append(links, Link{port.Service, port.Target, "http://" + cmp.Or(port.Host, loaded.Host()) + ":" + port.Published})
	}
	return links, nil
}

// Vars gives the variables for a child process. With no worktree there is no Compose to read, so BAY_PORT_* is
// missing.
func (loaded Cargo) Vars(ctx context.Context) (Vars, error) {
	if info, err := os.Stat(loaded.SourcePath()); err != nil || !info.IsDir() {
		return loaded.VarsWith(ctx, nil, false)
	}
	sources, err := loaded.PortSources(ctx)
	if err != nil {
		return nil, err
	}
	return loaded.VarsWith(ctx, sources, true)
}

// VarsWith is Vars with the sources of PortSources, for a caller that has them already, and BAY_PORT_* only with
// ports.
func (loaded Cargo) VarsWith(ctx context.Context, sources map[string]dock.Source, ports bool) (Vars, error) {
	var portVars Vars
	if ports {
		composed, err := loaded.Compose(ctx)
		if err != nil {
			return nil, err
		}
		env, err := dock.Moved(composed, loaded.Offset(), loaded.OffServices(), sources).Env()
		if err != nil {
			return nil, err
		}
		for _, variable := range env {
			portVars = append(portVars, Var{Name: variable.Name, Value: variable.Value})
		}
	}
	vars := dockEnv(loaded.Dock, loaded.Hangar.Config, portVars, loaded.Hangar.Repo.MainPath)
	return child(vars, loaded.Hangar.Env), nil
}

// PortSources gives, by service, the source dock of each service this dock shares from another dock, with the ports
// the source publishes for it. A source that no longer serves the item is left out, so its ports are main's: bay start and
// bay link refuse it.
func (loaded Cargo) PortSources(ctx context.Context) (map[string]dock.Source, error) {
	var sources map[string]dock.Source
	// One docker compose config per source dock, however many items come from it.
	read := map[string]dock.Override{}
	for _, item := range loaded.Hangar.Config.Cargo.Of("services") {
		from := loaded.Dock.Sources[item.ID].From
		if from == "" || loaded.Modes()[item.ID] != "share" {
			continue
		}
		if reason, err := loaded.Hangar.StillRuns(ctx, item.ID, from); err != nil || reason != "" {
			if err != nil {
				return nil, err
			}
			continue
		}
		runs, ok, err := loaded.Hangar.Repo.DockOf(ctx, from)
		if err != nil {
			return nil, err
		}
		// Undocked by another bay since StillRuns: skipped, as a source StillRuns refuses
		if !ok {
			continue
		}
		source := loaded.Hangar.Load(runs)
		published, ok := read[runs.Path]
		if !ok {
			files, err := source.Compose(ctx)
			if err != nil {
				return nil, err
			}
			published = dock.Moved(files, source.Offset(), source.OffServices(), nil)
			read[runs.Path] = published
		}
		if sources == nil {
			sources = map[string]dock.Source{}
		}
		for _, name := range item.Names {
			sources[name] = dock.Source{Host: source.Host(), Ports: published.Own(name)}
		}
	}
	return sources, nil
}

// Compose is the docker compose config of the dock without the override that bay writes, so its ports are those
// of the files, which bay moves by the offset. In a worktree a port that its .env moved already counts as main's.
func (loaded Cargo) Compose(ctx context.Context) (parser.Compose, error) {
	composed, err := loaded.Hangar.composeConfig(ctx, loaded.Project(), loaded.SourcePath(), loaded.Hangar.Repo.ComposeFiles().File(),
		loaded.DotenvNames())
	if err != nil || loaded.Dock.IsMain() {
		return composed, err
	}
	main, err := loaded.Hangar.MainCompose(ctx)
	if err != nil {
		return parser.Compose{}, err
	}
	return composed.Over(main), nil
}

// Offset is how far the dock moves each port of main: 0 on main. A state file from before offsets has none, and
// its ports came from the dock and the step.
func (loaded Cargo) Offset() int {
	if loaded.Dock.Offset != nil {
		return *loaded.Dock.Offset
	}
	return dock.SlotOffset(loaded.Dock.Slot, loaded.Hangar.Config.PortStep)
}

// DebugValue names the dock in .bay.env by its project.
func (loaded Cargo) DebugValue() string { return loaded.Project() }

// dockEnv gives the BAY_* variables of a dock. ports are its BAY_PORT_*, from the Compose files.
func dockEnv(docked Dock, settings config.Config, ports Vars, main string) Vars {
	project := docked.Project(settings.Project)
	var vars Vars
	if !docked.IsMain() {
		vars = vars.Set("BAY_NAME", docked.Name())
	}
	vars = vars.Set("BAY_DOCK", strconv.Itoa(docked.Slot)).
		Set("BAY_PROJECT", project).
		Set("COMPOSE_PROJECT_NAME", project).
		Set("BAY_HOST", docked.Host(settings.Project)).
		Set("BAY_MAIN", main).
		Set("BAY_CONFIG_DIR", settings.Dir())
	for _, mode := range docked.Modes {
		vars = vars.Set("BAY_INHERIT_"+config.EnvKey(mode.ID), mode.Mode)
	}
	for _, variable := range ports {
		vars = vars.Set(variable.Name, variable.Value)
	}
	return vars
}

// DockVolumes returns the Docker volumes of the dock: named <project>_..., or with the Compose label of its project.
// A volume in mode share keeps the name of main, so it is never one of them
func (loaded Cargo) DockVolumes(ctx context.Context) ([]string, error) {
	project := loaded.Project()

	all, err := loaded.Hangar.Engine.Volumes(ctx)
	if err != nil {
		return nil, err
	}

	labeled, err := loaded.Hangar.Engine.ProjectVolumes(ctx, project)
	if err != nil {
		return nil, err
	}

	var volumes []string
	for _, volume := range all {
		if strings.HasPrefix(volume, project+"_") && !slices.Contains(volumes, volume) {
			volumes = append(volumes, volume)
		}
	}

	for _, volume := range labeled {
		if !slices.Contains(volumes, volume) {
			volumes = append(volumes, volume)
		}
	}

	return volumes, nil
}
