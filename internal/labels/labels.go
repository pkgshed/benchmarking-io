// Package labels parses the free-text labels that a user attaches to a
// run, such as raid=raid10. diskbench records them and sets none itself.
package labels

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Limits keep labels usable as table rows and CSV values.
const (
	MaxCount       = 32
	MaxKeyLength   = 63
	MaxValueLength = 256
)

// ErrNoSeparator reports a label without the "=" between key and value.
var ErrNoSeparator = errors.New("want KEY=VALUE")

// keyPattern keeps keys lowercase, so that two spellings never name the
// same thing and a key works as a column name.
var keyPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9._-]*[a-z0-9])?$`)

// Parse turns KEY=VALUE pairs into labels. A value may contain "=": the
// first one ends the key. Spaces around a value are dropped.
func Parse(pairs []string) (map[string]string, error) {
	if len(pairs) > MaxCount {
		return nil, fmt.Errorf("%d labels, want at most %d", len(pairs), MaxCount)
	}

	parsed := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		key, value, found := strings.Cut(pair, "=")
		if !found {
			return nil, fmt.Errorf("label %q: %w", pair, ErrNoSeparator)
		}
		value = strings.TrimSpace(value)
		if err := checkKey(key); err != nil {
			return nil, fmt.Errorf("label %q: %w", pair, err)
		}
		if err := checkValue(value); err != nil {
			return nil, fmt.Errorf("label %q: %w", pair, err)
		}
		if _, repeated := parsed[key]; repeated {
			return nil, fmt.Errorf("label %q: the key %q is set twice", pair, key)
		}
		parsed[key] = value
	}
	return parsed, nil
}

func checkKey(key string) error {
	switch {
	case key == "":
		return errors.New("the key is empty")
	case len(key) > MaxKeyLength:
		return fmt.Errorf("the key has %d characters, want at most %d", len(key), MaxKeyLength)
	case !keyPattern.MatchString(key):
		return errors.New("the key may hold lowercase letters, digits, dots, dashes and underscores, and starts and ends with a letter or digit")
	}
	return nil
}

func checkValue(value string) error {
	switch {
	case value == "":
		return errors.New("the value is empty")
	case len([]rune(value)) > MaxValueLength:
		return fmt.Errorf("the value has %d characters, want at most %d", len([]rune(value)), MaxValueLength)
	case strings.ContainsFunc(value, unicode.IsControl):
		return errors.New("the value must be one line without control characters")
	}
	return nil
}
