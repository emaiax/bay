package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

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
	if duplicate := duplicateKey(&doc); duplicate != nil {
		return nil, fmt.Errorf("duplicate key %s", Quote(*duplicate))
	}
	if len(doc.Content) == 0 {
		return false, nil
	}
	return toValue(doc.Content[0])
}

// duplicateKey finds the first key that a mapping holds twice, by its raw text, depth first. Merge keys may repeat.
func duplicateKey(node *yaml.Node) *string {
	if node.Kind == yaml.MappingNode {
		var keys []string
		for i := 0; i < len(node.Content); i += 2 {
			if key := node.Content[i]; key.Kind == yaml.ScalarNode && key.Value != "<<" {
				keys = append(keys, key.Value)
			}
		}
		counted := counts(keys)
		for _, key := range keys {
			if counted[key] > 1 {
				return &key
			}
		}
	}
	if node.Kind == yaml.AliasNode {
		return nil
	}
	for _, child := range node.Content {
		if duplicate := duplicateKey(child); duplicate != nil {
			return duplicate
		}
	}
	return nil
}

// counts gives how many times each string is in list
func counts(list []string) map[string]int {
	counted := map[string]int{}
	for _, item := range list {
		counted[item]++
	}
	return counted
}

var errAliases = errors.New("YAML aliases are not allowed")

// coreTags are the YAML tags bay reads. Any other tag names a type of some language, and is refused.
var coreTags = map[yaml.Kind][]string{
	yaml.ScalarNode:   {"!!str", "!!int", "!!float", "!!bool", "!!null", "!!binary"},
	yaml.SequenceNode: {"!!seq"},
	yaml.MappingNode:  {"!!map"},
}

func explicitTag(node *yaml.Node) string {
	if node.Style&yaml.TaggedStyle == 0 {
		return ""
	}
	return node.Tag
}

// toValue gives the value of a node: no alias, and no tag but the core ones.
func toValue(node *yaml.Node) (any, error) {
	if node.Kind == yaml.AliasNode {
		return nil, errAliases
	}
	tag := explicitTag(node)
	if tag != "" && !slices.Contains(coreTags[node.Kind], tag) {
		return nil, fmt.Errorf("YAML tag %s is not allowed", tag)
	}
	switch node.Kind {
	case yaml.ScalarNode:
		return scalar(node, tag)
	case yaml.SequenceNode:
		list := make([]any, 0, len(node.Content))
		for _, child := range node.Content {
			value, err := toValue(child)
			if err != nil {
				return nil, err
			}
			list = append(list, value)
		}
		return list, nil
	case yaml.MappingNode:
		return mapping(node)
	default:
		return nil, fmt.Errorf("unexpected YAML node")
	}
}

func mapping(node *yaml.Node) (*Map, error) {
	fields := &Map{}
	for i := 0; i < len(node.Content); i += 2 {
		keyNode, valueNode := node.Content[i], node.Content[i+1]
		key, err := toValue(keyNode)
		if err != nil {
			return nil, err
		}
		parsed, err := toValue(valueNode)
		if err != nil {
			return nil, err
		}
		// A merge key folds a map, or a list of maps with the first winning, into this one, as revive_hash does.
		if key == "<<" && explicitTag(keyNode) != "!!str" {
			switch typed := parsed.(type) {
			case *Map:
				typed.Each(fields.Set)
				continue
			case []any:
				merged := &Map{}
				allMaps := true
				for _, value := range slices.Backward(typed) {
					if nested, ok := value.(*Map); ok {
						nested.Each(merged.Set)
					} else {
						allMaps = false
					}
				}
				if allMaps {
					merged.Each(fields.Set)
					continue
				}
			}
		}
		fields.Set(key, parsed)
	}
	return fields, nil
}
