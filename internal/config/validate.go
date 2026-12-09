package config

import (
	"math/big"
	"regexp"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/cargo"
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

func (s *schema) add(text string, path ...any) { s.problems = append(s.problems, problem{path, text}) }

// typeError records a failed type check, which also keeps the rules of that key from running.
func (s *schema) typeError(key, text string, path ...any) {
	s.failed[key] = true
	s.add(text, append([]any{key}, path...)...)
}

// ok says whether the rule of keys may run: none of them failed its type check.
func (s *schema) ok(keys ...string) bool {
	for _, k := range keys {
		if s.failed[k] {
			return false
		}
	}
	return true
}

func (s *schema) value(key string) (any, bool) { return s.input.Get(key) }

// nested adds the problems of a schema that ran on the value at path.
func (s *schema) nested(problems []problem, path ...any) {
	for _, p := range problems {
		s.add(p.text, append(slices.Clone(path), p.path...)...)
	}
}

// unknownKeys is the rule that every schema declares first: a key it does not know.
func (s *schema) unknownKeys(known []string) {
	s.input.Each(func(k, _ any) {
		if name, ok := k.(string); !ok || !slices.Contains(known, name) {
			s.add("is an unknown key", k)
		}
	})
}

func isInt(v any) bool {
	_, ok := v.(*big.Int)
	return ok
}

func isString(v any) bool {
	_, ok := v.(string)
	return ok
}

func isBool(v any) bool {
	_, ok := v.(bool)
	return ok
}

func isMap(v any) bool {
	_, ok := v.(*Map)
	return ok
}

func isList(v any) bool {
	_, ok := v.([]any)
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
func (s *schema) checkType(key string, req bool, check func(any) bool, text string) {
	v, ok := s.value(key)
	switch {
	case !ok && req:
		s.typeError(key, required)
	case ok && !check(v):
		s.typeError(key, text)
	}
}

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
	s := newSchema(input)
	s.checkType("version", true, isInt, mustInt)
	s.checkType("project", true, isString, mustString)
	s.checkType("base", false, func(v any) bool { return v == nil || isString(v) }, mustString)
	s.checkType("engine", false, isString, mustString)
	s.checkType("verbosity", false, isString, mustString)
	s.checkType("ports", false, isMap, mustMap)
	s.checkType("containers", false, isMap, mustMap)
	s.checkType("cargo", false, isMap, mustMap)

	s.unknownKeys(append([]string{"version", "project", "base", "engine", "verbosity", "ports", "containers", "cargo", "hooks",
		"env_files"}, moved...))
	if v, _ := s.value("version"); s.ok("version") && v.(*big.Int).Cmp(big.NewInt(1)) != 0 {
		s.add(unknown(v, []string{"1"}), "version")
	}
	if v, _ := s.value("project"); s.ok("project") && !projectName.MatchString(v.(string)) {
		s.add(inspect(v)+` must match \A[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\z`, "project")
	}
	if v, _ := s.value("base"); s.ok("base") && v == "" {
		s.add(mustFilled, "base")
	}
	if v, ok := s.value("engine"); ok && s.ok("engine") {
		switch name := v.(string); {
		case name == "":
			s.add(mustFilled, "engine", "name")
		case !slices.Contains(engines, name):
			s.add(unknown(name, engines), "engine")
		}
	}
	if v, ok := s.value("verbosity"); ok && s.ok("verbosity") && !slices.Contains(verbosities, v.(string)) {
		s.add(unknown(v, verbosities), "verbosity")
	}
	if v, ok := s.value("ports"); ok && s.ok("ports") {
		s.nested(validatePorts(v.(*Map)), "ports")
	}
	if v, ok := s.value("containers"); ok && s.ok("containers") {
		s.nested(validateContainers(v.(*Map)), "containers")
	}
	for _, list := range moved {
		if s.input.has(list) {
			s.add("goes under cargo: now, as cargo."+list, list)
		}
	}
	if s.input.has("env_files") {
		s.add("goes under cargo.files now, with mode: copy and dotenv: true", "env_files")
	}
	if v, ok := s.value("cargo"); ok && s.ok("cargo") {
		s.nested(validateManifest(v.(*Map)), "cargo")
	}
	if s.input.has("hooks") {
		s.add("goes to the before and after of each cargo item now", "hooks")
	}
	return s.problems
}

// validatePorts is Schema::Ports: how a worktree moves the ports of main.
func validatePorts(input *Map) []problem {
	s := newSchema(input)
	s.checkType("offset", false, isString, mustString)
	s.checkType("step", false, isInt, mustInt)
	s.unknownKeys([]string{"offset", "step"})
	if v, ok := s.value("offset"); ok && s.ok("offset") && !slices.Contains(offsets, v.(string)) {
		s.add(unknown(v, offsets), "offset")
	}
	if v, ok := s.value("step"); ok && s.ok("step") && v.(*big.Int).Sign() < 1 {
		s.add("must be a positive integer", "step")
	}
	return s.problems
}

// validateContainers is Schema::Containers: how bay run and bay start bring the containers up.
func validateContainers(input *Map) []problem {
	s := newSchema(input)
	s.checkType("wait", false, isBool, mustBool)
	s.unknownKeys([]string{"wait"})
	return s.problems
}

type entry struct {
	kind *cargo.Kind
	id   any
	body any
}

// validateManifest is Schema::Manifest: the maps of id to entry of each list, then the rules across the entries.
func validateManifest(input *Map) []problem {
	s := newSchema(input)
	lists := make([]string, 0, 3)
	for _, kind := range cargo.Kinds() {
		lists = append(lists, kind.List)
	}
	s.unknownKeys(lists)
	broken := false
	var entries []entry
	for _, kind := range cargo.Kinds() {
		v, ok := s.value(kind.List)
		if !ok {
			continue
		}
		before := len(s.problems)
		switch m := v.(type) {
		case []any:
			s.add("must be a map of id to entry, not a list: - id: x becomes x:", kind.List)
		case *Map:
			m.Each(func(id, body any) {
				entries = append(entries, entry{kind, id, body})
				s.nested(validateEntry(kind, id, body), kind.List, id)
			})
		default:
			s.add("must be a map of id to entry", kind.List)
		}
		broken = broken || len(s.problems) > before
	}
	if !broken {
		for _, text := range append(duplicateNames(entries), duplicateIDs(entries)...) {
			s.add(text)
		}
	}
	return s.problems
}

// duplicateNames finds, in each list, the first name that two items share once cleaned, so a and ./a count as one.
func duplicateNames(entries []entry) []string {
	var texts []string
	for _, kind := range cargo.Kinds() {
		var names []string
		for _, e := range entries {
			if e.kind == kind {
				names = append(names, cleanNames(e)...)
			}
		}
		for _, n := range names {
			if count(names, n) > 1 {
				texts = append(texts, Quote(n)+" is in "+kind.List+" twice")
				break
			}
		}
	}
	return texts
}

func cleanNames(e entry) []string {
	body := e.body.(*Map)
	var names []string
	if v, ok := body.Get("names"); ok && v != nil {
		for _, n := range v.([]any) {
			_, target := pairOf(n)
			names = append(names, target)
		}
	} else if v, ok := body.Get("name"); ok {
		_, target := pairOf(v)
		names = []string{target}
	} else {
		names = []string{e.id.(string)}
	}
	for i, n := range names {
		names[i] = e.kind.Clean(n)
	}
	return names
}

// duplicateIDs finds the ids that set one BAY_INHERIT_* variable.
func duplicateIDs(entries []entry) []string {
	var keys []string
	groups := map[string][]string{}
	for _, e := range entries {
		key := EnvKey(e.id.(string))
		if _, ok := groups[key]; !ok {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], Quote(e.id.(string)))
	}
	var texts []string
	for _, key := range keys {
		if ids := groups[key]; len(ids) > 1 {
			texts = append(texts, strings.Join(ids, " and ")+" both set BAY_INHERIT_"+key+", give one of them another id")
		}
	}
	return texts
}

var notEnvChar = regexp.MustCompile(`[^A-Z0-9]`)

// EnvKey is the part of BAY_INHERIT_<KEY> that an id gives.
func EnvKey(id string) string { return notEnvChar.ReplaceAllString(strings.ToUpper(id), "_") }

// validateEntry checks one entry of a list. An id is a string, as it goes in --inherit and in BAY_INHERIT_*.
func validateEntry(kind *cargo.Kind, id, body any) []problem {
	if s, ok := id.(string); !ok || s == "" {
		return []problem{{text: "has id " + inspect(id) + ", which must be a string"}}
	}
	m, ok := body.(*Map)
	if !ok {
		return []problem{{text: mustMap}}
	}
	// name defaults to the id, when the entry sets neither name nor names.
	if !m.has("name") && !m.has("names") {
		named := &Map{}
		named.Set("name", id)
		m.Each(named.Set)
		m = named
	}
	return validateItem(kind, m)
}

// validateItem is Schema::Cargo: one entry of files, volumes or services, with its name set.
func validateItem(kind *cargo.Kind, input *Map) []problem {
	s := newSchema(input)
	// Only a file can change its name, with a pair of source and target.
	named, mustName, mustNameOrList := isString, mustString, "must be a string or must be a list"
	if kind == cargo.FileCargo {
		named = func(v any) bool { return isString(v) || isMap(v) }
		mustName, mustNameOrList = mustPair, "must be a string, a map of source and target, or a list"
	}
	if v, ok := s.value("name"); ok && !named(v) && !isList(v) {
		s.typeError("name", mustNameOrList)
	}
	if v, ok := s.value("names"); ok {
		switch list, isL := v.([]any); {
		case !isL:
			s.typeError("names", mustList)
		case len(list) == 0:
			s.typeError("names", "must not be empty")
		default:
			for i, n := range list {
				if !named(n) {
					s.typeError("names", mustName, big.NewInt(int64(i)))
				}
			}
		}
	}
	if v, ok := s.value("mode"); !ok {
		s.typeError("mode", required)
	} else if str, isS := v.(string); !isS {
		s.typeError("mode", mustString)
	} else if str == "" {
		s.typeError("mode", mustFilled)
	}
	s.checkType("ask", false, isList, mustList)
	s.checkType("before", false, isMap, mustMap)
	s.checkType("after", false, isMap, mustMap)
	s.checkType("vars", false, isMap, mustMap)
	s.checkType("dotenv", false, isBool, mustBool)
	s.checkType("host", false, isBool, mustBool)

	s.unknownKeys([]string{"name", "names", "mode", "ask", "before", "after", "vars", "dotenv", "host"})
	s.itemNames(kind)
	mode, _ := s.value("mode")
	if s.ok("mode") {
		switch {
		case slices.Contains(kind.Modes, mode.(string)):
		case mode == "rewrite" && kind == cargo.FileCargo:
			s.add("rewrite is now mode: copy with dotenv: true", "mode")
		default:
			s.add(unknown(mode, kind.Modes), "mode")
		}
	}
	ask, hasAsk := s.value("ask")
	if dotenv, _ := s.value("dotenv"); s.ok("dotenv", "ask", "mode") && dotenv == true {
		// A dotenv file is always a copy: in share it would be the file of main, and bay would rewrite main.
		switch {
		case kind != cargo.FileCargo:
			s.add("is only for files", "dotenv")
		case mode != "copy":
			s.add("needs mode copy, since bay rewrites the file", "dotenv")
		case hasAsk:
			s.add("takes no ask, since a dotenv file is always a copy", "dotenv")
		}
	}
	if hasAsk && s.ok("ask", "mode") {
		s.checkAsk(kind, ask.([]any), mode.(string))
	}
	for _, hook := range []string{"before", "after"} {
		if v, ok := s.value(hook); ok && s.ok(hook, "ask", "mode") {
			s.checkHook(hook, v.(*Map), ask, mode)
		}
	}
	if v, ok := s.value("vars"); ok && s.ok("vars", "dotenv") {
		s.checkVars(v.(*Map))
	}
	if host, _ := s.value("host"); host == true && s.ok("host", "dotenv") {
		if dotenv, _ := s.value("dotenv"); dotenv != true {
			s.add("is only for files with dotenv: true", "host")
		}
	}
	return s.problems
}

// itemNames runs the rules of name and names: one string or a list, and each a name the kind accepts.
func (s *schema) itemNames(kind *cargo.Kind) {
	problems := func(key string, names []any, index func(int) any) {
		for i, n := range names {
			if pair, ok := n.(*Map); ok {
				s.nested(validatePair(pair), key, index(i))
			} else if p := kind.Problem(n.(string)); p != "" {
				s.add(inspect(n)+" "+p, key)
			}
		}
	}
	if v, ok := s.value("name"); ok && s.ok("name") {
		if isList(v) {
			s.add("is one string, a list goes in names", "name")
		} else {
			problems("name", []any{v}, func(int) any { return nil })
		}
	}
	if v, ok := s.value("names"); ok && s.ok("names") {
		if s.input.has("name") {
			s.add("goes with no name: an item sets name or names", "names")
		} else {
			problems("names", v.([]any), func(i int) any { return big.NewInt(int64(i)) })
		}
	}
}

// validatePair is one file that changes its name: a source and a target, each one file of the repo.
func validatePair(input *Map) []problem {
	s := newSchema(input)
	for _, key := range []string{"source", "target"} {
		s.checkType(key, true, isString, mustString)
	}
	s.unknownKeys([]string{"source", "target"})
	for _, key := range []string{"source", "target"} {
		if v, _ := s.value(key); s.ok(key) {
			if p := cargo.PathProblem(v.(string)); p != "" {
				s.add(inspect(v)+" "+p, key)
			} else if cargo.IsGlob(v.(string)) {
				s.add(inspect(v)+" is a glob: a pair maps one file to one file", key)
			}
		}
	}
	return s.problems
}

// checkAsk: mode is the one --yes takes, so it must be one of the modes of the question.
func (s *schema) checkAsk(kind *cargo.Kind, ask []any, mode string) {
	allStrings, distinct := true, true
	for i, a := range ask {
		allStrings = allStrings && isString(a)
		for _, b := range ask[:i] {
			distinct = distinct && !equal(a, b)
		}
	}
	var stranger any
	found := false
	for _, a := range ask {
		if str, ok := a.(string); !ok || !slices.Contains(kind.Modes, str) {
			stranger, found = a, true
			break
		}
	}
	switch {
	case !allStrings || !distinct || len(ask) < 2:
		s.add("must list at least two different modes", "ask")
	case found:
		s.add(unknown(stranger, kind.Modes), "ask")
	case !slices.Contains(ask, any(mode)):
		s.add("must include mode "+mode, "ask")
	}
}

// checkHook: each key of before or after is a mode the item can get or an event of cargo.Events, with a command or a
// list of them.
func (s *schema) checkHook(hook string, value *Map, ask, mode any) {
	var modes []string
	if list, ok := ask.([]any); ok {
		for _, m := range list {
			if str, ok := m.(string); ok {
				modes = append(modes, str)
			}
		}
	} else {
		modes = []string{mode.(string)}
	}
	value.Each(func(m, cmds any) {
		if !slices.Contains(modes, toS(m)) && !slices.Contains(cargo.Events, toS(m)) {
			s.add("has "+toS(m)+", which is neither a mode the item gets nor an event ("+
				strings.Join(cargo.Events, ", ")+")", hook)
		} else if !isCommands(cmds) {
			s.add(commands, hook, m)
		}
	})
}

// isCommands: a blank command would run nothing and pass.
func isCommands(v any) bool {
	list, ok := v.([]any)
	if str, isS := v.(string); isS {
		list, ok = []any{str}, true
	}
	if !ok || len(list) == 0 {
		return false
	}
	for _, c := range list {
		if str, isS := c.(string); !isS || strings.Trim(str, " \t\n\v\f\r\x00") == "" {
			return false
		}
	}
	return true
}

// checkVars: vars go in a file that bay rewrites. bay writes COMPOSE_PROJECT_NAME and BAY_* itself, in its own block.
func (s *schema) checkVars(value *Map) {
	if dotenv, _ := s.value("dotenv"); dotenv != true {
		s.add("is only for files with dotenv: true", "vars")
		return
	}
	value.Each(func(name, v any) {
		str, ok := name.(string)
		switch {
		case !ok || !varName.MatchString(str):
			s.add(inspect(name)+" is not a variable name", "vars")
		case strings.HasPrefix(str, "BAY_") || str == "COMPOSE_PROJECT_NAME":
			s.add("bay sets "+str+" itself", "vars")
		case !isString(v) && !isInt(v):
			s.add("must be a string or an integer", "vars", name)
		}
	})
}

// byPath groups the problems of one path together, each group where its path first appears, as dry's message set does.
func byPath(problems []problem) []problem {
	var order []string
	groups := map[string][]problem{}
	for _, p := range problems {
		var parts []string
		for _, k := range p.path {
			if k != nil {
				parts = append(parts, inspect(k))
			}
		}
		key := strings.Join(parts, "\x00")
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], p)
	}
	var out []problem
	for _, key := range order {
		out = append(out, groups[key]...)
	}
	return out
}

// message is a problem as bay prints it: `cargo.volumes[db_data]: after.copy` under the id of an entry, or `ports.step`
// for the rest.
func message(p problem) string {
	var path []string
	for _, k := range p.path {
		if k != nil {
			path = append(path, toS(k))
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
		return p.text
	}
	return label + " " + p.text
}
