package config

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// Parse reads a .json file as JSON and any other as YAML 1.1, so yes is true, 1:00 is 3600 and
// a date is refused. Both refuse a doubled key, which the parsers would otherwise keep the last of.
func Parse(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, Error{Message: path + ": " + err.Error()}
	}
	var value any
	if strings.HasSuffix(path, ".json") {
		value, err = parseJSON(data)
	} else {
		value, err = parseYAML(path, data)
	}
	if err != nil {
		return nil, Error{Message: path + ": " + err.Error()}
	}
	return value, nil
}

func parseYAML(path string, data []byte) (any, error) {
	// safe_load reads the first document only, so a later one is never parsed, broken or not. An empty file reads as
	// false: not a map either way.
	var doc yaml.Node
	err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&doc)
	if errors.Is(err, io.EOF) {
		return false, nil
	}
	if err != nil {
		return nil, fmt.Errorf("(%s): %s", path, strings.TrimPrefix(err.Error(), "yaml: "))
	}
	if dup := duplicateKey(&doc); dup != nil {
		return nil, fmt.Errorf("duplicate key %s", Quote(*dup))
	}
	if len(doc.Content) == 0 {
		return false, nil
	}
	return toValue(doc.Content[0])
}

// duplicateKey finds the first key that a mapping holds twice, by its raw text, depth first. Merge keys may repeat.
func duplicateKey(n *yaml.Node) *string {
	if n.Kind == yaml.MappingNode {
		var keys []string
		for i := 0; i < len(n.Content); i += 2 {
			if k := n.Content[i]; k.Kind == yaml.ScalarNode && k.Value != "<<" {
				keys = append(keys, k.Value)
			}
		}
		for _, k := range keys {
			if count(keys, k) > 1 {
				return &k
			}
		}
	}
	if n.Kind == yaml.AliasNode {
		return nil
	}
	for _, c := range n.Content {
		if dup := duplicateKey(c); dup != nil {
			return dup
		}
	}
	return nil
}

func count(list []string, s string) int {
	n := 0
	for _, x := range list {
		if x == s {
			n++
		}
	}
	return n
}

var errAliases = errors.New("YAML aliases are not allowed")

// coreTags are the YAML tags bay reads. Any other tag names a type of some language, and is refused.
var coreTags = map[yaml.Kind][]string{
	yaml.ScalarNode:   {"!!str", "!!int", "!!float", "!!bool", "!!null", "!!binary"},
	yaml.SequenceNode: {"!!seq"},
	yaml.MappingNode:  {"!!map"},
}

func explicitTag(n *yaml.Node) string {
	if n.Style&yaml.TaggedStyle == 0 {
		return ""
	}
	return n.Tag
}

// toValue gives the value of a node: no alias, and no tag but the core ones.
func toValue(n *yaml.Node) (any, error) {
	if n.Kind == yaml.AliasNode {
		return nil, errAliases
	}
	tag := explicitTag(n)
	if tag != "" && !slices.Contains(coreTags[n.Kind], tag) {
		return nil, fmt.Errorf("YAML tag %s is not allowed", tag)
	}
	switch n.Kind {
	case yaml.ScalarNode:
		return scalar(n, tag)
	case yaml.SequenceNode:
		list := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			v, err := toValue(c)
			if err != nil {
				return nil, err
			}
			list = append(list, v)
		}
		return list, nil
	case yaml.MappingNode:
		return mapping(n)
	default:
		return nil, fmt.Errorf("unexpected YAML node")
	}
}

func mapping(n *yaml.Node) (*Map, error) {
	m := &Map{}
	for i := 0; i < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		key, err := toValue(k)
		if err != nil {
			return nil, err
		}
		val, err := toValue(v)
		if err != nil {
			return nil, err
		}
		// A merge key folds a map, or a list of maps with the first winning, into this one, as revive_hash does.
		if key == "<<" && explicitTag(k) != "!!str" {
			switch x := val.(type) {
			case *Map:
				x.Each(m.Set)
				continue
			case []any:
				merged := &Map{}
				allMaps := true
				for _, v := range slices.Backward(x) {
					if mm, ok := v.(*Map); ok {
						mm.Each(merged.Set)
					} else {
						allMaps = false
					}
				}
				if allMaps {
					merged.Each(m.Set)
					continue
				}
			}
		}
		m.Set(key, val)
	}
	return m, nil
}

func scalar(n *yaml.Node, tag string) (any, error) {
	// A scalar counts as quoted only with no tag of its own, so !!int "1" is the integer 1.
	quoted := n.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0
	if quoted && tag == "" {
		return n.Value, nil
	}
	switch tag {
	case "":
		return tokenize(n.Value)
	case "!!binary":
		if b, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(n.Value), "")); err == nil {
			return string(b), nil
		}
		return n.Value, nil
	case "!!str":
		return n.Value, nil
	case "!!float":
		v, err := tokenize(n.Value)
		if err != nil {
			return nil, err
		}
		switch x := v.(type) {
		case float64:
			return x, nil
		case *big.Int:
			f, _ := new(big.Float).SetInt(x).Float64()
			return f, nil
		}
		return nil, notANumber(n.Value)
	}
	return tokenize(n.Value)
}

// The patterns of plain scalars, with (?m) so ^ and $ match at each line.
var (
	stringish    = regexp.MustCompile(`(?m)^[^\d.:-]?[\p{L}\p{M}_\s\v!@#$%^&*(){}<>|/\\~;=]+`)
	notSpecial   = regexp.MustCompile(`(?im)^[^ytonf~]`)
	nullish      = regexp.MustCompile(`(?im)^null$`)
	truthy       = regexp.MustCompile(`(?im)^(yes|true|on)$`)
	falsy        = regexp.MustCompile(`(?im)^(no|false|off)$`)
	timePattern  = regexp.MustCompile(`(?m)^-?\d{4}-\d{1,2}-\d{1,2}(?:[Tt]|\s+)\d{1,2}:\d\d:\d\d(?:\.\d*)?(?:\s*(?:Z|[-+]\d{1,2}:?(?:\d\d)?))?$`)
	datePattern  = regexp.MustCompile(`(?m)^\d{4}-(?:1[012]|0\d|\d)-(?:[12]\d|3[01]|0\d|\d)$`)
	posInf       = regexp.MustCompile(`(?im)^\+?\.inf$`)
	negInf       = regexp.MustCompile(`(?im)^-\.inf$`)
	nan          = regexp.MustCompile(`(?im)^\.nan$`)
	sexagesimal  = regexp.MustCompile(`(?m)^[-+]?[0-9][0-9_]*(:[0-5]?[0-9]){1,2}$`)
	sexagesimalF = regexp.MustCompile(`(?m)^[-+]?[0-9][0-9_]*(:[0-5]?[0-9]){1,2}\.[0-9_]*$`)
	floatPattern = regexp.MustCompile(`(?m)^(?:[-+]?([0-9][0-9_,]*)?\.[0-9]*([eE][-+][0-9]+)?)$`)
	dotOnly      = regexp.MustCompile(`^[-+]?\.$`)
	dotBeforeExp = regexp.MustCompile(`(?m)\.([Ee]|$)`)
	leadingInt   = regexp.MustCompile(`^\s*[-+]?\d+(?:_\d+)*`)
	leadingFloat = regexp.MustCompile(`^\s*[-+]?(\d+(?:_\d+)*)?(\.\d+(?:_\d+)*)?([eE][-+]?\d+)?`)
	intPattern   = regexp.MustCompile(`(?m)^(?:[-+]?0b[0-1_,]+|[-+]?0[0-7_,]+|[-+]?(?:0|[1-9](?:[0-9]|,[0-9]|_[0-9])*)|[-+]?0x[0-9a-fA-F_,]+)$`)
)

// tokenize gives the value of a plain scalar.
func tokenize(s string) (any, error) {
	if s == "" {
		return nil, nil
	}
	switch {
	case stringish.MatchString(s) || strings.Contains(s, "\n"):
		switch {
		case utf8.RuneCountInString(s) > 5, notSpecial.MatchString(s):
			return s, nil
		case s == "~" || nullish.MatchString(s):
			return nil, nil
		case truthy.MatchString(s):
			return true, nil
		case falsy.MatchString(s):
			return false, nil
		}
		return s, nil
	case timePattern.MatchString(s), datePattern.MatchString(s):
		return nil, fmt.Errorf("a date or time is not allowed, quote it as text: %s", Quote(s))
	case posInf.MatchString(s):
		return math.Inf(1), nil
	case negInf.MatchString(s):
		return math.Inf(-1), nil
	case nan.MatchString(s):
		return math.NaN(), nil
	case sexagesimal.MatchString(s):
		total := new(big.Int)
		for e, part := range strings.Split(s, ":") {
			total.Add(total, new(big.Int).Mul(prefixInt(part), new(big.Int).Exp(big.NewInt(60), big.NewInt(int64(abs(e-2))), nil)))
		}
		return total, nil
	case sexagesimalF.MatchString(s):
		total := 0.0
		for e, part := range strings.Split(s, ":") {
			total += prefixFloat(part) * pow60(abs(e-2))
		}
		return total, nil
	case floatPattern.MatchString(s):
		if dotOnly.MatchString(s) {
			return s, nil
		}
		f, err := strconv.ParseFloat(dotBeforeExp.ReplaceAllString(strings.NewReplacer(",", "", "_", "").Replace(s), "$1"), 64)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			return nil, notANumber(s)
		}
		return f, nil
	case intPattern.MatchString(s):
		i, ok := new(big.Int).SetString(strings.NewReplacer(",", "", "_", "").Replace(s), 0)
		if !ok {
			return nil, notANumber(s)
		}
		return i, nil
	}
	return s, nil
}

func notANumber(s string) error { return fmt.Errorf("%s is not a number", Quote(s)) }

func abs(n int) int { return max(n, -n) }

func pow60(e int) float64 {
	p := 1.0
	for range e {
		p *= 60
	}
	return p
}

// prefixInt gives the leading integer of s, underscores allowed, else 0.
func prefixInt(s string) *big.Int {
	m := leadingInt.FindString(s)
	i, ok := new(big.Int).SetString(strings.ReplaceAll(strings.TrimSpace(m), "_", ""), 10)
	if !ok {
		return new(big.Int)
	}
	return i
}

// prefixFloat gives the leading float of s, underscores allowed, else 0.
func prefixFloat(s string) float64 {
	m := leadingFloat.FindString(s)
	f, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(m), "_", ""), 64)
	if err != nil {
		return 0
	}
	return f
}

// parseJSON reads JSON: numbers with a fraction or an exponent are floats, the rest integers.
func parseJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	value, err := jsonValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("unexpected token after the JSON value")
	}
	return value, nil
}

func jsonValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '[' {
			list := []any{}
			for dec.More() {
				v, err := jsonValue(dec)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			_, err := dec.Token()
			return list, err
		}
		m := &Map{}
		for dec.More() {
			k, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := jsonValue(dec)
			if err != nil {
				return nil, err
			}
			if m.has(k.(string)) {
				return nil, fmt.Errorf("duplicate key %s", Quote(k.(string)))
			}
			m.Set(k, v)
		}
		_, err := dec.Token()
		return m, err
	case json.Number:
		if strings.ContainsAny(string(t), ".eE") {
			f, err := strconv.ParseFloat(string(t), 64)
			if err != nil && !errors.Is(err, strconv.ErrRange) {
				return nil, err
			}
			return f, nil
		}
		i, _ := new(big.Int).SetString(string(t), 10)
		return i, nil
	}
	return tok, nil
}
