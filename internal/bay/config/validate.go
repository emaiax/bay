package config

import (
	"math/big"
	"regexp"
	"slices"
)

var (
	projectName = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	varName     = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	engines     = []string{"docker", "podman"}
	verbosities = []string{"info", "error", "debug"}
	offsets     = []string{"hash", "step"}
	// files, volumes and services moved under cargo, env_files became the dotenv files of cargo.files, and hooks became
	// the before and after of each item. They stay known, so the error says where they went.
	moved = []string{"files", "volumes", "services"}
)

// validate runs the rules of the whole config, from the root.
func validate(input *Map) []problem {
	schema := newSchema(input)
	schema.checkType("version", true, isInt, mustInt)
	schema.checkType("project", true, isString, mustString)
	schema.checkType("base", false, func(value any) bool { return value == nil || isString(value) }, mustString)
	schema.checkType("engine", false, isString, mustString)
	schema.checkType("verbosity", false, isString, mustString)
	schema.checkType("ports", false, isMap, mustMap)
	schema.checkType("containers", false, isMap, mustMap)
	schema.checkType("cargo", false, isMap, mustMap)

	schema.unknownKeys(append([]string{"version", "project", "base", "engine", "verbosity", "ports", "containers", "cargo", "hooks",
		"env_files"}, moved...))
	if value, _ := schema.value("version"); schema.ok("version") && value.(*big.Int).Cmp(big.NewInt(1)) != 0 {
		schema.add(unknown(value, []string{"1"}), "version")
	}
	if value, _ := schema.value("project"); schema.ok("project") && !projectName.MatchString(value.(string)) {
		schema.add(inspect(value)+` must match \A[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\z`, "project")
	}
	if value, _ := schema.value("base"); schema.ok("base") && value == "" {
		schema.add(mustFilled, "base")
	}
	if value, ok := schema.value("engine"); ok && schema.ok("engine") {
		switch name := value.(string); {
		case name == "":
			schema.add(mustFilled, "engine", "name")
		case !slices.Contains(engines, name):
			schema.add(unknown(name, engines), "engine")
		}
	}
	if value, ok := schema.value("verbosity"); ok && schema.ok("verbosity") && !slices.Contains(verbosities, value.(string)) {
		schema.add(unknown(value, verbosities), "verbosity")
	}
	if value, ok := schema.value("ports"); ok && schema.ok("ports") {
		schema.nested(validatePorts(value.(*Map)), "ports")
	}
	if value, ok := schema.value("containers"); ok && schema.ok("containers") {
		schema.nested(validateContainers(value.(*Map)), "containers")
	}
	for _, list := range moved {
		if schema.input.has(list) {
			schema.add("goes under cargo: now, as cargo."+list, list)
		}
	}
	if schema.input.has("env_files") {
		schema.add("goes under cargo.files now, with mode: copy and dotenv: true", "env_files")
	}
	if value, ok := schema.value("cargo"); ok && schema.ok("cargo") {
		schema.nested(validateCargoManifest(value.(*Map)), "cargo")
	}
	if schema.input.has("hooks") {
		schema.add("goes to the before and after of each cargo item now", "hooks")
	}
	return schema.problems
}

// validatePorts is Schema::Ports: how a worktree moves the ports of main.
func validatePorts(input *Map) []problem {
	schema := newSchema(input)
	schema.checkType("offset", false, isString, mustString)
	schema.checkType("step", false, isInt, mustInt)
	schema.unknownKeys([]string{"offset", "step"})
	if value, ok := schema.value("offset"); ok && schema.ok("offset") && !slices.Contains(offsets, value.(string)) {
		schema.add(unknown(value, offsets), "offset")
	}
	if value, ok := schema.value("step"); ok && schema.ok("step") && value.(*big.Int).Sign() < 1 {
		schema.add("must be a positive integer", "step")
	}
	return schema.problems
}

// validateContainers is Schema::Containers: how bay run and bay start bring the containers up.
func validateContainers(input *Map) []problem {
	schema := newSchema(input)
	schema.checkType("wait", false, isBool, mustBool)
	schema.unknownKeys([]string{"wait"})
	return schema.problems
}
