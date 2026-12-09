package bay

import (
	"regexp"
	"slices"
	"strings"
)

// Var is one variable of a worktree. Unset marks a BAY_* of the calling shell that a child process must not inherit.
type Var struct {
	Name, Value string
	Unset       bool
}

// Vars are variables in the order bay prints them.
type Vars []Var

// Set gives the value of name, in its place when it is there, else at the end.
func (vars Vars) Set(name, value string) Vars {
	if index := slices.IndexFunc(vars, func(variable Var) bool { return variable.Name == name }); index >= 0 {
		vars[index] = Var{Name: name, Value: value}
		return vars
	}
	return append(vars, Var{Name: name, Value: value})
}

// Get gives the value of name.
func (vars Vars) Get(name string) (string, bool) {
	for _, variable := range vars {
		if variable.Name == name && !variable.Unset {
			return variable.Value, true
		}
	}
	return "", false
}

var bayName = regexp.MustCompile(`^BAY_[A-Za-z0-9_]*$`)

// Stale gives the BAY_* names of the calling shell that vars does not set, sorted. Only valid names: anything else
// cannot be unset, and it goes into an eval.
func Stale(vars Vars, parent map[string]string) []string {
	var stale []string
	for name := range parent {
		if _, ok := vars.Get(name); !ok && bayName.MatchString(name) {
			stale = append(stale, name)
		}
	}
	slices.Sort(stale)
	return stale
}

// child gives vars for a child process: each stale BAY_* of the calling shell is unset, not inherited.
func child(vars Vars, parent map[string]string) Vars {
	out := slices.Clone(vars)
	for _, name := range Stale(vars, parent) {
		out = append(out, Var{Name: name, Unset: true})
	}
	return out
}

// Shown leaves out the unset variables, as bay env prints them.
func (vars Vars) Shown() Vars {
	return slices.DeleteFunc(slices.Clone(vars), func(variable Var) bool { return variable.Unset })
}

// Block is what bay writes at the end of each dotenv file of cargo.files: the project, the host and the ports.
func Block(vars Vars) Vars {
	var block Vars
	for _, variable := range vars {
		if variable.Name == "COMPOSE_PROJECT_NAME" || variable.Name == "BAY_HOST" || strings.HasPrefix(variable.Name, "BAY_PORT_") {
			block = append(block, variable)
		}
	}
	return block
}
