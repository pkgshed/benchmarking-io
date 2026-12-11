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

func TestNewRunReport(t *testing.T) {
	// Arrange
	run := loadRuns(t, 1)[0]

	// Act
	report := NewRunReport(run, "diskbench test")

	// Assert
	assert.Equal(t, SchemaVersion, report.SchemaVersion)
	assert.Equal(t, "Fixture disk", report.Run.Label)
	assert.Len(t, report.Tests, 5, "the skipped job has no test")
	assert.Equal(t, []SkippedModel{{ID: "trim/randtrim-1m", Reason: "needs a block device target"}}, report.Run.Skipped)

	var order []string
	var ranks []int
	for _, category := range report.Categories {
		order = append(order, category.ID)
		ranks = append(ranks, category.Rank)
	}
	assert.Equal(t, []string{"random", "mixed", "scaling", "cache", "durability"}, order, "report order")
	assert.IsIncreasing(t, ranks)

	for _, test := range report.Tests {
		assert.NotEmpty(t, test.Title, test.ID)
		assert.Equal(t, "completed", test.Result.Status, test.ID)
	}
	assert.Len(t, report.Headlines, 6, "one per test, two for the cache test's groups")
}

// The golden document is also the fixture of the frontend tests and of
// its development server, so both sides work from the same data.
func TestRunReportJSON(t *testing.T) {
	// Arrange
	report := NewRunReport(loadRuns(t, 1)[0], "diskbench test")

	// Act
	content, err := json.MarshalIndent(report, "", "  ")

	// Assert
	require.NoError(t, err)
	golden.AssertBytes(t, append(content, '\n'), "run-report.json.golden")
}

func TestNewPageData(t *testing.T) {
	// Arrange
	runs := loadRuns(t, 2)

	// Act
	data := NewPageData(runs, 1, "diskbench test", generatedAt)

	// Assert
	assert.Equal(t, SchemaVersion, data.SchemaVersion)
	assert.Equal(t, "2026-12-11T12:00:00Z", data.GeneratedAt)
	assert.Equal(t, 1, data.Baseline)
	require.Len(t, data.Runs, 2)
	assert.Equal(t, "Fixture disk copy", data.Runs[1].Run.Label)
}

func TestViewerPage(t *testing.T) {
	// Act
	first, firstErr := ViewerPage()
	second, secondErr := ViewerPage()

	// Assert
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, first, second, "the viewer page is the same on every call")
	assert.Contains(t, first, "<title>Disk benchmark viewer</title>")
	assert.Contains(t, first, `"runs":[]`)
}

func TestPageTitle(t *testing.T) {
	tests := map[int]string{
		0: "Disk benchmark viewer",
		1: "Disk benchmark: Fixture disk",
		2: "Disk benchmark comparison",
	}
	for count, want := range tests {
		t.Run(want, func(t *testing.T) {
			// Arrange
			data := NewPageData(loadRuns(t, count), 0, "diskbench test", generatedAt)

			// Act
			title := pageTitle(data)

			// Assert
			assert.Equal(t, want, title)
		})
	}
}

func TestWriteCSVFiles(t *testing.T) {
	// Arrange
	directory := t.TempDir()
	data := NewPageData(loadRuns(t, 2), 0, "diskbench test", generatedAt)

	// Act
	err := Write(directory, data)

	// Assert
	require.NoError(t, err)
	for _, name := range []string{summaryFile, percentilesFile, timeseriesFile, deviceFile} {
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
	data := NewPageData(loadRuns(t, 2), 0, "diskbench test", generatedAt)

	// Act
	err := Write(directory, data)

	// Assert
	require.NoError(t, err)
	page, err := os.ReadFile(filepath.Join(directory, htmlFile))
	require.NoError(t, err)
	assert.Contains(t, string(page), "<title>Disk benchmark comparison</title>")
	assert.Contains(t, string(page), `<script type="application/json" id="report-data">`)
	assert.Contains(t, string(page), `"label":"Fixture disk copy"`)

	content, err := os.ReadFile(filepath.Join(directory, jsonFile))
	require.NoError(t, err)
	var decoded PageData
	require.NoError(t, json.Unmarshal(content, &decoded))
	assert.Equal(t, data.Baseline, decoded.Baseline)
	assert.Len(t, decoded.Runs, 2)
}

func TestWritePageEscapesTitle(t *testing.T) {
	// Arrange
	directory := t.TempDir()
	runs := loadRuns(t, 1)
	runs[0].Manifest.Label = "</title><script>alert(1)</script>"
	data := NewPageData(runs, 0, "diskbench test", generatedAt)

	// Act
	err := Write(directory, data)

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

func TestFloatEncodesNaNAsNull(t *testing.T) {
	// Arrange
	numbers := []Float{1.5, Float(math.NaN()), Float(math.Inf(1)), 2}

	// Act
	data, err := json.Marshal(numbers)

	// Assert
	require.NoError(t, err)
	assert.JSONEq(t, "[1.5,null,null,2]", string(data))
}
