package report

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gotest.tools/v3/golden"

	"github.com/pkgshed/benchmarking-io/internal/results"
)

// The tests build reports from the recorded run in the results package.
const fixtureRun = "../results/testdata/run"

var generatedAt = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

// loadRuns loads the fixture count times. Copies after the first get
// their own label, as a comparison of different runs would.
func loadRuns(t *testing.T, count int) []results.Run {
	t.Helper()
	runs := make([]results.Run, count)
	for index := range runs {
		run, err := results.Load(fixtureRun)
		require.NoError(t, err)
		if index > 0 {
			run.Manifest.Label += " copy"
		}
		runs[index] = run
	}
	return runs
}

func TestNewModelForOneRun(t *testing.T) {
	// Arrange
	runs := loadRuns(t, 1)

	// Act
	model := NewModel(runs, 0, "diskbench test", generatedAt)

	// Assert
	assert.Equal(t, "Disk benchmark: Fixture disk", model.Title)
	assert.Equal(t, "2026-12-11T12:00:00Z", model.GeneratedAt)
	assert.Len(t, model.Tests, 5, "the skipped job has no test")
	assert.Equal(t, []SkippedModel{{ID: "trim/randtrim-1m", Reason: "needs a block device target"}}, model.Runs[0].Skipped)

	var order []string
	for _, category := range model.Categories {
		order = append(order, category.ID)
	}
	assert.Equal(t, []string{"random", "mixed", "scaling", "cache", "durability"}, order, "report order")

	for _, test := range model.Tests {
		assert.NotEmpty(t, test.Title, test.ID)
		assert.NotNil(t, test.Results[0], test.ID)
	}
}

func TestNewModelComparesRuns(t *testing.T) {
	// Arrange
	runs := loadRuns(t, 2)

	// Act
	model := NewModel(runs, 1, "diskbench test", generatedAt)

	// Assert
	assert.Equal(t, "Disk benchmark comparison", model.Title)
	assert.Equal(t, 1, model.Comparison.Baseline)
	assert.Len(t, model.Comparison.Scores, 2)
	for _, entry := range model.Comparison.Entries {
		for _, ratio := range entry.Ratios {
			require.NotNil(t, ratio, entry.TestID)
			assert.InDelta(t, 1, float64(*ratio), 0, "identical runs compare as 1 in %s", entry.TestID)
		}
	}
}

func TestWriteCSVFiles(t *testing.T) {
	// Arrange
	directory := t.TempDir()
	model := NewModel(loadRuns(t, 2), 0, "diskbench test", generatedAt)

	// Act
	err := Write(directory, model)

	// Assert
	require.NoError(t, err)
	for _, name := range []string{summaryFile, percentilesFile, timeseriesFile, deviceFile, comparisonFile, scoresFile} {
		t.Run(name, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(directory, name))
			require.NoError(t, err)
			golden.AssertBytes(t, content, name+".golden")
		})
	}
}

func TestWritePage(t *testing.T) {
	// Arrange
	directory := t.TempDir()
	model := NewModel(loadRuns(t, 2), 0, "diskbench test", generatedAt)

	// Act
	err := Write(directory, model)

	// Assert
	require.NoError(t, err)
	page, err := os.ReadFile(filepath.Join(directory, htmlFile))
	require.NoError(t, err)
	assert.Contains(t, string(page), "<title>Disk benchmark comparison</title>")
	assert.Contains(t, string(page), `<script type="application/json" id="report-data">`)
	assert.Contains(t, string(page), `"label":"Fixture disk copy"`)

	data, err := os.ReadFile(filepath.Join(directory, jsonFile))
	require.NoError(t, err)
	var decoded Model
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, model.Title, decoded.Title)
}

func TestWritePageEscapesTitle(t *testing.T) {
	// Arrange
	directory := t.TempDir()
	runs := loadRuns(t, 1)
	runs[0].Manifest.Label = "</title><script>alert(1)</script>"
	model := NewModel(runs, 0, "diskbench test", generatedAt)

	// Act
	err := Write(directory, model)

	// Assert
	require.NoError(t, err)
	page, err := os.ReadFile(filepath.Join(directory, htmlFile))
	require.NoError(t, err)
	assert.NotContains(t, string(page), "<script>alert(1)</script>")
	assert.Contains(t, string(page), "&lt;/title&gt;&lt;script&gt;")
}

// The assets are inlined into script and style elements, so none of
// them may contain a closing script tag.
func TestAssetsCannotCloseTheirElement(t *testing.T) {
	for _, name := range []string{"assets/report.js", "assets/report.css", "assets/echarts/echarts.min.js"} {
		t.Run(name, func(t *testing.T) {
			// Act
			data, err := assets.ReadFile(name)

			// Assert
			require.NoError(t, err)
			assert.NotContains(t, strings.ToLower(string(data)), "</script")
		})
	}
}

func TestNumberEncodesNaNAsNull(t *testing.T) {
	// Arrange
	numbers := []Number{1.5, Number(math.NaN()), Number(math.Inf(1)), 2}

	// Act
	data, err := json.Marshal(numbers)

	// Assert
	require.NoError(t, err)
	assert.JSONEq(t, "[1.5,null,null,2]", string(data))
}
