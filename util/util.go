package util

import (
	"encoding/json"
	"fmt"
	"math/big"
)

func ToJSON(m map[string]any) *string {
	if m == nil {
		return nil
	}
	b, _ := JSONMarshal(m)
	bStr := string(b)
	return &bStr
}

func JSONMarshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func FromJSON(s string) map[string]any {
	if s == "" {
		return nil
	}

	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil
	}

	return m
}

func StringToBigInt(s string) (*big.Int, error) {
	if s == "" {
		return nil, fmt.Errorf("empty string")
	}

	i := new(big.Int)
	if _, ok := i.SetString(s, 10); !ok {
		return nil, fmt.Errorf("invalid integer string: %s", s)
	}

	return i, nil
}
