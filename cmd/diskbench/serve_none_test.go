//go:build !viewer

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pkgshed/diskbench/internal/viewer"
)

func TestServeFailsWithoutTheViewer(t *testing.T) {
	// Act
	printed, err := run(t, "serve", "--listen", "127.0.0.1:0")

	// Assert
	require.ErrorIs(t, err, viewer.ErrNotIncluded)
	require.ErrorContains(t, err, "https://github.com/pkgshed/diskbench/releases")
	assert.Empty(t, printed, "it fails before it prints an address")
}

func TestLicencesWithoutTheViewer(t *testing.T) {
	// Act
	printed, err := run(t, "licences")

	// Assert
	require.NoError(t, err)
	assert.Contains(t, printed, "github.com/alecthomas/kong v")
	assert.Contains(t, printed, "Go standard library and runtime")
	assert.Contains(t, printed, "built without the viewer page")
}
