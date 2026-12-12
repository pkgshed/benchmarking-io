//go:build !viewer

package viewer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildWithoutTheViewer(t *testing.T) {
	// Act
	handler, err := Handler()

	// Assert
	require.ErrorIs(t, err, ErrNotIncluded)
	assert.Nil(t, handler)
	assert.False(t, Included())
}
