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

func cell(row []string, i int) string {
	if i < len(row) {
		return row[i]
	}
	return ""
}

func (d Docker) Containers(ctx context.Context) (map[string][]Container, error) {
	// A literal \t: docker reads it as a tab, and the debug line shows it as typed.
	format := `{{.Label "com.docker.compose.project"}}\t{{.Label "com.docker.compose.service"}}\t{{.State}}\t{{.Status}}`
	out, err := d.run(ctx, "", nil, "ps", "-a", "--filter", "label=com.docker.compose.project", "--format", format)
	if err != nil {
		return nil, err
	}
	byProject := map[string][]Container{}
	for _, r := range rows(out) {
		byProject[cell(r, 0)] = append(byProject[cell(r, 0)], Container{Service: cell(r, 1), State: cell(r, 2), Status: cell(r, 3)})
	}
	return byProject, nil
}

func (d Docker) ContainerStates(ctx context.Context, project string) ([]ContainerState, error) {
	format := `{{.Label "com.docker.compose.service"}}\t{{.State}}\t{{.Status}}\t{{.ID}}`
	out, err := d.run(ctx, "", nil, "ps", "-a", "--filter", projectLabel(project), "--format", format)
	if err != nil {
		return nil, err
	}
	list := rows(out)
	slices.SortFunc(list, func(a, b []string) int { return slices.Compare(a, b) })
	states := make([]ContainerState, 0, len(list))
	for _, r := range list {
		oom, err := d.run(ctx, "", nil, "inspect", "-f", "{{.State.OOMKilled}}", cell(r, 3))
		if err != nil {
			return nil, err
		}
		states = append(states, ContainerState{Service: cell(r, 0), State: cell(r, 1), Status: cell(r, 2),
			OOM: strings.TrimSpace(oom) == "true"})
	}
	return states, nil
}

func (d Docker) Running(ctx context.Context, project, service string) ([]string, error) {
	out, err := d.run(ctx, "", nil, "ps", "-q", "--filter", projectLabel(project),
		"--filter", "label=com.docker.compose.service="+service, "--filter", "status=running")
	return strings.Fields(out), err
}

func (d Docker) ProjectContainers(ctx context.Context, project string) ([]string, error) {
	out, err := d.run(ctx, "", nil, "ps", "-a", "--filter", projectLabel(project), "--format", "{{.Names}}")
	return strings.Fields(out), err
}

func (d Docker) ContainerCount(ctx context.Context, project string, up bool) (int, error) {
	args := []string{"ps", "-a", "-q", "--filter", projectLabel(project)}
	if up {
		// Filters on one key match any of their values.
		args = append(args, "--filter", "status=running", "--filter", "status=restarting", "--filter", "status=paused")
	}
	out, err := d.run(ctx, "", nil, args...)
	if err != nil {
		return 0, err
	}
	return len(strings.Fields(out)), nil
}
