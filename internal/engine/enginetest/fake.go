// Package enginetest holds Fake, an engine.Engine for tests that records each call.
package enginetest

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/engine"
	"github.com/emaiax/bay/internal/engine/compose/parser"
)

// Fake answers from its fields and records each call in Calls, as "method arg arg".
type Fake struct {
	// Configs is the docker compose config JSON by project.
	Configs map[string]string
	// Projects gives the containers of each project. Containers, ContainerStates, ContainerCount, RunningServices
	// and ProjectContainers all read them, so no two can disagree
	Projects   map[string][]Container
	Sizes      map[string]int64
	VolumeList []string
	// Networks holds the networks that exist, and Connected each "network container" connected.
	Networks  []string
	Connected []string
	// Labeled gives the volumes by project label, and Attached the containers on each network
	Labeled  map[string][]string
	Attached map[string][]string
	// Missing gives, by project, each network that no longer exists with the containers that still name it.
	Missing map[string]map[string][]string
	// EventList is what Events gives, in order.
	EventList []engine.Event
	// Unset holds the unset of the last up, stop or down of each project.
	Unset map[string][]string
	// Fail makes the call of a method fail with its error.
	Fail  map[string]error
	Calls []string
}

var _ engine.Engine = (*Fake)(nil)

// Container is one container of a project of the fake
type Container struct {
	Name, Service, State, Status string
	OOM                          bool
}

// Running gives the running container name of service
func Running(name, service string) Container {
	return Container{Name: name, Service: service, State: "running"}
}

func (fake *Fake) record(method string, args ...string) {
	fake.Calls = append(fake.Calls, strings.TrimSpace(method+" "+strings.Join(args, " ")))
}

func (fake *Fake) unset(project string, names []string) {
	if fake.Unset == nil {
		fake.Unset = map[string][]string{}
	}
	fake.Unset[project] = names
}

func (fake *Fake) ComposeConfig(_ context.Context, project, dir, file string, _ []string) (parser.Compose, error) {
	fake.record("ComposeConfig", project, dir, file)
	if err := fake.Fail["ComposeConfig"]; err != nil {
		return parser.Compose{}, err
	}
	data, ok := fake.Configs[project]
	if !ok {
		return parser.Compose{}, fmt.Errorf("no config for %s", project)
	}
	return parser.Parse([]byte(data))
}

func (fake *Fake) PlainComposeConfig(_ context.Context, dir string) (parser.Compose, error) {
	fake.record("PlainComposeConfig", dir)
	if err := fake.Fail["PlainComposeConfig"]; err != nil {
		return parser.Compose{}, err
	}
	return parser.Parse([]byte(fake.Configs[""]))
}

func (fake *Fake) Containers(context.Context) (map[string][]engine.Container, error) {
	fake.record("Containers")
	if err := fake.Fail["Containers"]; err != nil {
		return nil, err
	}
	all := map[string][]engine.Container{}
	for project, containers := range fake.Projects {
		for _, container := range containers {
			all[project] = append(all[project], engine.Container{Service: container.Service, State: container.State,
				Status: container.Status})
		}
	}
	return all, nil
}

func (fake *Fake) ContainerStates(_ context.Context, project string) ([]engine.ContainerState, error) {
	fake.record("ContainerStates", project)
	if err := fake.Fail["ContainerStates"]; err != nil {
		return nil, err
	}
	var states []engine.ContainerState
	for _, container := range fake.Projects[project] {
		states = append(states, engine.ContainerState{Service: container.Service, State: container.State,
			Status: container.Status, OOM: container.OOM})
	}
	return states, nil
}

func (fake *Fake) ContainerCount(_ context.Context, project string, running bool) (int, error) {
	fake.record("ContainerCount", project)
	count := 0
	for _, container := range fake.Projects[project] {
		if !running || container.State == "running" || container.State == "restarting" || container.State == "paused" {
			count++
		}
	}
	return count, fake.Fail["ContainerCount"]
}

func (fake *Fake) RunningServices(_ context.Context, project string) (map[string][]string, error) {
	fake.record("RunningServices", project)
	running := map[string][]string{}
	for _, container := range fake.Projects[project] {
		if container.State == "running" {
			running[container.Service] = append(running[container.Service], container.Name)
		}
	}
	return running, fake.Fail["RunningServices"]
}

func (fake *Fake) ComposeUp(_ context.Context, project, dir string, unset []string, services ...string) error {
	fake.record("ComposeUp", append([]string{project, dir}, services...)...)
	fake.unset(project, unset)
	return fake.Fail["ComposeUp"]
}

func (fake *Fake) ComposeUpNoWait(_ context.Context, project, dir string, unset []string) error {
	fake.record("ComposeUpNoWait", project, dir)
	fake.unset(project, unset)
	return fake.Fail["ComposeUpNoWait"]
}

func (fake *Fake) ComposeStop(_ context.Context, project, dir string, unset []string) error {
	fake.record("ComposeStop", project, dir)
	fake.unset(project, unset)
	return fake.Fail["ComposeStop"]
}

func (fake *Fake) Stop(_ context.Context, containers []string) error {
	fake.record("Stop", containers...)
	return fake.Fail["Stop"]
}

func (fake *Fake) Start(_ context.Context, containers []string) error {
	fake.record("Start", containers...)
	return fake.Fail["Start"]
}

func (fake *Fake) CreateVolume(_ context.Context, name, project, key string) error {
	fake.record("CreateVolume", name, project, key)
	return fake.Fail["CreateVolume"]
}

func (fake *Fake) CopyVolume(_ context.Context, from, into string) error {
	fake.record("CopyVolume", from, into)
	return fake.Fail["CopyVolume"]
}

func (fake *Fake) CreateNetwork(_ context.Context, network string) (bool, error) {
	fake.record("CreateNetwork", network)
	if slices.Contains(fake.Networks, network) {
		return false, fake.Fail["CreateNetwork"]
	}
	fake.Networks = append(fake.Networks, network)
	return true, fake.Fail["CreateNetwork"]
}

func (fake *Fake) Connect(_ context.Context, network, container string, aliases []string) (bool, error) {
	fake.record("Connect", append([]string{network, container}, aliases...)...)
	key := network + " " + container
	if slices.Contains(fake.Connected, key) {
		return false, fake.Fail["Connect"]
	}
	fake.Connected = append(fake.Connected, key)
	return true, fake.Fail["Connect"]
}

func (fake *Fake) ProjectContainers(_ context.Context, project string) ([]string, error) {
	fake.record("ProjectContainers", project)
	var names []string
	for _, container := range fake.Projects[project] {
		names = append(names, container.Name)
	}
	return names, fake.Fail["ProjectContainers"]
}

func (fake *Fake) Volumes(context.Context) ([]string, error) {
	fake.record("Volumes")
	return fake.VolumeList, fake.Fail["Volumes"]
}

func (fake *Fake) VolumeSizes(context.Context) (map[string]int64, error) {
	fake.record("VolumeSizes")
	return fake.Sizes, fake.Fail["VolumeSizes"]
}

func (fake *Fake) ComposeDown(_ context.Context, project, dir string, unset []string) error {
	fake.record("ComposeDown", project, dir)
	fake.unset(project, unset)
	return fake.Fail["ComposeDown"]
}

func (fake *Fake) RemoveProject(_ context.Context, project string) error {
	fake.record("RemoveProject", project)
	return fake.Fail["RemoveProject"]
}

func (fake *Fake) ProjectVolumes(_ context.Context, project string) ([]string, error) {
	fake.record("ProjectVolumes", project)
	return fake.Labeled[project], fake.Fail["ProjectVolumes"]
}

func (fake *Fake) RemoveVolume(_ context.Context, name string) error {
	fake.record("RemoveVolume", name)
	return fake.Fail["RemoveVolume"]
}

func (fake *Fake) NetworkContainers(_ context.Context, network string) ([]string, error) {
	fake.record("NetworkContainers", network)
	return fake.Attached[network], fake.Fail["NetworkContainers"]
}

func (fake *Fake) MissingNetworks(_ context.Context, project string) (map[string][]string, error) {
	fake.record("MissingNetworks", project)
	return fake.Missing[project], fake.Fail["MissingNetworks"]
}

func (fake *Fake) Disconnect(_ context.Context, network, container string) error {
	fake.record("Disconnect", network, container)
	return fake.Fail["Disconnect"]
}

func (fake *Fake) RemoveNetwork(_ context.Context, network string) (bool, error) {
	fake.record("RemoveNetwork", network)
	index := slices.Index(fake.Networks, network)
	if index >= 0 {
		fake.Networks = slices.Delete(fake.Networks, index, index+1)
	}
	return index >= 0, fake.Fail["RemoveNetwork"]
}

func (fake *Fake) Events(_ context.Context, since, until string, handle func(engine.Event) error) error {
	fake.record("Events", since, until)
	for _, event := range fake.EventList {
		if err := handle(event); err != nil {
			return err
		}
	}
	return fake.Fail["Events"]
}
