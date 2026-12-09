package engine

import (
	"context"
	"slices"
	"strings"
)

func projectLabel(project string) string { return "label=com.docker.compose.project=" + project }

func rows(out string) [][]string {
	var rows [][]string
	for line := range strings.SplitSeq(strings.TrimSuffix(out, "\n"), "\n") {
		if line != "" {
			rows = append(rows, strings.Split(line, "\t"))
		}
	}
	return rows
}

func cell(row []string, index int) string {
	if index < len(row) {
		return row[index]
	}
	return ""
}

func (docker Docker) Containers(ctx context.Context) (map[string][]Container, error) {
	// A literal \t: docker reads it as a tab, and the debug line shows it as typed.
	format := `{{.Label "com.docker.compose.project"}}\t{{.Label "com.docker.compose.service"}}\t{{.State}}\t{{.Status}}`
	out, err := docker.run(ctx, "", nil, "ps", "-a", "--filter", "label=com.docker.compose.project", "--format", format)
	if err != nil {
		return nil, err
	}
	byProject := map[string][]Container{}
	for _, row := range rows(out) {
		byProject[cell(row, 0)] = append(byProject[cell(row, 0)], Container{Service: cell(row, 1), State: cell(row, 2), Status: cell(row, 3)})
	}
	return byProject, nil
}

func (docker Docker) ContainerStates(ctx context.Context, project string) ([]ContainerState, error) {
	return docker.states(ctx, project, true)
}

// states reads the containers of project with one docker ps, and with oom their OOM flag with one docker inspect
func (docker Docker) states(ctx context.Context, project string, oom bool) ([]ContainerState, error) {
	format := `{{.Label "com.docker.compose.service"}}\t{{.State}}\t{{.Status}}\t{{.ID}}`
	out, err := docker.run(ctx, "", nil, "ps", "-a", "--filter", projectLabel(project), "--format", format)
	if err != nil {
		return nil, err
	}
	list := rows(out)
	slices.SortFunc(list, func(left, right []string) int { return slices.Compare(left, right) })
	states := make([]ContainerState, len(list))
	ids := make([]string, len(list))
	for i, row := range list {
		states[i] = ContainerState{Service: cell(row, 0), State: cell(row, 1), Status: cell(row, 2)}
		ids[i] = cell(row, 3)
	}
	if !oom || len(list) == 0 {
		return states, nil
	}
	// docker inspect prints one line per ID, in the order of its arguments
	flags, err := docker.run(ctx, "", nil, append([]string{"inspect", "-f", "{{.State.OOMKilled}}"}, ids...)...)
	if err != nil {
		return nil, err
	}
	for i, flag := range strings.Fields(flags) {
		if i < len(states) {
			states[i].OOM = flag == "true"
		}
	}
	return states, nil
}

func (docker Docker) RunningServices(ctx context.Context, project string) (map[string][]string, error) {
	format := `{{.Label "com.docker.compose.service"}}\t{{.Names}}`
	out, err := docker.run(ctx, "", nil, "ps", "--format", format, "--filter", projectLabel(project),
		"--filter", "status=running")
	if err != nil {
		return nil, err
	}
	running := map[string][]string{}
	for _, row := range rows(out) {
		running[cell(row, 0)] = append(running[cell(row, 0)], cell(row, 1))
	}
	return running, nil
}

func (docker Docker) ProjectContainers(ctx context.Context, project string) ([]string, error) {
	out, err := docker.run(ctx, "", nil, "ps", "-a", "--filter", projectLabel(project), "--format", "{{.Names}}")
	return strings.Fields(out), err
}

// projectIDs gives the IDs of every container of project, running or not
func (docker Docker) projectIDs(ctx context.Context, project string) ([]string, error) {
	out, err := docker.run(ctx, "", nil, "ps", "-aq", "--filter", projectLabel(project))
	return strings.Fields(out), err
}

func (docker Docker) ContainerCount(ctx context.Context, project string, running bool) (int, error) {
	args := []string{"ps", "-a", "-q", "--filter", projectLabel(project)}
	if running {
		// Filters on one key match any of their values.
		args = append(args, "--filter", "status=running", "--filter", "status=restarting", "--filter", "status=paused")
	}
	out, err := docker.run(ctx, "", nil, args...)
	if err != nil {
		return 0, err
	}
	return len(strings.Fields(out)), nil
}

func (docker Docker) RemoveProject(ctx context.Context, project string) error {
	containers, err := docker.projectIDs(ctx, project)
	if err != nil {
		return err
	}
	if len(containers) > 0 {
		if err := docker.removeContainers(ctx, containers); err != nil {
			return err
		}
	}
	// By name: the ps filter of NetworkContainers matches no short ID.
	out, err := docker.run(ctx, "", nil, "network", "ls", "--filter", projectLabel(project), "--format", "{{.Name}}")
	if err != nil {
		return err
	}
	for network := range strings.FieldsSeq(out) {
		left, err := docker.NetworkContainers(ctx, network)
		if err != nil {
			return err
		}
		for _, container := range left {
			if err := docker.Disconnect(ctx, network, container); err != nil {
				return err
			}
		}
		if _, err := docker.RemoveNetwork(ctx, network); err != nil {
			return err
		}
	}
	return nil
}

func (docker Docker) removeContainers(ctx context.Context, containers []string) (err error) {
	defer docker.did("rm", count(containers))(&err)
	_, err = docker.run(ctx, "", nil, append([]string{"rm", "-f", "-v"}, containers...)...)
	return err
}

func (docker Docker) Stop(ctx context.Context, containers []string) (err error) {
	if len(containers) == 0 {
		return nil
	}
	defer docker.did("stop", count(containers))(&err)
	_, err = docker.run(ctx, "", nil, append([]string{"stop"}, containers...)...)
	return err
}

func (docker Docker) Start(ctx context.Context, containers []string) (err error) {
	if len(containers) == 0 {
		return nil
	}
	defer docker.did("start", count(containers))(&err)
	_, err = docker.run(ctx, "", nil, append([]string{"start"}, containers...)...)
	return err
}
