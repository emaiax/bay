package cli

import "github.com/emaiax/bay/internal/bay"

// ContainerTable gives the table of bay ps: one row per container, with ", out of memory" after the status of one
// the kernel killed for memory.
func ContainerTable(containers []bay.Container) []string {
	rows := [][]string{{"SERVICE", "PROJECT", "STATE", "STATUS"}}
	for _, c := range containers {
		status := c.Status
		if c.OOM {
			status += ", out of memory"
		}
		rows = append(rows, []string{c.Service, c.Project, c.State, status})
	}
	return Table(rows)
}
