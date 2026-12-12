package report

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gotest.tools/v3/golden"

	"github.com/pkgshed/diskbench/internal/results"
)

// The tests build reports from the recorded run in the results package.
const fixtureRun = "../results/testdata/run"

// loadRuns loads the fixture count times. Copies after the first get
// their own name, as a comparison of different runs would.
func loadRuns(t *testing.T, count int) []results.Run {
	t.Helper()
	runs := make([]results.Run, count)
	for index := range runs {
		run, err := results.Load(fixtureRun)
		require.NoError(t, err)
		if index > 0 {
			run.Manifest.Name += " copy"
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
	assert.Equal(t, "Fixture disk", report.Run.Name)
	assert.Equal(t, map[string]string{"cooling": "heatsink", "os": "Debian 14 host"}, report.Run.Labels)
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

func TestViewerPage(t *testing.T) {
	// Act
	page := ViewerPage()

	// Assert
	assert.Contains(t, page, "<title>Disk benchmark viewer</title>", "rebuild the frontend with `just frontend-build`")
	assert.NotContains(t, page, "Fixture disk", "the page holds no run")
}

func TestCSVFiles(t *testing.T) {
	// Arrange
	var reports []RunReport
	for _, run := range loadRuns(t, 2) {
		reports = append(reports, NewRunReport(run, "diskbench test"))
	}

	// Act
	files, err := CSVFiles(reports)

	// Assert
	require.NoError(t, err)
	var names []string
	for _, file := range files {
		names = append(names, file.Name)
		t.Run(file.Name, func(t *testing.T) {
			golden.AssertBytes(t, file.Content, file.Name+".golden")
		})
	}
	assert.Equal(t, []string{summaryFile, percentilesFile, timeseriesFile, deviceFile, labelsFile}, names)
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
