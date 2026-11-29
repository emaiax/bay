package bay

import (
	"cmp"
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/cargo"
	"github.com/emaiax/bay/internal/compose"
	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/worktree"
)

// Stack is the Compose stack of one checkout, and what follows from it: the project, the network and the variables.
// Tree is where Compose reads the files: the path of the checkout, or under bay dock --dry-run an export of its ref.
type Stack struct {
	Workspace *Workspace
	Checkout  worktree.Checkout
	Tree      string
}

func (s Stack) Path() string { return s.Checkout.Path }
func (s Stack) Project() string {
	return worktree.Project(s.Workspace.Config.Project, s.Checkout.Name())
}
func (s Stack) Network() string { return worktree.Network(s.Project()) }
func (s Stack) Host() string    { return worktree.Host(s.Workspace.Config.Project, s.Checkout.Name()) }

// DebugValue names the stack in .bay.env by its project.
func (s Stack) DebugValue() string { return s.Project() }

// Item is one cargo item with the mode the checkout gave it.
type Item struct {
	cargo.Item
	Mode string
}

// Cargo gives the items of list that the checkout does not skip, with their mode, in the order of the config.
func (s Stack) Cargo(list string) []Item {
	var items []Item
	for _, i := range s.Workspace.Config.Cargo.Of(list) {
		if mode, _ := s.Checkout.Modes.Get(i.ID); mode != "skip" {
			items = append(items, Item{i, mode})
		}
	}
	return items
}

// Modes gives the modes of the checkout by id.
func (s Stack) Modes() map[string]string { return s.modes() }

// Environ gives the environment of a command run in the checkout, as KEY=value: the one of bay with the variables of
// the stack set, and the stale BAY_* of the shell, the git variables of worktree.LocalEnv and DotenvNames unset.
func (s Stack) Environ(vars worktree.Vars) []string { return s.environ(vars, s.DotenvNames()) }

// VarsEnviron is Environ that keeps DotenvNames, for the dotenv vars that bay expands as it writes that .env.
func (s Stack) VarsEnviron(vars worktree.Vars) []string { return s.environ(vars, nil) }

func (s Stack) environ(vars worktree.Vars, unset []string) []string {
	env := map[string]string{}
	maps.Copy(env, s.Workspace.Env)
	for _, name := range append(slices.Clone(worktree.LocalEnv), unset...) {
		delete(env, name)
	}
	for _, v := range vars {
		if v.Unset {
			delete(env, v.Name)
		} else {
			env[v.Name] = v.Value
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
func (s Stack) DotenvNames() []string {
	if s.Checkout.Main() {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(s.Path(), ".env"))
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(cargo.Names(string(data)), func(name string) bool {
		upper := strings.ToUpper(name)
		return name == "PATH" || name == "HOME" || strings.HasPrefix(name, "DOCKER_") || strings.HasSuffix(upper, "_PROXY")
	})
}

func (s Stack) modes() map[string]string {
	m := map[string]string{}
	for _, mode := range s.Checkout.Modes {
		m[mode.ID] = mode.Mode
	}
	return m
}

// ShareServices are the services that main runs for the checkout.
func (s Stack) ShareServices() []string {
	return s.Workspace.Config.Cargo.ServicesIn(s.modes(), "share")
}

// SkipServices are the services that nobody runs for the checkout.
func (s Stack) SkipServices() []string { return s.Workspace.Config.Cargo.ServicesIn(s.modes(), "skip") }

// OffServices are the services that do not start in the checkout.
func (s Stack) OffServices() []string {
	off := s.ShareServices()
	for _, name := range s.SkipServices() {
		if !slices.Contains(off, name) {
			off = append(off, name)
		}
	}
	return off
}

// Compose is the docker compose config of the checkout without the override that bay writes, so its ports are those
// of the files, which bay moves by the offset. In a worktree a port that its .env moved already counts as main's.
func (s Stack) Compose(ctx context.Context) (compose.Compose, error) {
	c, err := s.Workspace.Engine.ComposeConfig(ctx, s.Project(), s.Tree, s.Workspace.ComposeFiles().File(),
		s.DotenvNames())
	if err != nil || s.Checkout.Main() {
		return c, err
	}
	main, err := s.Workspace.MainCompose(ctx)
	if err != nil {
		return compose.Compose{}, err
	}
	return c.Over(main), nil
}

// Offset is how far the checkout moves each port of main: 0 on main. A state file from before offsets has none, and
// its ports came from the dock and the step.
func (s Stack) Offset() int {
	if s.Checkout.Offset != nil {
		return *s.Checkout.Offset
	}
	return compose.DockOffset(s.Checkout.Dock, s.Workspace.Config.PortStep)
}

// Link is one TCP port the checkout publishes, with its URL.
type Link struct {
	Service string
	Target  int
	URL     string
}

// Owner gives whether an event is of the Compose project of the checkout: a container by its label, a volume or a
// network by the prefix Compose gives its name. A volume with a name of its own is no project's.
func (s Stack) Owner() func(engine.Event) bool {
	project := s.Project()
	prefix := project + "_"
	return func(e engine.Event) bool {
		if e.Type == "container" {
			return e.Attributes["com.docker.compose.project"] == project
		}
		return strings.HasPrefix(e.Name, prefix)
	}
}

// Links gives each TCP port the checkout publishes, in the order of the Compose file.
func (s Stack) Links(ctx context.Context) ([]Link, error) {
	c, err := s.Compose(ctx)
	if err != nil {
		return nil, err
	}
	var links []Link
	sources, err := s.PortSources(ctx)
	if err != nil {
		return nil, err
	}
	moved := c.Moved(s.Offset(), s.OffServices(), sources)
	if err := moved.CheckPorts(); err != nil {
		return nil, err
	}
	for _, p := range moved.TCPPorts() {
		links = append(links, Link{p.Service, p.Target, "http://" + cmp.Or(p.Host, s.Host()) + ":" + p.Published})
	}
	return links, nil
}

// PortSources gives, by service, the dock that runs each service the checkout shares from a dock, with the ports that
// dock publishes for it. A source that no longer serves the item is left out, so its ports are main's: bay start and
// bay link refuse it.
func (s Stack) PortSources(ctx context.Context) (map[string]compose.Source, error) {
	var sources map[string]compose.Source
	// One docker compose config per source dock, however many items come from it.
	read := map[string]compose.Override{}
	for _, item := range s.Workspace.Config.Cargo.Of("services") {
		from := s.Checkout.Sources[item.ID].From
		if from == "" || s.modes()[item.ID] != "share" {
			continue
		}
		if reason, err := s.Workspace.StillRuns(ctx, item.ID, from); err != nil || reason != "" {
			if err != nil {
				return nil, err
			}
			continue
		}
		c, _, err := s.Workspace.DockOf(ctx, from)
		if err != nil {
			return nil, err
		}
		dock := s.Workspace.StackFor(c, "")
		published, ok := read[c.Path]
		if !ok {
			files, err := dock.Compose(ctx)
			if err != nil {
				return nil, err
			}
			published = files.Moved(dock.Offset(), dock.OffServices(), nil)
			read[c.Path] = published
		}
		if sources == nil {
			sources = map[string]compose.Source{}
		}
		for _, name := range item.Names {
			sources[name] = compose.Source{Host: dock.Host(), Ports: published.Own(name)}
		}
	}
	return sources, nil
}

// Vars gives the variables for a child process. With no worktree there is no Compose to read, so BAY_PORT_* is
// missing.
func (s Stack) Vars(ctx context.Context) (worktree.Vars, error) {
	if info, err := os.Stat(s.Tree); err != nil || !info.IsDir() {
		return s.VarsWith(ctx, nil, false)
	}
	sources, err := s.PortSources(ctx)
	if err != nil {
		return nil, err
	}
	return s.VarsWith(ctx, sources, true)
}

// VarsWith is Vars with the sources of PortSources, for a caller that has them already, and BAY_PORT_* only with
// ports.
func (s Stack) VarsWith(ctx context.Context, sources map[string]compose.Source, ports bool) (worktree.Vars, error) {
	var portVars worktree.Vars
	if ports {
		c, err := s.Compose(ctx)
		if err != nil {
			return nil, err
		}
		env, err := c.Moved(s.Offset(), s.OffServices(), sources).Env()
		if err != nil {
			return nil, err
		}
		for _, v := range env {
			portVars = append(portVars, worktree.Var{Name: v.Name, Value: v.Value})
		}
	}
	vars := worktree.Env(s.Checkout, s.Workspace.Config, portVars, s.Workspace.Repo.Main)
	return worktree.Child(vars, s.Workspace.Env), nil
}
