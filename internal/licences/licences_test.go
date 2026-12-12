package licences

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// "just check" regenerates the file and fails when it is out of date.
// This test guards its shape.
func TestGoModules(t *testing.T) {
	// Act
	modules, err := GoModules()

	// Assert
	require.NoError(t, err)
	var names []string
	for _, module := range modules {
		names = append(names, module.Name)
		assert.NotEmpty(t, module.Text, module.Name)
	}
	assert.Equal(t, []string{
		"github.com/alecthomas/kong",
		"github.com/lmittmann/tint",
		"golang.org/x/sys",
		"Go standard library and runtime",
	}, names)

	last := modules[len(modules)-1]
	assert.Empty(t, last.Version, "the text of Go is the same for every version")
	assert.Contains(t, last.Text, "Redistribution and use in source and binary forms", "the BSD terms of Go")
}

func TestText(t *testing.T) {
	// Arrange
	modules := []Module{
		{Name: "example.com/module", Version: "v1.2.3", Text: "First terms."},
		{Name: "Go standard library and runtime", Text: "Second terms."},
	}

	// Act
	text := Text(modules)

	// Assert
	line := "------------------------------------------------------------------------"
	assert.Equal(t, "example.com/module v1.2.3\n\nFirst terms.\n\n"+line+"\n\n"+
		"Go standard library and runtime\n\nSecond terms.\n\n"+line+"\n\n", text)
}

func TestTextOfNoModules(t *testing.T) {
	// Act
	text := Text(nil)

	// Assert
	assert.Empty(t, text)
}
