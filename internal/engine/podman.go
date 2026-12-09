package engine

import (
	"context"
	"errors"

	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// Podman is a stub: the config accepts the name, and each call stops with an error that says so.
type Podman struct{}

var errPodman = errors.New("engine podman is not supported yet, use docker")

func (Podman) ComposeConfig(context.Context, string, string, string, []string) (parser.Compose, error) {
	return parser.Compose{}, errPodman
}

func (Podman) PlainComposeConfig(context.Context, string) (parser.Compose, error) {
	return parser.Compose{}, errPodman
}

func (Podman) Containers(context.Context) (map[string][]Container, error) { return nil, errPodman }

func (Podman) ContainerStates(context.Context, string) ([]ContainerState, error) {
	return nil, errPodman
}

func (Podman) ContainerCount(context.Context, string, bool) (int, error) { return 0, errPodman }

func (Podman) RunningServices(context.Context, string) (map[string][]string, error) {
	return nil, errPodman
}

func (Podman) ProjectContainers(context.Context, string) ([]string, error) { return nil, errPodman }

func (Podman) Volumes(context.Context) ([]string, error) { return nil, errPodman }

func (Podman) VolumeSizes(context.Context) (map[string]int64, error) { return nil, errPodman }

func (Podman) ComposeUp(context.Context, string, string, []string, ...string) error { return errPodman }

func (Podman) ComposeUpNoWait(context.Context, string, string, []string) error { return errPodman }

func (Podman) ComposeStop(context.Context, string, string, []string) error { return errPodman }

func (Podman) Stop(context.Context, []string) error { return errPodman }

func (Podman) Start(context.Context, []string) error { return errPodman }

func (Podman) CreateVolume(context.Context, string, string, string) error { return errPodman }

func (Podman) CopyVolume(context.Context, string, string) error { return errPodman }

func (Podman) CreateNetwork(context.Context, string) (bool, error) { return false, errPodman }

func (Podman) Connect(context.Context, string, string, []string) (bool, error) {
	return false, errPodman
}

func (Podman) ComposeDown(context.Context, string, string, []string) error { return errPodman }

func (Podman) RemoveProject(context.Context, string) error { return errPodman }

func (Podman) ProjectVolumes(context.Context, string) ([]string, error) { return nil, errPodman }

func (Podman) RemoveVolume(context.Context, string) error { return errPodman }

func (Podman) NetworkContainers(context.Context, string) ([]string, error) { return nil, errPodman }

func (Podman) MissingNetworks(context.Context, string) (map[string][]string, error) {
	return nil, errPodman
}

func (Podman) Disconnect(context.Context, string, string) error { return errPodman }

func (Podman) RemoveNetwork(context.Context, string) (bool, error) { return false, errPodman }

func (Podman) Events(context.Context, string, string, func(Event) error) error { return errPodman }
