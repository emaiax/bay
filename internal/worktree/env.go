package worktree

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/emaiax/bay/internal/config"
)

// Var is one variable of a checkout. Unset marks a BAY_* of the calling shell that a child process must not inherit.
type Var struct {
	Name, Value string
	Unset       bool
}

// Vars are variables in the order bay prints them.
type Vars []Var

// Set gives the value of name, in its place when it is there, else at the end.
func (v Vars) Set(name, value string) Vars {
	if i := slices.IndexFunc(v, func(x Var) bool { return x.Name == name }); i >= 0 {
		v[i] = Var{Name: name, Value: value}
		return v
	}
	return append(v, Var{Name: name, Value: value})
}

// Get gives the value of name.
func (v Vars) Get(name string) (string, bool) {
	for _, x := range v {
		if x.Name == name && !x.Unset {
			return x.Value, true
		}
	}
	return "", false
}

// Env gives the BAY_* variables of a checkout. ports are its BAY_PORT_*, from the Compose files.
func Env(checkout Checkout, cfg config.Config, ports Vars, main string) Vars {
	project := Project(cfg.Project, checkout.Name())
	var vars Vars
	if !checkout.Main() {
		vars = vars.Set("BAY_NAME", checkout.Name())
	}
	vars = vars.Set("BAY_DOCK", strconv.Itoa(checkout.Dock)).
		Set("BAY_PROJECT", project).
		Set("COMPOSE_PROJECT_NAME", project).
		Set("BAY_HOST", Host(cfg.Project, checkout.Name())).
		Set("BAY_MAIN", main).
		Set("BAY_CONFIG_DIR", cfg.Dir())
	for _, m := range checkout.Modes {
		vars = vars.Set("BAY_INHERIT_"+EnvKey(m.ID), m.Mode)
	}
	for _, p := range ports {
		vars = vars.Set(p.Name, p.Value)
	}
	return vars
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

// Child gives vars for a child process: each stale BAY_* of the calling shell is unset, not inherited.
func Child(vars Vars, parent map[string]string) Vars {
	out := slices.Clone(vars)
	for _, name := range Stale(vars, parent) {
		out = append(out, Var{Name: name, Unset: true})
	}
	return out
}

// Shown leaves out the unset variables, as bay env prints them.
func (v Vars) Shown() Vars {
	return slices.DeleteFunc(slices.Clone(v), func(x Var) bool { return x.Unset })
}

// Block is what bay writes at the end of each dotenv file of cargo.files: the project, the host and the ports.
func Block(vars Vars) Vars {
	var block Vars
	for _, x := range vars {
		if x.Name == "COMPOSE_PROJECT_NAME" || x.Name == "BAY_HOST" || strings.HasPrefix(x.Name, "BAY_PORT_") {
			block = append(block, x)
		}
	}
	return block
}
