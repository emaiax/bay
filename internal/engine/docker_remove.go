package engine

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// missing matches the stderr of docker for a network or container that does not exist.
var missing = regexp.MustCompile(`(?i)not found|no such`)

// removed matches the stderr of docker inspect for a container that is gone, and no other failure such as a missing
// socket.
var removed = regexp.MustCompile(`(?i)no such (object|container)`)

func (d Docker) ComposeDown(ctx context.Context, project, dir string, unset []string) (err error) {
	defer d.did("compose down", "--remove-orphans")(&err)
	return d.watched(ctx, project, dir, unset, "down", "--remove-orphans")
}

func (d Docker) RemoveProject(ctx context.Context, project string) error {
	out, err := d.run(ctx, "", nil, "ps", "-aq", "--filter", projectLabel(project))
	if err != nil {
		return err
	}
	if containers := strings.Fields(out); len(containers) > 0 {
		if err := d.removeContainers(ctx, containers); err != nil {
			return err
		}
	}
	// By name: the ps filter of NetworkContainers matches no short ID.
	out, err = d.run(ctx, "", nil, "network", "ls", "--filter", projectLabel(project), "--format", "{{.Name}}")
	if err != nil {
		return err
	}
	for network := range strings.FieldsSeq(out) {
		left, err := d.NetworkContainers(ctx, network)
		if err != nil {
			return err
		}
		for _, c := range left {
			if err := d.Disconnect(ctx, network, c); err != nil {
				return err
			}
		}
		if _, err := d.RemoveNetwork(ctx, network); err != nil {
			return err
		}
	}
	return nil
}

func (d Docker) removeContainers(ctx context.Context, containers []string) (err error) {
	defer d.did("rm", count(containers))(&err)
	_, err = d.run(ctx, "", nil, append([]string{"rm", "-f", "-v"}, containers...)...)
	return err
}

func (d Docker) ProjectVolumes(ctx context.Context, project string) ([]string, error) {
	out, err := d.run(ctx, "", nil, "volume", "ls", "-q", "--filter", projectLabel(project))
	return strings.Fields(out), err
}

func (d Docker) RemoveVolume(ctx context.Context, name string) (err error) {
	defer d.did("volume rm", name)(&err)
	_, err = d.run(ctx, "", nil, "volume", "rm", name)
	return err
}

// NetworkContainers asks docker ps, since docker network inspect leaves out stopped containers. The filter matches by
// name even once the network is gone.
func (d Docker) NetworkContainers(ctx context.Context, network string) ([]string, error) {
	out, err := d.run(ctx, "", nil, "ps", "-a", "--filter", "network="+network, "--format", "{{.Names}}")
	names := strings.Fields(out)
	slices.Sort(names)
	return names, err
}

// MissingNetworks also counts a network removed and made again under the same name: the container keeps the old ID,
// and Docker refuses it as it does a network that is gone.
func (d Docker) MissingNetworks(ctx context.Context, project string) (map[string][]string, error) {
	ids, err := d.run(ctx, "", nil, "ps", "-aq", "--filter", projectLabel(project))
	if err != nil || strings.TrimSpace(ids) == "" {
		return nil, err
	}
	format := "{{.Name}}{{range $name, $net := .NetworkSettings.Networks}} {{$name}}={{$net.NetworkID}}{{end}}"
	args := append([]string{"inspect", "--type", "container", "--format", format}, strings.Fields(ids)...)
	named, stderr, err := d.capture(ctx, "", nil, args...)
	if err != nil {
		return nil, err
	}
	// A container removed since ps fails inspect for that ID alone: the others are still in the output.
	if stderr != nil && slices.ContainsFunc(strings.Split(strings.TrimSpace(*stderr), "\n"), func(l string) bool {
		return !removed.MatchString(l)
	}) {
		return nil, fmt.Errorf("docker inspect: %s", strings.TrimSpace(*stderr))
	}
	out, err := d.run(ctx, "", nil, "network", "ls", "--no-trunc", "--format", "{{.Name}} {{.ID}}")
	if err != nil {
		return nil, err
	}
	exist := map[string]string{}
	for line := range strings.Lines(out) {
		if name, id, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			exist[name] = id
		}
	}
	gone := map[string][]string{}
	for line := range strings.Lines(named) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		for _, endpoint := range fields[1:] {
			network, id, _ := strings.Cut(endpoint, "=")
			// A container never started has no ID yet: only the name counts.
			if now, ok := exist[network]; !ok || id != "" && id != now {
				gone[network] = append(gone[network], strings.TrimPrefix(fields[0], "/"))
			}
		}
	}
	for _, names := range gone {
		slices.Sort(names)
	}
	return gone, nil
}

func (d Docker) Disconnect(ctx context.Context, network, container string) error {
	done := d.did("network disconnect", network+" "+container)
	defer d.ended()
	_, stderr, err := d.capture(ctx, "", nil, "network", "disconnect", network, container)
	switch {
	case err != nil:
		return err
	case stderr == nil:
		done(&err)
		return nil
	case missing.MatchString(*stderr), strings.Contains(*stderr, "is not connected"):
		return nil
	}
	return fmt.Errorf("docker network disconnect %s %s: %s", network, container, strings.TrimSpace(*stderr))
}

func (d Docker) RemoveNetwork(ctx context.Context, network string) (bool, error) {
	done := d.did("network rm", network)
	defer d.ended()
	_, stderr, err := d.capture(ctx, "", nil, "network", "rm", network)
	switch {
	case err != nil:
		return false, err
	case stderr == nil:
		done(&err)
		return true, nil
	case missing.MatchString(*stderr):
		return false, nil
	}
	return false, fmt.Errorf("docker network rm %s: %s", network, strings.TrimSpace(*stderr))
}
