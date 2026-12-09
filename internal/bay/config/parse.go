package config

import (
	"os"
	"strings"
)

// parse reads a .json file as JSON and any other as YAML 1.1, so yes is true, 1:00 is 3600 and
// a date is refused. Both refuse a doubled key, which the parsers would otherwise keep the last of.
func parse(path string) (any, error) {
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
