package cli

import "github.com/emaiax/bay/internal/workflow/run"

// containerTable gives the table of bay ps: one row per container, with ", out of memory" after the status of one
// the kernel killed for memory.
func containerTable(containers []run.Container) []string {
	rows := [][]string{{"SERVICE", "PROJECT", "STATE", "STATUS"}}
	for _, container := range containers {
		status := container.Status
		if container.OOM {
			status += ", out of memory"
		}
		rows = append(rows, []string{container.Service, container.Project, container.State, status})
	}
	return alignRows(rows)
}
