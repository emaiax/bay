package bay

import (
	"regexp"
	"strings"
)

var notNameChar = regexp.MustCompile(`[^a-z0-9-]`)

// nameOf is the name of the worktree of branch: lowercase, each character outside a-z, 0-9 and - turned into -
func nameOf(branch string) string { return notNameChar.ReplaceAllString(strings.ToLower(branch), "-") }

// projectOf is the Compose project of a worktree. An empty name means main
func projectOf(project, name string) string {
	if name == "" {
		return project
	}
	return project + "-" + name
}

// networkOf is the network that joins the services of main in mode share to a worktree
func networkOf(project string) string { return project + "_bay" }

// hostOf is the host of a worktree. An empty name means main
func hostOf(project, name string) string {
	if name == "" {
		return project + ".localhost"
	}
	return name + "." + project + ".localhost"
}
