package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

func scalar(node *yaml.Node, tag string) (any, error) {
	// A scalar counts as quoted only with no tag of its own, so !!int "1" is the integer 1.
	quoted := node.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0
	if quoted && tag == "" {
		return node.Value, nil
	}
	switch tag {
	case "":
		return tokenize(node.Value)
	case "!!binary":
		if decoded, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(node.Value), "")); err == nil {
			return string(decoded), nil
		}
		return node.Value, nil
	case "!!str":
		return node.Value, nil
	case "!!float":
		value, err := tokenize(node.Value)
		if err != nil {
			return nil, err
		}
		switch typed := value.(type) {
		case float64:
			return typed, nil
		case *big.Int:
			number, _ := new(big.Float).SetInt(typed).Float64()
			return number, nil
		}
		return nil, notANumber(node.Value)
	}
	return tokenize(node.Value)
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
func tokenize(text string) (any, error) {
	if text == "" {
		return nil, nil
	}
	switch {
	case stringish.MatchString(text) || strings.Contains(text, "\n"):
		switch {
		case utf8.RuneCountInString(text) > 5, notSpecial.MatchString(text):
			return text, nil
		case text == "~" || nullish.MatchString(text):
			return nil, nil
		case truthy.MatchString(text):
			return true, nil
		case falsy.MatchString(text):
			return false, nil
		}
		return text, nil
	case timePattern.MatchString(text), datePattern.MatchString(text):
		return nil, fmt.Errorf("a date or time is not allowed, quote it as text: %s", Quote(text))
	case posInf.MatchString(text):
		return math.Inf(1), nil
	case negInf.MatchString(text):
		return math.Inf(-1), nil
	case nan.MatchString(text):
		return math.NaN(), nil
	case sexagesimal.MatchString(text):
		total := new(big.Int)
		for place, part := range strings.Split(text, ":") {
			total.Add(total, new(big.Int).Mul(prefixInt(part), new(big.Int).Exp(big.NewInt(60), big.NewInt(int64(abs(place-2))), nil)))
		}
		return total, nil
	case sexagesimalF.MatchString(text):
		total := 0.0
		for place, part := range strings.Split(text, ":") {
			total += prefixFloat(part) * pow60(abs(place-2))
		}
		return total, nil
	case floatPattern.MatchString(text):
		if dotOnly.MatchString(text) {
			return text, nil
		}
		number, err := strconv.ParseFloat(dotBeforeExp.ReplaceAllString(strings.NewReplacer(",", "", "_", "").Replace(text), "$1"), 64)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			return nil, notANumber(text)
		}
		return number, nil
	case intPattern.MatchString(text):
		bigInt, ok := new(big.Int).SetString(strings.NewReplacer(",", "", "_", "").Replace(text), 0)
		if !ok {
			return nil, notANumber(text)
		}
		return bigInt, nil
	}
	return text, nil
}

func notANumber(text string) error { return fmt.Errorf("%s is not a number", Quote(text)) }

func abs(number int) int { return max(number, -number) }

func pow60(exponent int) float64 {
	power := 1.0
	for range exponent {
		power *= 60
	}
	return power
}

// prefixInt gives the leading integer of text, underscores allowed, else 0.
func prefixInt(text string) *big.Int {
	digits := leadingInt.FindString(text)
	bigInt, ok := new(big.Int).SetString(strings.ReplaceAll(strings.TrimSpace(digits), "_", ""), 10)
	if !ok {
		return new(big.Int)
	}
	return bigInt
}

// prefixFloat gives the leading float of text, underscores allowed, else 0.
func prefixFloat(text string) float64 {
	digits := leadingFloat.FindString(text)
	number, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(digits), "_", ""), 64)
	if err != nil {
		return 0
	}
	return number
}
