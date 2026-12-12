package licences

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// "just check" regenerates the file and fails when it is out of date.
// This test guards its shape.
func TestGoModules(t *testing.T) {
	// Act
	text := GoModules()

	// Assert
	for _, heading := range []string{
		"github.com/alecthomas/kong v",
		"github.com/lmittmann/tint v",
		"golang.org/x/sys v",
		"Go standard library and runtime",
	} {
		assert.Contains(t, text, heading)
	}
	assert.Contains(t, text, "Redistribution and use in source and binary forms", "the BSD terms of Go")
}
