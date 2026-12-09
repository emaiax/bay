// Package engine is the container tool that engine: of the config picks. The rest of bay calls only Engine.
package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// Engine is every call bay makes to the container tool, by group. A new call goes here first.
type Engine interface {
	// ComposeConfig reads the config of a project in dir. file, when set, is the one Compose file to read, which
	// leaves out the override Compose would add by itself. It runs without the variables of unset, as up does.
	ComposeConfig(ctx context.Context, project, dir, file string, unset []string) (parser.Compose, error)
	// PlainComposeConfig reads dir as a user runs Compose there: the project comes from the files.
	PlainComposeConfig(ctx context.Context, dir string) (parser.Compose, error)

	// Containers gives every container of every Compose project, by project, in one call.
	Containers(ctx context.Context) (map[string][]Container, error)
	// ContainerStates gives each container of a project, running or not, sorted.
	ContainerStates(ctx context.Context, project string) ([]ContainerState, error)
	// ContainerCount counts the containers of a project in one call: every one, or with running those compose stop stops,
	// running, restarting or paused.
	ContainerCount(ctx context.Context, project string, running bool) (int, error)
	// RunningServices gives the names of the running containers of each service of a project, in one call.
	RunningServices(ctx context.Context, project string) (map[string][]string, error)
	// ProjectContainers gives the names of the containers of a project, running or not.
	ProjectContainers(ctx context.Context, project string) ([]string, error)

	// ComposeUp runs docker compose up -d --wait for the project in dir, or for the named services only. Up, stop and
	// down run without the variables of unset, so Compose reads them from the .env of dir.
	ComposeUp(ctx context.Context, project, dir string, unset []string, services ...string) error
	// ComposeUpNoWait runs docker compose up -d for the project in dir, which returns once Compose started the
	// containers, before any healthcheck passes.
	ComposeUpNoWait(ctx context.Context, project, dir string, unset []string) error
	// ComposeStop stops the containers of the project and keeps them.
	ComposeStop(ctx context.Context, project, dir string, unset []string) error
	// Stop and Start stop and start containers by ID.
	Stop(ctx context.Context, containers []string) error
	Start(ctx context.Context, containers []string) error

	Volumes(ctx context.Context) ([]string, error)
	// VolumeSizes gives the size of each volume in bytes.
	VolumeSizes(ctx context.Context) (map[string]int64, error)
	// CreateVolume creates a volume with the labels of Compose, so Compose adopts it and down -v removes it.
	CreateVolume(ctx context.Context, name, project, key string) error
	// CopyVolume copies every file of one volume into another.
	CopyVolume(ctx context.Context, from, into string) error

	// CreateNetwork creates a network, false when it was there already.
	CreateNetwork(ctx context.Context, network string) (bool, error)
	// Connect connects a container to a network under aliases, false when it was on it already.
	Connect(ctx context.Context, network, container string, aliases []string) (bool, error)
	// ComposeDown runs docker compose down --remove-orphans for the project in dir.
	ComposeDown(ctx context.Context, project, dir string, unset []string) error
	// RemoveProject removes the containers and networks of a project by Compose label, for a Compose that cannot run.
	RemoveProject(ctx context.Context, project string) error
	// ProjectVolumes gives the volumes with the Compose label of a project.
	ProjectVolumes(ctx context.Context, project string) ([]string, error)
	RemoveVolume(ctx context.Context, name string) error
	// NetworkContainers gives the names of the containers on a network, running or not, sorted. A stopped container
	// still names a network that was removed under it.
	NetworkContainers(ctx context.Context, network string) ([]string, error)
	// MissingNetworks gives each network that a container of the project names but that no longer exists, or exists
	// again under a new ID, with those containers, sorted. Docker refuses to start such a container.
	MissingNetworks(ctx context.Context, project string) (map[string][]string, error)
	// Disconnect takes a container off a network. A network or container that is gone is no error.
	Disconnect(ctx context.Context, network, container string) error
	// RemoveNetwork removes a network, false when it did not exist.
	RemoveNetwork(ctx context.Context, network string) (bool, error)

	// Events gives each event of the containers, volumes and networks to handle, from since until ctx ends, handle
	// fails, or until.
	Events(ctx context.Context, since, until string, handle func(Event) error) error
}

type quietKey struct{}

// Quietly gives a ctx under which a call that changes nothing logs nothing, for a check that runs on every start, as
// the reconnect of the docks after an up of main.
func Quietly(ctx context.Context) context.Context { return context.WithValue(ctx, quietKey{}, true) }

func quiet(ctx context.Context) bool { return ctx.Value(quietKey{}) != nil }

// Container is one container of a project, as bay ls lists it.
type Container struct {
	Service string `json:"service"`
	State   string `json:"state"`
	Status  string `json:"status"`
}

// ContainerState is one container as bay ps lists it. OOM says the kernel killed it for lack of memory.
type ContainerState struct {
	Service, State, Status string
	OOM                    bool
}

// Logger is where an engine logs its commands (Debug), each call that changes state as it starts (Calling), the events
// of a Compose call that changes state (Progress, nil under --quiet, done ends it), what each call did with its time
// (Engine), and each call that found nothing to change, with why (Unchanged).
type Logger interface {
	Debug(message string)
	Calling(tool, kind, subject string)
	// Ended says the call that started ended with nothing to report: it failed, or it found nothing to change.
	Ended()
	Progress(project string) (event func(ComposeLine), done func())
	Engine(tool, kind, subject string, took time.Duration)
	Unchanged(tool, kind, subject, why string)
}

// ComposeLine is one line of a Compose call run with --progress json: a resource and its state, or a message.
type ComposeLine struct {
	// ID is the resource, such as "Container orbit-terra-1", and Parent the one it belongs to, as the image of a
	// layer it pulls.
	ID, Parent string
	// Status is Working, Done or Error. Text is what happens, such as Waiting or Healthy, and Details how far.
	Status, Text, Details string
	// Message is a line with no resource: a warning or an error of Compose, at Level, or a line that is no JSON.
	Message, Level string
}

// String is the event as one line of text, for the end of the output an error keeps.
func (line ComposeLine) String() string {
	if line.ID == "" {
		return line.Message
	}
	return strings.TrimSpace(line.ID + " " + line.Text + " " + line.Details)
}

// For gives the engine of a name the config accepts, which runs each call in a process group of groups with env, the
// environment of bay as KEY=value
func For(name string, log Logger, cwd string, groups *Groups, env []string) (Engine, error) {
	switch name {
	case "docker":
		return NewDocker(log, cwd).Grouped(groups).WithEnv(env), nil
	case "podman":
		return Podman{}, nil
	}
	return nil, fmt.Errorf("unknown engine %s", name)
}
