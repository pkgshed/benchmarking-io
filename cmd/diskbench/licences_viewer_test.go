//go:build viewer

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLicencesWithTheViewer(t *testing.T) {
	// Act
	printed, err := run(t, "licences")

	// Assert
	require.NoError(t, err)
	assert.Contains(t, printed, "github.com/alecthomas/kong v")
	assert.Contains(t, printed, "Packages of the viewer page")
	assert.Contains(t, printed, "echarts")
	assert.NotContains(t, printed, "built without the viewer page")
}
