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
	var builder strings.Builder
	builder.WriteString("# yaml-language-server: $schema=" + SchemaURL + "\n")
	builder.WriteString("# A draft from docker compose config. Set the mode of each item, group the ones that change together\n")
	builder.WriteString("# under one id with names, and add files and after commands. docs/spec/config.md lists every key.\n")
	builder.WriteString("version: 1\nproject: " + quote(project) + "\n")
	if base != "" {
		builder.WriteString("base: " + quote(base) + "\n")
	}
	if len(fixed) > 0 {
		builder.WriteString("# Left out, a volume with a name of its own that every worktree would share with main: " +
			strings.Join(fixed, ", ") + "\n")
	}
	if len(services)+len(volumes) == 0 {
		builder.WriteString("cargo: {}\n")
		return builder.String()
	}
	builder.WriteString("cargo:\n")
	taken := map[string]bool{}
	if len(services) > 0 {
		builder.WriteString("  # fresh: the worktree runs its own. share: it uses the one of main. skip: nobody runs it.\n  services:\n")
		for _, service := range services {
			draftItem(&builder, freeID(taken, service, "_service"), service)
		}
	}
	if len(volumes) > 0 {
		builder.WriteString("  # fresh: an empty volume. copy: a copy of the data of main. share: the volume of main, never for a database.\n")
		builder.WriteString("  volumes:\n")
		for _, volume := range volumes {
			draftItem(&builder, freeID(taken, volume, "_volume"), volume)
		}
	}
	return builder.String()
}

// freeID gives name as an id, with suffix added until no id taken sets the same BAY_INHERIT_ variable, as web-app
// and web_app would.
func freeID(taken map[string]bool, name, suffix string) string {
	itemID := name
	for taken[EnvKey(itemID)] {
		itemID += suffix
	}
	taken[EnvKey(itemID)] = true
	return itemID
}

// draftItem writes one item in mode fresh, with name only when it is not the id.
func draftItem(builder *strings.Builder, itemID, name string) {
	builder.WriteString("    " + quote(itemID) + ":\n")
	if name != itemID {
		builder.WriteString("      name: " + quote(name) + "\n")
	}
	builder.WriteString("      mode: fresh\n")
}

// plainKey is a YAML 1.1 plain scalar that reads back as the same string.
var plainKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

// quote gives text as YAML reads it back as that string: plain when it can, else in double quotes.
func quote(text string) string {
	switch strings.ToLower(text) {
	case "y", "yes", "n", "no", "true", "false", "on", "off", "null", "~":
		return `"` + text + `"`
	}
	if plainKey.MatchString(text) {
		return text
	}
	return `"` + strings.ReplaceAll(strings.ReplaceAll(text, `\`, `\\`), `"`, `\"`) + `"`
}
