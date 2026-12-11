package profile

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pkgshed/benchmarking-io/internal/units"
)

func TestParse(t *testing.T) {
	// Arrange
	data, err := os.ReadFile(filepath.Join("testdata", "quick.json"))
	require.NoError(t, err)

	// Act
	profile, err := Parse("quick", data)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "quick", profile.Name)
	assert.Equal(t, units.Bytes(4<<30), profile.Size)
	assert.Equal(t, 2*time.Second, profile.RampTime)
	assert.Equal(t, 3*time.Minute, profile.Runtimes[Sustained])
	assert.Equal(t, []string{"prepare/fill", "random/randread-4k-qd32"}, profile.Jobs)
}

func TestVariables(t *testing.T) {
	// Arrange
	data, err := os.ReadFile(filepath.Join("testdata", "quick.json"))
	require.NoError(t, err)
	profile, err := Parse("quick", data)
	require.NoError(t, err)

	// Act
	variables := profile.Variables()

	// Assert
	assert.Equal(t, map[string]string{
		"RAMP_TIME":         "2",
		"BURST_RUNTIME":     "10",
		"POINT_RUNTIME":     "5",
		"RUNTIME":           "15",
		"MEDIUM_RUNTIME":    "60",
		"SUSTAINED_RUNTIME": "180",
	}, variables)
}

func TestParseRejectsInvalidProfiles(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "invalid", "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			// Arrange
			data, err := os.ReadFile(path)
			require.NoError(t, err)

			// Act
			_, err = Parse("broken", data)

			// Assert
			assert.Error(t, err)
		})
	}
}

func TestRuntimeClassVariable(t *testing.T) {
	tests := map[RuntimeClass]string{
		Burst:     "BURST_RUNTIME",
		Point:     "POINT_RUNTIME",
		Standard:  "RUNTIME",
		Medium:    "MEDIUM_RUNTIME",
		Sustained: "SUSTAINED_RUNTIME",
	}
	for class, want := range tests {
		t.Run(string(class), func(t *testing.T) {
			// Act
			got := class.Variable()

			// Assert
			assert.Equal(t, want, got)
		})
	}
}

func TestParseRuntimeClassRejectsUnknownClass(t *testing.T) {
	// Act
	_, err := ParseRuntimeClass("long")

	// Assert
	assert.ErrorContains(t, err, "burst, point, standard, medium, sustained")
}
