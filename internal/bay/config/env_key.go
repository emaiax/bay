package config

import (
	"regexp"
	"strings"
)

var notEnvChar = regexp.MustCompile(`[^A-Z0-9]`)

// EnvKey is the part of BAY_INHERIT_<KEY> that an id gives.
func EnvKey(itemID string) string { return notEnvChar.ReplaceAllString(strings.ToUpper(itemID), "_") }
