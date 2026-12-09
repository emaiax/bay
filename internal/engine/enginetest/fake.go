// Package enginetest holds Fake, an engine.Engine for tests that records each call.
package enginetest

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/compose"
	"github.com/emaiax/bay/internal/engine"
)

// Fake answers from its fields and records each call in Calls, as "method arg arg".
type Fake struct {
	// Configs is the docker compose config JSON by project.
	Configs    map[string]string
	All        map[string][]engine.Container
	States     map[string][]engine.ContainerState
	Sizes      map[string]int64
	VolumeList []string
	// RunningIDs gives the running containers of each "project/service".
	RunningIDs map[string][]string
	// Networks holds the networks that exist, and Connected each "network container" connected.
	Networks  []string
	Connected []string
	// Names gives the container names of each project, Labeled the volumes by project label, and Attached the
	// containers on each network.
	Names    map[string][]string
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

func (f *Fake) record(method string, args ...string) {
	f.Calls = append(f.Calls, strings.TrimSpace(method+" "+strings.Join(args, " ")))
}

func (f *Fake) unset(project string, names []string) {
	if f.Unset == nil {
		f.Unset = map[string][]string{}
	}
	f.Unset[project] = names
}

func (f *Fake) ComposeConfig(_ context.Context, project, dir, file string, _ []string) (compose.Compose, error) {
	f.record("ComposeConfig", project, dir, file)
	data, ok := f.Configs[project]
	if !ok {
		return compose.Compose{}, fmt.Errorf("no config for %s", project)
	}
	return compose.Parse([]byte(data))
}

func (f *Fake) PlainComposeConfig(_ context.Context, dir string) (compose.Compose, error) {
	f.record("PlainComposeConfig", dir)
	return compose.Parse([]byte(f.Configs[""]))
}

func (f *Fake) Containers(context.Context) (map[string][]engine.Container, error) {
	f.record("Containers")
	return f.All, nil
}

func (f *Fake) ContainerStates(_ context.Context, project string) ([]engine.ContainerState, error) {
	f.record("ContainerStates", project)
	return f.States[project], nil
}

func (f *Fake) ContainerCount(_ context.Context, project string, up bool) (int, error) {
	f.record("ContainerCount", project)
	n := 0
	for _, s := range f.States[project] {
		if !up || s.State == "running" || s.State == "restarting" || s.State == "paused" {
			n++
		}
	}
	return n, f.Fail["ContainerCount"]
}

func (f *Fake) Running(_ context.Context, project, service string) ([]string, error) {
	f.record("Running", project, service)
	return f.RunningIDs[project+"/"+service], f.Fail["Running"]
}

func (f *Fake) ComposeUp(_ context.Context, project, dir string, unset []string, services ...string) error {
	f.record("ComposeUp", append([]string{project, dir}, services...)...)
	f.unset(project, unset)
	return f.Fail["ComposeUp"]
}

func (f *Fake) ComposeUpNoWait(_ context.Context, project, dir string, unset []string) error {
	f.record("ComposeUpNoWait", project, dir)
	f.unset(project, unset)
	return f.Fail["ComposeUpNoWait"]
}

func (f *Fake) ComposeStop(_ context.Context, project, dir string, unset []string) error {
	f.record("ComposeStop", project, dir)
	f.unset(project, unset)
	return f.Fail["ComposeStop"]
}

func (f *Fake) Stop(_ context.Context, containers []string) error {
	f.record("Stop", containers...)
	return f.Fail["Stop"]
}

func (f *Fake) Start(_ context.Context, containers []string) error {
	f.record("Start", containers...)
	return f.Fail["Start"]
}

func (f *Fake) CreateVolume(_ context.Context, name, project, key string) error {
	f.record("CreateVolume", name, project, key)
	return f.Fail["CreateVolume"]
}

func (f *Fake) CopyVolume(_ context.Context, from, to string) error {
	f.record("CopyVolume", from, to)
	return f.Fail["CopyVolume"]
}

func (f *Fake) CreateNetwork(_ context.Context, network string) (bool, error) {
	f.record("CreateNetwork", network)
	if slices.Contains(f.Networks, network) {
		return false, f.Fail["CreateNetwork"]
	}
	f.Networks = append(f.Networks, network)
	return true, f.Fail["CreateNetwork"]
}

func (f *Fake) Connect(_ context.Context, network, container string, aliases []string) (bool, error) {
	f.record("Connect", append([]string{network, container}, aliases...)...)
	key := network + " " + container
	if slices.Contains(f.Connected, key) {
		return false, f.Fail["Connect"]
	}
	f.Connected = append(f.Connected, key)
	return true, f.Fail["Connect"]
}

func (f *Fake) ProjectContainers(_ context.Context, project string) ([]string, error) {
	f.record("ProjectContainers", project)
	return f.Names[project], nil
}

func (f *Fake) Volumes(context.Context) ([]string, error) {
	f.record("Volumes")
	return f.VolumeList, f.Fail["Volumes"]
}

func (f *Fake) VolumeSizes(context.Context) (map[string]int64, error) {
	f.record("VolumeSizes")
	return f.Sizes, nil
}

func (f *Fake) ComposeDown(_ context.Context, project, dir string, unset []string) error {
	f.record("ComposeDown", project, dir)
	f.unset(project, unset)
	return f.Fail["ComposeDown"]
}

func (f *Fake) RemoveProject(_ context.Context, project string) error {
	f.record("RemoveProject", project)
	return f.Fail["RemoveProject"]
}

func (f *Fake) ProjectVolumes(_ context.Context, project string) ([]string, error) {
	f.record("ProjectVolumes", project)
	return f.Labeled[project], nil
}

func (f *Fake) RemoveVolume(_ context.Context, name string) error {
	f.record("RemoveVolume", name)
	return f.Fail["RemoveVolume"]
}

func (f *Fake) NetworkContainers(_ context.Context, network string) ([]string, error) {
	f.record("NetworkContainers", network)
	return f.Attached[network], nil
}

func (f *Fake) MissingNetworks(_ context.Context, project string) (map[string][]string, error) {
	f.record("MissingNetworks", project)
	return f.Missing[project], f.Fail["MissingNetworks"]
}

func (f *Fake) Disconnect(_ context.Context, network, container string) error {
	f.record("Disconnect", network, container)
	return f.Fail["Disconnect"]
}

func (f *Fake) RemoveNetwork(_ context.Context, network string) (bool, error) {
	f.record("RemoveNetwork", network)
	i := slices.Index(f.Networks, network)
	if i >= 0 {
		f.Networks = slices.Delete(f.Networks, i, i+1)
	}
	return i >= 0, f.Fail["RemoveNetwork"]
}

func (f *Fake) Events(_ context.Context, since, until string, fn func(engine.Event) error) error {
	f.record("Events", since, until)
	for _, e := range f.EventList {
		if err := fn(e); err != nil {
			return err
		}
	}
	return f.Fail["Events"]
}
