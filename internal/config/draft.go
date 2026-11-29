package config

import (
	"regexp"
	"strings"
)

// SchemaURL is the JSON Schema of the config, which the first line of a draft gives the editor.
const SchemaURL = "https://raw.githubusercontent.com/emaiax/bay/main/schema/v1/config.json"

// ValidProject says whether name can be the project of a config, a DNS label.
func ValidProject(name string) bool { return projectName.MatchString(name) }

// Draft is the first config of a repo that bay init writes: every service and named volume as an item in mode fresh,
// with the modes of each list in a comment, for the operator to decide. base is left out when it is "". fixed are the
// volumes with a name of their own, which a worktree cannot get apart from main: they go in a comment only.
func Draft(project, base string, services, volumes, fixed []string) string {
	var b strings.Builder
	b.WriteString("# yaml-language-server: $schema=" + SchemaURL + "\n")
	b.WriteString("# A draft from docker compose config. Set the mode of each item, group the ones that change together\n")
	b.WriteString("# under one id with names, and add files and after commands. docs/spec/config.md lists every key.\n")
	b.WriteString("version: 1\nproject: " + quote(project) + "\n")
	if base != "" {
		b.WriteString("base: " + quote(base) + "\n")
	}
	if len(fixed) > 0 {
		b.WriteString("# Left out, a volume with a name of its own that every worktree would share with main: " +
			strings.Join(fixed, ", ") + "\n")
	}
	if len(services)+len(volumes) == 0 {
		b.WriteString("cargo: {}\n")
		return b.String()
	}
	b.WriteString("cargo:\n")
	taken := map[string]bool{}
	if len(services) > 0 {
		b.WriteString("  # fresh: the worktree runs its own. share: it uses the one of main. skip: nobody runs it.\n  services:\n")
		for _, s := range services {
			draftItem(&b, freeID(taken, s, "_service"), s)
		}
	}
	if len(volumes) > 0 {
		b.WriteString("  # fresh: an empty volume. copy: a copy of the data of main. share: the volume of main, never for a database.\n")
		b.WriteString("  volumes:\n")
		for _, v := range volumes {
			draftItem(&b, freeID(taken, v, "_volume"), v)
		}
	}
	return b.String()
}

// freeID gives name as an id, with suffix added until no id taken sets the same BAY_INHERIT_ variable, as web-app
// and web_app would.
func freeID(taken map[string]bool, name, suffix string) string {
	id := name
	for taken[EnvKey(id)] {
		id += suffix
	}
	taken[EnvKey(id)] = true
	return id
}

// draftItem writes one item in mode fresh, with name only when it is not the id.
func draftItem(b *strings.Builder, id, name string) {
	b.WriteString("    " + quote(id) + ":\n")
	if name != id {
		b.WriteString("      name: " + quote(name) + "\n")
	}
	b.WriteString("      mode: fresh\n")
}

// plainKey is a YAML 1.1 plain scalar that reads back as the same string.
var plainKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

// quote gives s as YAML reads it back as that string: plain when it can, else in double quotes.
func quote(s string) string {
	switch strings.ToLower(s) {
	case "y", "yes", "n", "no", "true", "false", "on", "off", "null", "~":
		return `"` + s + `"`
	}
	if plainKey.MatchString(s) {
		return s
	}
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}
