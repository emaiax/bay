package worktree

import (
	"regexp"
	"strings"

	"github.com/emaiax/bay/internal/config"
)

var notNameChar = regexp.MustCompile(`[^a-z0-9-]`)

// Name is the name of the worktree of branch: lowercase, each character outside a-z, 0-9 and - turned into -.
func Name(branch string) string { return notNameChar.ReplaceAllString(strings.ToLower(branch), "-") }

// Project is the Compose project of a checkout. An empty name means main.
func Project(project, name string) string {
	if name == "" {
		return project
	}
	return project + "-" + name
}

// Network is the network that joins the services of main in mode share to a worktree.
func Network(project string) string { return project + "_bay" }

// Host is the host of a checkout. An empty name means main.
func Host(project, name string) string {
	if name == "" {
		return project + ".localhost"
	}
	return name + "." + project + ".localhost"
}

// EnvKey is an id as part of a variable name: BAY_INHERIT_<KEY>.
func EnvKey(id string) string { return config.EnvKey(id) }
