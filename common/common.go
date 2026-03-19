package common

import (
	"encoding/json"
	"strings"
)

func Must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// StartWith returns true if s starts with any of the prefixes.
func StartsWith(s string, prefix ...string) bool {
	for _, p := range prefix {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// TrimPrefix calls strings.TrimPrefix for each prefix.
func TrimPrefix(s string, prefix ...string) string {
	for _, p := range prefix {
		s = strings.TrimPrefix(s, p)
	}
	return s
}

func UnmarshalJSON[T any](b []byte) (T, error) {
	var res T
	if err := json.Unmarshal(b, &res); err != nil {
		return res, err
	}
	return res, nil
}
