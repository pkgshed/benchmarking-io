//go:build !viewer

package viewer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildWithoutTheViewer(t *testing.T) {
	// Act
	handler, err := Handler("v1.2.3")

	// Assert
	require.ErrorIs(t, err, ErrNotIncluded)
	assert.Nil(t, handler)
	assert.False(t, Included())
}

func TestLicencesWithoutTheViewer(t *testing.T) {
	// Act
	text, err := Licences()

	// Assert
	require.ErrorIs(t, err, ErrNotIncluded)
	assert.Empty(t, text)
}
