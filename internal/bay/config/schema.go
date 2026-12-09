package config

import (
	"math/big"
	"slices"
	"strings"
)

// The order of the messages is output, and it is fixed: type checks in key order, then
// rules in declaration order, none on a key whose type failed. A nested schema reports where its rule runs it.

// problem is one message under the path of the value it is about. A nil in the path is dropped.
type problem struct {
	path []any
	text string
}

// schema collects the problems of one contract run.
type schema struct {
	input    *Map
	failed   map[string]bool
	problems []problem
}

func newSchema(input *Map) *schema { return &schema{input: input, failed: map[string]bool{}} }

func (validator *schema) add(text string, path ...any) {
	validator.problems = append(validator.problems, problem{path, text})
}

// typeError records a failed type check, which also keeps the rules of that key from running.
func (validator *schema) typeError(key, text string, path ...any) {
	validator.failed[key] = true
	validator.add(text, append([]any{key}, path...)...)
}

// ok says whether the rule of keys may run: none of them failed its type check.
func (validator *schema) ok(keys ...string) bool {
	for _, key := range keys {
		if validator.failed[key] {
			return false
		}
	}
	return true
}

func (validator *schema) value(key string) (any, bool) { return validator.input.Get(key) }

// nested adds the problems of a schema that ran on the value at path.
func (validator *schema) nested(problems []problem, path ...any) {
	for _, problem := range problems {
		validator.add(problem.text, append(slices.Clone(path), problem.path...)...)
	}
}

// unknownKeys is the rule that every schema declares first: a key it does not know.
func (validator *schema) unknownKeys(known []string) {
	validator.input.Each(func(key, _ any) {
		if name, ok := key.(string); !ok || !slices.Contains(known, name) {
			validator.add("is an unknown key", key)
		}
	})
}

func isInt(value any) bool {
	_, ok := value.(*big.Int)
	return ok
}

func isString(value any) bool {
	_, ok := value.(string)
	return ok
}

func isBool(value any) bool {
	_, ok := value.(bool)
	return ok
}

func isMap(value any) bool {
	_, ok := value.(*Map)
	return ok
}

func isList(value any) bool {
	_, ok := value.([]any)
	return ok
}

func unknown(value any, allowed []string) string {
	return inspect(value) + " is unknown, use one of " + strings.Join(allowed, ", ")
}

// The messages of the type checks.
const (
	required   = "is required"
	mustInt    = "must be an integer"
	mustString = "must be a string"
	mustMap    = "must be a map"
	mustList   = "must be a list"
	mustBool   = "must be true or false"
	mustFilled = "must be a non-empty string"
	commands   = "must be a command or a non-empty list of commands"
	mustPair   = "must be a string or a map of source and target"
)

// checkType runs one type check of a schema on an optional key, or a required one when req is set.
func (validator *schema) checkType(key string, req bool, check func(any) bool, text string) {
	value, ok := validator.value(key)
	switch {
	case !ok && req:
		validator.typeError(key, required)
	case ok && !check(value):
		validator.typeError(key, text)
	}
}

// byPath groups the problems of one path together, each group where its path first appears, as dry's message set does.
func byPath(problems []problem) []problem {
	var order []string
	groups := map[string][]problem{}
	for _, problem := range problems {
		var parts []string
		for _, key := range problem.path {
			if key != nil {
				parts = append(parts, inspect(key))
			}
		}
		key := strings.Join(parts, "\x00")
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], problem)
	}
	var out []problem
	for _, key := range order {
		out = append(out, groups[key]...)
	}
	return out
}

// message is a problem as bay prints it: `cargo.volumes[db_data]: after.copy` under the id of an entry, or `ports.step`
// for the rest.
func message(problem problem) string {
	var path []string
	for _, key := range problem.path {
		if key != nil {
			path = append(path, asString(key))
		}
	}
	label := strings.Join(path, ".")
	if len(path) > 2 && path[0] == "cargo" {
		label = path[0] + "." + path[1] + "[" + path[2] + "]:"
		if rest := path[3:]; len(rest) > 0 {
			label += " " + strings.Join(rest, ".")
		}
	}
	if label == "" {
		return problem.text
	}
	return label + " " + problem.text
}
