// Package licences holds the licence texts of the Go code that is
// compiled into diskbench, so that the binary can show the terms of
// what it redistributes.
package licences

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// Module is one piece of Go code in diskbench with its licence terms: a
// module, or the Go standard library and runtime, which has no version.
type Module struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Text    string `json:"text"`
}

// encodedModules is the output of scripts/generate-licences.sh.
//
//go:embed go-modules.json
var encodedModules []byte

// separator sets one licence text apart from the next.
var separator = strings.Repeat("-", 72)

// GoModules returns the Go modules in diskbench, and the Go standard
// library and runtime, with their licence texts.
func GoModules() ([]Module, error) {
	var modules []Module
	if err := json.Unmarshal(encodedModules, &modules); err != nil {
		return nil, fmt.Errorf("decode licences of the Go modules: %w", err)
	}
	return modules, nil
}

// Text lays out the licence texts of modules for a terminal: each under
// its name and version, set apart by a line.
func Text(modules []Module) string {
	var builder strings.Builder
	for _, module := range modules {
		builder.WriteString(strings.TrimSpace(module.Name + " " + module.Version))
		builder.WriteString("\n\n")
		builder.WriteString(module.Text)
		builder.WriteString("\n\n")
		builder.WriteString(separator)
		builder.WriteString("\n\n")
	}
	return builder.String()
}
