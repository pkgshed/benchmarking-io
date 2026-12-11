package jobfile

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"
)

// GlobalSection is the name of fio's section for shared defaults.
const GlobalSection = "global"

// Option is one line of a fio section. Flags such as "stonewall" have no
// value.
type Option struct {
	Key      string
	Value    string
	HasValue bool
}

// Section is one bracketed section of a fio job file.
type Section struct {
	Name    string
	Options []Option
}

// IsGlobal reports whether the section holds defaults for the others.
func (s Section) IsGlobal() bool {
	return s.Name == GlobalSection
}

// parseSections reads the INI structure of a fio job file.
//
// It understands what the built-in suite uses: sections, key=value
// options, flag options and whole-line comments starting with '#' or ';'.
// The include directive is refused, because its target could not be
// resolved against an embedded suite.
func parseSections(source []byte) ([]Section, error) {
	var sections []Section
	scanner := bufio.NewScanner(bytes.NewReader(source))

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if name, isHeader := sectionName(line); isHeader {
			if name == "" {
				return nil, fmt.Errorf("line %d: empty section name", lineNumber)
			}
			sections = append(sections, Section{Name: name})
			continue
		}

		if strings.HasPrefix(line, "include ") {
			return nil, fmt.Errorf("line %d: include is not supported, inline the options instead", lineNumber)
		}
		if len(sections) == 0 {
			return nil, fmt.Errorf("line %d: option %q appears before the first section", lineNumber, line)
		}

		current := &sections[len(sections)-1]
		current.Options = append(current.Options, parseOption(line))
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read job file: %w", err)
	}
	return sections, nil
}

func sectionName(line string) (string, bool) {
	if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
		return "", false
	}
	return strings.TrimSpace(line[1 : len(line)-1]), true
}

func parseOption(line string) Option {
	key, value, hasValue := strings.Cut(line, "=")
	return Option{
		Key:      strings.TrimSpace(key),
		Value:    strings.TrimSpace(value),
		HasValue: hasValue,
	}
}
