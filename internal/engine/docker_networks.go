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

// NetworkContainers asks docker ps, since docker network inspect leaves out stopped containers. The filter matches by
// name even once the network is gone.
func (docker Docker) NetworkContainers(ctx context.Context, network string) ([]string, error) {
	out, err := docker.run(ctx, "", nil, "ps", "-a", "--filter", "network="+network, "--format", "{{.Names}}")
	names := strings.Fields(out)
	slices.Sort(names)
	return names, err
}

// MissingNetworks also counts a network removed and made again under the same name: the container keeps the old ID,
// and Docker refuses it as it does a network that is gone.
func (docker Docker) MissingNetworks(ctx context.Context, project string) (map[string][]string, error) {
	ids, err := docker.projectIDs(ctx, project)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	format := "{{.Name}}{{range $name, $net := .NetworkSettings.Networks}} {{$name}}={{$net.NetworkID}}{{end}}"
	args := append([]string{"inspect", "--type", "container", "--format", format}, ids...)
	named, stderr, err := docker.capture(ctx, "", nil, args...)
	if err != nil {
		return nil, err
	}
	// A container removed since ps fails inspect for that ID alone: the others are still in the output.
	if stderr != nil && slices.ContainsFunc(strings.Split(strings.TrimSpace(*stderr), "\n"), func(line string) bool {
		return !removed.MatchString(line)
	}) {
		return nil, fmt.Errorf("docker inspect: %s", strings.TrimSpace(*stderr))
	}
	out, err := docker.run(ctx, "", nil, "network", "ls", "--no-trunc", "--format", "{{.Name}} {{.ID}}")
	if err != nil {
		return nil, err
	}
	exist := map[string]string{}
	for line := range strings.Lines(out) {
		if name, networkID, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			exist[name] = networkID
		}
	}
	gone := map[string][]string{}
	for line := range strings.Lines(named) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		for _, endpoint := range fields[1:] {
			network, containerID, _ := strings.Cut(endpoint, "=")
			// A container never started has no ID yet: only the name counts.
			if now, ok := exist[network]; !ok || containerID != "" && containerID != now {
				gone[network] = append(gone[network], strings.TrimPrefix(fields[0], "/"))
			}
		}
	}
	for _, names := range gone {
		slices.Sort(names)
	}
	return gone, nil
}

func (docker Docker) Disconnect(ctx context.Context, network, container string) error {
	notConnected := func(stderr string) bool {
		return missing.MatchString(stderr) || strings.Contains(stderr, "is not connected")
	}
	_, err := docker.network(ctx, "network disconnect", network+" "+container, "network disconnect "+network+" "+container,
		notConnected, "network", "disconnect", network, container)
	return err
}

func (docker Docker) RemoveNetwork(ctx context.Context, network string) (bool, error) {
	return docker.network(ctx, "network rm", network, "network rm "+network, missing.MatchString, "network", "rm", network)
}

// network runs one docker network call, logged as kind on subject, and says whether docker changed anything. A stderr
// that harmless accepts changed nothing, and any other fails with what, the call as the error names it
func (docker Docker) network(ctx context.Context, kind, subject, what string, harmless func(stderr string) bool,
	args ...string,
) (bool, error) {
	done := docker.did(kind, subject)
	defer docker.ended()
	_, stderr, err := docker.capture(ctx, "", nil, args...)
	switch {
	case err != nil:
		return false, err
	case stderr == nil:
		done(&err)
		return true, nil
	case harmless(*stderr):
		return false, nil
	}
	return false, fmt.Errorf("docker %s: %s", what, strings.TrimSpace(*stderr))
}

func (docker Docker) CreateNetwork(ctx context.Context, network string) (bool, error) {
	return docker.network(ctx, "network create", network, "network create "+network,
		func(stderr string) bool { return strings.Contains(stderr, "already exists") }, "network", "create", network)
}

func (docker Docker) Connect(ctx context.Context, network, container string, aliases []string) (bool, error) {
	args := []string{"network", "connect"}
	for _, alias := range aliases {
		args = append(args, "--alias", alias)
	}
	// The subject names what joins the network: the service, by its alias, or the container.
	subject := network + " " + container
	if len(aliases) > 0 {
		subject = network + " " + aliases[0]
	}
	connected := func(stderr string) bool {
		if !strings.Contains(stderr, "already exists") {
			return false
		}
		if docker.log != nil && !quiet(ctx) {
			docker.log.Unchanged("docker", "network connect", subject, "already connected")
		}
		return true
	}
	return docker.network(ctx, "network connect", subject, "network connect "+network+" "+container, connected,
		append(args, network, container)...)
}
