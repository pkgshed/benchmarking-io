package archive

import (
	"archive/zip"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gotest.tools/v3/golden"

	"github.com/pkgshed/diskbench/internal/report"
	"github.com/pkgshed/diskbench/internal/results"
)

// The tests archive the recorded run of the results package.
const fixtureRun = "../results/testdata/run"

func loadRun(t *testing.T) results.Run {
	t.Helper()
	run, err := results.Load(fixtureRun)
	require.NoError(t, err)
	return run
}

func writeArchive(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "run"+Extension)
	require.NoError(t, Write(path, loadRun(t), "diskbench test"))
	return path
}

func readEntry(t *testing.T, archive *zip.ReadCloser, name string) []byte {
	t.Helper()
	file, err := archive.Open(name)
	require.NoError(t, err)
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(file)
	require.NoError(t, err)
	return content
}

// The golden archive is also the fixture of the frontend's archive
// reader, so both sides agree on the format.
func TestWriteIsReproducible(t *testing.T) {
	// Arrange
	first := writeArchive(t)
	second := writeArchive(t)

	// Act
	firstBytes, err := os.ReadFile(first)
	require.NoError(t, err)
	secondBytes, err := os.ReadFile(second)
	require.NoError(t, err)

	// Assert
	assert.Equal(t, firstBytes, secondBytes, "the same run gives the same bytes")
	golden.AssertBytes(t, firstBytes, "fixture.diskbench.zip.golden")
}

func TestWriteLaysOutEntries(t *testing.T) {
	// Arrange
	path := writeArchive(t)

	// Act
	archive, err := zip.OpenReader(path)
	require.NoError(t, err)
	defer func() { _ = archive.Close() }()

	// Assert
	var names []string
	for _, file := range archive.File {
		names = append(names, file.Name)
	}
	assert.Equal(t, []string{ManifestName, ReportName}, names[:2], "the manifest comes first")
	assert.Equal(t, []string{
		"csv/summary.csv", "csv/latency-percentiles.csv", "csv/timeseries.csv", "csv/device-timeseries.csv",
		"csv/labels.csv",
	}, names[2:7])
	assert.Contains(t, names, "raw/run.json")
	assert.Contains(t, names, "raw/jobs/random/randread-4k-qd32/fio.json")
	assert.True(t, slices.IsSorted(names[7:]), "raw files are sorted")
	for _, name := range names {
		assert.False(t, strings.HasPrefix(name, "raw/report/"), "the report directory stays out: %s", name)
	}
}

func TestWriteDescribesTheArchive(t *testing.T) {
	// Arrange
	path := writeArchive(t)
	archive, err := zip.OpenReader(path)
	require.NoError(t, err)
	defer func() { _ = archive.Close() }()

	// Act
	var manifest Manifest
	require.NoError(t, json.Unmarshal(readEntry(t, archive, ManifestName), &manifest))
	var document report.RunReport
	require.NoError(t, json.Unmarshal(readEntry(t, archive, ReportName), &document))

	// Assert
	assert.Equal(t, Manifest{Format: Format, SchemaVersion: report.SchemaVersion, Name: "Fixture disk", Tool: "diskbench test"}, manifest)
	assert.Equal(t, "Fixture disk", document.Run.Name)
	assert.Len(t, document.Tests, 5)
}

func TestWriteKeepsTheRawRun(t *testing.T) {
	// Arrange
	path := writeArchive(t)
	archive, err := zip.OpenReader(path)
	require.NoError(t, err)
	defer func() { _ = archive.Close() }()

	// Act
	archived := readEntry(t, archive, "raw/jobs/random/randread-4k-qd32/fio.json")

	// Assert
	original, err := os.ReadFile(filepath.Join(fixtureRun, "jobs/random/randread-4k-qd32/fio.json"))
	require.NoError(t, err)
	assert.Equal(t, original, archived)
}

func TestWriteNeverReplacesAFile(t *testing.T) {
	// Arrange
	path := filepath.Join(t.TempDir(), "taken"+Extension)
	require.NoError(t, os.WriteFile(path, []byte("keep me"), 0o644))

	// Act
	err := Write(path, loadRun(t), "diskbench test")

	// Assert
	require.ErrorIs(t, err, fs.ErrExist)
	content, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, "keep me", string(content))
}

func TestPathFor(t *testing.T) {
	// Act
	path := PathFor("results/20261211T150301Z-disk/")

	// Assert
	assert.Equal(t, "results/20261211T150301Z-disk.diskbench.zip", path)
}
