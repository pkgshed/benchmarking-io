package manifest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeManifest stores content as the run.json of a new run directory.
func writeManifest(t *testing.T, content string) string {
	t.Helper()
	runDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(runDir, FileName), []byte(content), 0o644))
	return runDir
}

func TestWriteAndRead(t *testing.T) {
	// Arrange
	runDir := t.TempDir()
	written := Run{
		SchemaVersion: SchemaVersion,
		Name:          "Example drive",
		Labels:        map[string]string{"raid": "raid10"},
		Status:        RunCompleted,
	}

	// Act
	writeErr := Write(runDir, written)
	read, readErr := Read(runDir)

	// Assert
	require.NoError(t, writeErr)
	require.NoError(t, readErr)
	assert.Equal(t, "Example drive", read.Name)
	assert.Equal(t, map[string]string{"raid": "raid10"}, read.Labels)
}

// diskbench 0.1.0 wrote schema 1, which kept the name in the label field.
func TestReadTakesTheNameFromTheLabelOfSchema1(t *testing.T) {
	// Arrange
	runDir := writeManifest(t, `{"schema_version": 1, "label": "Old drive", "status": "completed"}`)

	// Act
	run, err := Read(runDir)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "Old drive", run.Name)
	assert.Empty(t, run.Labels)
	assert.Equal(t, SchemaVersion, run.SchemaVersion, "the run reads as the current schema")
}

func TestReadRejectsOtherSchemas(t *testing.T) {
	for name, content := range map[string]string{
		"newer":   `{"schema_version": 3, "name": "Future drive"}`,
		"missing": `{"name": "No version"}`,
	} {
		t.Run(name, func(t *testing.T) {
			// Arrange
			runDir := writeManifest(t, content)

			// Act
			_, err := Read(runDir)

			// Assert
			assert.ErrorContains(t, err, "schema version")
		})
	}
}

func TestReadRejectsBrokenManifests(t *testing.T) {
	// Arrange
	runDir := writeManifest(t, `{"schema_version": 2,`)

	// Act
	_, err := Read(runDir)

	// Assert
	assert.ErrorContains(t, err, "decode manifest")
}
