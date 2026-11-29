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

func (d Docker) ComposeDown(ctx context.Context, project, dir string, unset []string) (err error) {
	defer d.did("compose down", project)(&err)
	return d.show(ctx, project, dir, unset, "down", "--remove-orphans")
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
	out, err = d.run(ctx, "", nil, "network", "ls", "-q", "--filter", projectLabel(project))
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

func (d Docker) NetworkContainers(ctx context.Context, network string) ([]string, error) {
	out, stderr, err := d.capture(ctx, "", nil, "network", "inspect", "--format", "{{range .Containers}}{{.Name}} {{end}}", network)
	switch {
	case err != nil:
		return nil, err
	case stderr == nil:
		names := strings.Fields(out)
		slices.Sort(names)
		return names, nil
	case missing.MatchString(*stderr):
		return nil, nil
	}
	return nil, fmt.Errorf("docker network inspect %s: %s", network, strings.TrimSpace(*stderr))
}

func (d Docker) Disconnect(ctx context.Context, network, container string) error {
	done := d.did("network disconnect", network)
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
