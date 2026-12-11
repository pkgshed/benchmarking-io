package report

import (
	"encoding/csv"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/results"
)

func loadRuns(t *testing.T, count int) []results.Run {
	t.Helper()
	run, err := results.Load("../results/testdata/run")
	if err != nil {
		t.Fatalf("load fixture run: %v", err)
	}
	runs := make([]results.Run, count)
	for index := range runs {
		runs[index] = run
	}
	return runs
}

var generatedAt = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func TestNewModelForOneRun(t *testing.T) {
	model := NewModel(loadRuns(t, 1), 0, "diskbench test", generatedAt)

	if model.Title != "Disk benchmark: Fixture disk" {
		t.Errorf("title = %q", model.Title)
	}
	if len(model.Tests) != 5 {
		t.Errorf("tests = %d, want 5 without the skipped job", len(model.Tests))
	}
	if got := model.Runs[0].Skipped; len(got) != 1 || got[0].ID != "trim/randtrim-1m" {
		t.Errorf("skipped = %+v", got)
	}

	var order []string
	for _, category := range model.Categories {
		order = append(order, category.ID)
	}
	if got := strings.Join(order, ","); got != "random,mixed,scaling,cache,durability" {
		t.Errorf("category order = %s, want report order", got)
	}

	for _, test := range model.Tests {
		if test.Title == "" || test.Results[0] == nil {
			t.Errorf("test %s lacks its title or result", test.ID)
		}
	}
}

func TestNewModelComparesRuns(t *testing.T) {
	model := NewModel(loadRuns(t, 2), 1, "diskbench test", generatedAt)
	if model.Comparison.Baseline != 1 || len(model.Comparison.Scores) != 2 {
		t.Fatalf("comparison = %+v", model.Comparison)
	}
	for _, entry := range model.Comparison.Entries {
		for _, ratio := range entry.Ratios {
			if ratio == nil || *ratio != 1 {
				t.Errorf("identical runs must compare as 1, entry %s has %v", entry.TestID, ratio)
			}
		}
	}
}

func TestWrite(t *testing.T) {
	directory := t.TempDir()
	model := NewModel(loadRuns(t, 2), 0, "diskbench test", generatedAt)
	if err := Write(directory, model); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	page, err := os.ReadFile(filepath.Join(directory, htmlFile))
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	for _, fragment := range []string{"<title>Disk benchmark comparison</title>", `id="report-data"`, "echarts", `"Fixture disk"`} {
		if !strings.Contains(html, fragment) {
			t.Errorf("index.html lacks %q", fragment)
		}
	}

	data, err := os.ReadFile(filepath.Join(directory, jsonFile))
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Errorf("report.json is not valid JSON: %v", err)
	}

	for _, name := range []string{summaryFile, percentilesFile, timeseriesFile, deviceFile, comparisonFile, scoresFile} {
		file, err := os.Open(filepath.Join(directory, name))
		if err != nil {
			t.Errorf("open %s: %v", name, err)
			continue
		}
		rows, err := csv.NewReader(file).ReadAll()
		file.Close()
		if err != nil {
			t.Errorf("%s is not valid CSV: %v", name, err)
			continue
		}
		if len(rows) == 0 {
			t.Errorf("%s has no header", name)
		}
	}
}

func TestSummaryColumns(t *testing.T) {
	model := NewModel(loadRuns(t, 1), 0, "diskbench test", generatedAt)
	rows := summaryRows(model)

	header := strings.Join(rows[0], ",")
	for _, column := range []string{"iops", "bandwidth_mb_s", "latency_p99_us", "latency_p99_9_us"} {
		if !strings.Contains(header, column) {
			t.Errorf("summary header lacks %s: %s", column, header)
		}
	}
	// One row per group and direction: 1 random read, reader and writer,
	// 7 sweep points, 2 cache groups, and a write plus sync row.
	if got := len(rows) - 1; got != 1+2+7+2+2 {
		t.Errorf("summary rows = %d, want 14", got)
	}
}

// The assets are inlined into <script> and <style> elements, so none of
// them may contain a closing script tag.
func TestAssetsCannotCloseTheirElement(t *testing.T) {
	for _, name := range []string{"assets/report.js", "assets/report.css", "assets/echarts/echarts.min.js"} {
		data, err := assets.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(data)), "</script") {
			t.Errorf("%s contains </script", name)
		}
	}
}

func TestNumberEncodesNaNAsNull(t *testing.T) {
	data, err := json.Marshal([]Number{1.5, Number(math.NaN()), 2})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "[1.5,null,2]" {
		t.Errorf("encoded %s", data)
	}
}
