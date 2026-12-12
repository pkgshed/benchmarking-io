// Package licences holds the licence texts of the Go code that is
// compiled into diskbench, so that the binary can show the terms of
// what it redistributes.
package licences

import _ "embed"

// goModules is the output of scripts/generate-licences.sh: the licence
// texts of every Go module in diskbench, and of the Go standard library
// and runtime.
//
//go:embed go-modules.txt
var goModules string

// GoModules returns the licence texts of the Go modules in diskbench,
// and of the Go standard library and runtime.
func GoModules() string {
	return goModules
}
