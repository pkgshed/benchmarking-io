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

func TestEmbeddedPageHasEachPlaceholderOnce(t *testing.T) {
	for _, placeholder := range []string{titlePlaceholder, dataPlaceholder} {
		t.Run(placeholder, func(t *testing.T) {
			// Act
			count := strings.Count(page, placeholder)

			// Assert
			assert.Equal(t, 1, count, "rebuild the frontend with `just frontend-build`")
		})
	}
}

func TestFillPlaceholders(t *testing.T) {
	// Arrange
	template := "<title>TITLE</title><script>DATA</script>"
	values := map[string]string{"TITLE": "a DATA title", "DATA": `{"title":"TITLE"}`}

	// Act
	filled, err := fillPlaceholders(template, values)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, `<title>a DATA title</title><script>{"title":"TITLE"}</script>`, filled,
		"values that contain placeholder names stay as they are")
}

func TestFillPlaceholdersRejectsMissingOrRepeatedPlaceholders(t *testing.T) {
	for name, template := range map[string]string{
		"missing":  "<title></title>",
		"repeated": "<title>TITLE</title><h1>TITLE</h1>",
	} {
		t.Run(name, func(t *testing.T) {
			// Act
			_, err := fillPlaceholders(template, map[string]string{"TITLE": "x"})

			// Assert
			assert.ErrorContains(t, err, "TITLE placeholders, want 1")
		})
	}
}

// The JSON golden file is also the fixture of the frontend tests and of
// its development server, so both sides work from the same data.
func TestWriteJSON(t *testing.T) {
	// Arrange
	directory := t.TempDir()
	model := NewModel(loadRuns(t, 2), 0, "diskbench test", generatedAt)

	// Act
	err := Write(directory, model)

	// Assert
	require.NoError(t, err)
	content, err := os.ReadFile(filepath.Join(directory, jsonFile))
	require.NoError(t, err)
	golden.AssertBytes(t, content, jsonFile+".golden")
}

func TestFloatEncodesNaNAsNull(t *testing.T) {
	// Arrange
	numbers := []Float{1.5, Float(math.NaN()), Float(math.Inf(1)), 2}

	// Act
	data, err := json.Marshal(numbers)

	// Assert
	require.NoError(t, err)
	assert.JSONEq(t, "[1.5,null,null,2]", string(data))
}
