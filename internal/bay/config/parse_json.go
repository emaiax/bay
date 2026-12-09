package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"strconv"
	"strings"
)

// parseJSON reads JSON: numbers with a fraction or an exponent are floats, the rest integers.
func parseJSON(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := jsonValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("unexpected token after the JSON value")
	}
	return value, nil
}

func jsonValue(decoder *json.Decoder) (any, error) {
	first, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch typed := first.(type) {
	case json.Delim:
		if typed == '[' {
			list := []any{}
			for decoder.More() {
				value, err := jsonValue(decoder)
				if err != nil {
					return nil, err
				}
				list = append(list, value)
			}
			_, err := decoder.Token()
			return list, err
		}
		fields := &Map{}
		for decoder.More() {
			token, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			value, err := jsonValue(decoder)
			if err != nil {
				return nil, err
			}
			if fields.has(token.(string)) {
				return nil, fmt.Errorf("duplicate key %s", Quote(token.(string)))
			}
			fields.Set(token, value)
		}
		_, err := decoder.Token()
		return fields, err
	case json.Number:
		if strings.ContainsAny(string(typed), ".eE") {
			number, err := strconv.ParseFloat(string(typed), 64)
			if err != nil && !errors.Is(err, strconv.ErrRange) {
				return nil, err
			}
			return number, nil
		}
		bigInt, _ := new(big.Int).SetString(string(typed), 10)
		return bigInt, nil
	}
	return first, nil
}
