package config

import (
	"math/big"
	"slices"
	"strings"

	"github.com/emaiax/bay/internal/bay/cargo"
)

type entry struct {
	kind *cargo.Kind
	id   any
	body any
}

// validateCargoManifest is Schema::CargoManifest: the maps of id to entry of each list, then the rules across the entries.
func validateCargoManifest(input *Map) []problem {
	schema := newSchema(input)
	lists := make([]string, 0, 3)
	for _, kind := range cargo.Kinds() {
		lists = append(lists, kind.List)
	}
	schema.unknownKeys(lists)
	broken := false
	var entries []entry
	for _, kind := range cargo.Kinds() {
		value, ok := schema.value(kind.List)
		if !ok {
			continue
		}
		before := len(schema.problems)
		switch byID := value.(type) {
		case []any:
			schema.add("must be a map of id to entry, not a list: - id: x becomes x:", kind.List)
		case *Map:
			byID.Each(func(itemID, body any) {
				entries = append(entries, entry{kind, itemID, body})
				schema.nested(validateEntry(kind, itemID, body), kind.List, itemID)
			})
		default:
			schema.add("must be a map of id to entry", kind.List)
		}
		broken = broken || len(schema.problems) > before
	}
	if !broken {
		for _, text := range append(duplicateNames(entries), duplicateIDs(entries)...) {
			schema.add(text)
		}
	}
	return schema.problems
}

// duplicateNames finds, in each list, the first name that two items share once cleaned, so a and ./a count as one.
func duplicateNames(entries []entry) []string {
	var texts []string
	for _, kind := range cargo.Kinds() {
		var names []string
		for _, entry := range entries {
			if entry.kind == kind {
				names = append(names, cleanNames(entry)...)
			}
		}
		counted := counts(names)
		for _, name := range names {
			if counted[name] > 1 {
				texts = append(texts, Quote(name)+" is in "+kind.List+" twice")
				break
			}
		}
	}
	return texts
}

func cleanNames(entry entry) []string {
	var names []string
	for _, name := range rawNames(entry.id.(string), entry.body.(*Map)) {
		_, target := pairOf(name)
		names = append(names, entry.kind.Clean(target))
	}
	return names
}

// duplicateIDs finds the ids that set one BAY_INHERIT_* variable.
func duplicateIDs(entries []entry) []string {
	var keys []string
	groups := map[string][]string{}
	for _, entry := range entries {
		key := EnvKey(entry.id.(string))
		if _, ok := groups[key]; !ok {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], Quote(entry.id.(string)))
	}
	var texts []string
	for _, key := range keys {
		if ids := groups[key]; len(ids) > 1 {
			texts = append(texts, strings.Join(ids, " and ")+" both set BAY_INHERIT_"+key+", give one of them another id")
		}
	}
	return texts
}

// validateEntry checks one entry of a list. An id is a string, as it goes in --inherit and in BAY_INHERIT_*.
func validateEntry(kind *cargo.Kind, itemID, body any) []problem {
	if key, ok := itemID.(string); !ok || key == "" {
		return []problem{{text: "has id " + inspect(itemID) + ", which must be a string"}}
	}
	fields, ok := body.(*Map)
	if !ok {
		return []problem{{text: mustMap}}
	}
	// name defaults to the id, when the entry sets neither name nor names.
	if !fields.has("name") && !fields.has("names") {
		named := &Map{}
		named.Set("name", itemID)
		fields.Each(named.Set)
		fields = named
	}
	return validateItem(kind, fields)
}

// validateItem is Schema::Cargo: one entry of files, volumes or services, with its name set.
func validateItem(kind *cargo.Kind, input *Map) []problem {
	schema := newSchema(input)
	// Only a file can change its name, with a pair of source and target.
	named, mustName, mustNameOrList := isString, mustString, "must be a string or must be a list"
	if kind == cargo.FileCargo {
		named = func(value any) bool { return isString(value) || isMap(value) }
		mustName, mustNameOrList = mustPair, "must be a string, a map of source and target, or a list"
	}
	if value, ok := schema.value("name"); ok && !named(value) && !isList(value) {
		schema.typeError("name", mustNameOrList)
	}
	if value, ok := schema.value("names"); ok {
		switch list, listed := value.([]any); {
		case !listed:
			schema.typeError("names", mustList)
		case len(list) == 0:
			schema.typeError("names", "must not be empty")
		default:
			for i, name := range list {
				if !named(name) {
					schema.typeError("names", mustName, big.NewInt(int64(i)))
				}
			}
		}
	}
	if value, ok := schema.value("mode"); !ok {
		schema.typeError("mode", required)
	} else if word, isText := value.(string); !isText {
		schema.typeError("mode", mustString)
	} else if word == "" {
		schema.typeError("mode", mustFilled)
	}
	schema.checkType("ask", false, isList, mustList)
	schema.checkType("before", false, isMap, mustMap)
	schema.checkType("after", false, isMap, mustMap)
	schema.checkType("vars", false, isMap, mustMap)
	schema.checkType("dotenv", false, isBool, mustBool)
	schema.checkType("host", false, isBool, mustBool)

	schema.unknownKeys([]string{"name", "names", "mode", "ask", "before", "after", "vars", "dotenv", "host"})
	schema.itemNames(kind)
	mode, _ := schema.value("mode")
	schema.checkMode(kind, mode)
	ask, hasAsk := schema.value("ask")
	schema.checkDotenv(kind, mode, hasAsk)
	if hasAsk && schema.ok("ask", "mode") {
		schema.checkAsk(kind, ask.([]any), mode.(string))
	}
	for _, hook := range []string{"before", "after"} {
		if value, ok := schema.value(hook); ok && schema.ok(hook, "ask", "mode") {
			schema.checkHook(hook, value.(*Map), ask, mode)
		}
	}
	if value, ok := schema.value("vars"); ok && schema.ok("vars", "dotenv") {
		schema.checkVars(value.(*Map))
	}
	if host, _ := schema.value("host"); host == true && schema.ok("host", "dotenv") {
		if dotenv, _ := schema.value("dotenv"); dotenv != true {
			schema.add("is only for files with dotenv: true", "host")
		}
	}
	return schema.problems
}

// checkMode runs the rule of mode: one of the modes of kind. The mode rewrite of a file says what replaced it
func (validator *schema) checkMode(kind *cargo.Kind, mode any) {
	if !validator.ok("mode") {
		return
	}
	switch {
	case slices.Contains(kind.Modes, mode.(string)):
	case mode == "rewrite" && kind == cargo.FileCargo:
		validator.add("rewrite is now mode: copy with dotenv: true", "mode")
	default:
		validator.add(unknown(mode, kind.Modes), "mode")
	}
}

// checkDotenv runs the rules of dotenv: true, only for a file in mode copy with no ask
func (validator *schema) checkDotenv(kind *cargo.Kind, mode any, hasAsk bool) {
	if dotenv, _ := validator.value("dotenv"); !validator.ok("dotenv", "ask", "mode") || dotenv != true {
		return
	}
	// A dotenv file is always a copy: in share it would be the file of main, and bay would rewrite main.
	switch {
	case kind != cargo.FileCargo:
		validator.add("is only for files", "dotenv")
	case mode != "copy":
		validator.add("needs mode copy, since bay rewrites the file", "dotenv")
	case hasAsk:
		validator.add("takes no ask, since a dotenv file is always a copy", "dotenv")
	}
}

// itemNames runs the rules of name and names: one string or a list, and each a name the kind accepts.
func (validator *schema) itemNames(kind *cargo.Kind) {
	problems := func(key string, names []any, index func(int) any) {
		for i, name := range names {
			if pair, ok := name.(*Map); ok {
				validator.nested(validatePair(pair), key, index(i))
			} else if pathProblem := kind.Problem(name.(string)); pathProblem != "" {
				validator.add(inspect(name)+" "+pathProblem, key)
			}
		}
	}
	if value, ok := validator.value("name"); ok && validator.ok("name") {
		if isList(value) {
			validator.add("is one string, a list goes in names", "name")
		} else {
			problems("name", []any{value}, func(int) any { return nil })
		}
	}
	if value, ok := validator.value("names"); ok && validator.ok("names") {
		if validator.input.has("name") {
			validator.add("goes with no name: an item sets name or names", "names")
		} else {
			problems("names", value.([]any), func(index int) any { return big.NewInt(int64(index)) })
		}
	}
}

// validatePair is one file that changes its name: a source and a target, each one file of the repo.
func validatePair(input *Map) []problem {
	schema := newSchema(input)
	for _, key := range []string{"source", "target"} {
		schema.checkType(key, true, isString, mustString)
	}
	schema.unknownKeys([]string{"source", "target"})
	for _, key := range []string{"source", "target"} {
		if value, _ := schema.value(key); schema.ok(key) {
			if pathProblem := cargo.PathProblem(value.(string)); pathProblem != "" {
				schema.add(inspect(value)+" "+pathProblem, key)
			} else if cargo.IsGlob(value.(string)) {
				schema.add(inspect(value)+" is a glob: a pair maps one file to one file", key)
			}
		}
	}
	return schema.problems
}

// checkAsk: mode is the one --yes takes, so it must be one of the modes of the question.
func (validator *schema) checkAsk(kind *cargo.Kind, ask []any, mode string) {
	allStrings, distinct := true, true
	for i, asked := range ask {
		allStrings = allStrings && isString(asked)
		for _, earlier := range ask[:i] {
			distinct = distinct && !equal(asked, earlier)
		}
	}
	var stranger any
	found := false
	for _, asked := range ask {
		if word, ok := asked.(string); !ok || !slices.Contains(kind.Modes, word) {
			stranger, found = asked, true
			break
		}
	}
	switch {
	case !allStrings || !distinct || len(ask) < 2:
		validator.add("must list at least two different modes", "ask")
	case found:
		validator.add(unknown(stranger, kind.Modes), "ask")
	case !slices.Contains(ask, any(mode)):
		validator.add("must include mode "+mode, "ask")
	}
}

// checkHook: each key of before or after is a mode the item can get or an event of cargo.Events, with a command or a
// list of them.
func (validator *schema) checkHook(hook string, value *Map, ask, mode any) {
	var modes []string
	if list, ok := ask.([]any); ok {
		for _, asked := range list {
			if word, ok := asked.(string); ok {
				modes = append(modes, word)
			}
		}
	} else {
		modes = []string{mode.(string)}
	}
	value.Each(func(key, cmds any) {
		if !slices.Contains(modes, asString(key)) && !slices.Contains(cargo.Events, asString(key)) {
			validator.add("has "+asString(key)+", which is neither a mode the item gets nor an event ("+
				strings.Join(cargo.Events, ", ")+")", hook)
		} else if !isCommands(cmds) {
			validator.add(commands, hook, key)
		}
	})
}

// isCommands: a blank command would run nothing and pass.
func isCommands(value any) bool {
	list, ok := value.([]any)
	if word, isText := value.(string); isText {
		list, ok = []any{word}, true
	}
	if !ok || len(list) == 0 {
		return false
	}
	for _, command := range list {
		if word, isText := command.(string); !isText || strings.Trim(word, " \t\n\v\f\r\x00") == "" {
			return false
		}
	}
	return true
}

// checkVars: vars go in a file that bay rewrites. bay writes COMPOSE_PROJECT_NAME and BAY_* itself, in its own block.
func (validator *schema) checkVars(value *Map) {
	if dotenv, _ := validator.value("dotenv"); dotenv != true {
		validator.add("is only for files with dotenv: true", "vars")
		return
	}
	value.Each(func(name, value any) {
		word, ok := name.(string)
		switch {
		case !ok || !varName.MatchString(word):
			validator.add(inspect(name)+" is not a variable name", "vars")
		case strings.HasPrefix(word, "BAY_") || word == "COMPOSE_PROJECT_NAME":
			validator.add("bay sets "+word+" itself", "vars")
		case !isString(value) && !isInt(value):
			validator.add("must be a string or an integer", "vars", name)
		}
	})
}
