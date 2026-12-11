package report

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// page is the report frontend: one self-contained HTML file that the
// web/report project builds, with its script, styles and charts inlined.
// It opens offline and can be mailed or archived as a single file.
//
//go:embed frontend/index.html
var page string

// The page carries one of each placeholder, which Write fills in.
const (
	titlePlaceholder = "DISKBENCH_REPORT_TITLE"
	dataPlaceholder  = "DISKBENCH_REPORT_DATA"
)

const (
	htmlFile = "index.html"
	jsonFile = "report.json"
)

// Write generates a report into directory: index.html with the data
// embedded, report.json with the same data, and the CSV files.
func Write(directory string, data PageData) error {
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create report directory: %w", err)
	}
	if err := WritePage(filepath.Join(directory, htmlFile), data); err != nil {
		return err
	}

	indented, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("encode report data: %w", err)
	}
	if err := os.WriteFile(filepath.Join(directory, jsonFile), append(indented, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", jsonFile, err)
	}
	return WriteCSVFiles(directory, data.Runs)
}

// WritePage writes the report page with data embedded. Without runs it
// is a viewer that opens run archives from the reader's disk.
func WritePage(path string, data PageData) error {
	rendered, err := Page(data)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(rendered), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return nil
}

// Page returns the report page with data embedded, for serving.
func Page(data PageData) (string, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("encode report data: %w", err)
	}
	return renderPage(pageTitle(data), encoded)
}

// ViewerPage returns the report page without runs. It opens run
// archives from the reader's disk, and it is the same on every call.
func ViewerPage() (string, error) {
	return Page(PageData{SchemaVersion: SchemaVersion, Runs: []RunReport{}})
}

// pageTitle names the page in the browser tab before its script runs.
func pageTitle(data PageData) string {
	switch len(data.Runs) {
	case 0:
		return "Disk benchmark viewer"
	case 1:
		return "Disk benchmark: " + data.Runs[0].Run.Label
	}
	return "Disk benchmark comparison"
}

// renderPage fills the placeholders of the page. The title is
// HTML-escaped. The data is safe inside its script element because
// encoding/json escapes <, > and &, so it can never close the element.
func renderPage(title string, data []byte) (string, error) {
	return fillPlaceholders(page, map[string]string{
		titlePlaceholder: html.EscapeString(title),
		dataPlaceholder:  string(data),
	})
}

// fillPlaceholders replaces each placeholder, which must occur exactly
// once in template. It locates all of them before replacing any, so a
// value that happens to contain a placeholder name is left alone.
func fillPlaceholders(template string, values map[string]string) (string, error) {
	type position struct {
		start       int
		placeholder string
	}

	var positions []position
	for placeholder := range values {
		if count := strings.Count(template, placeholder); count != 1 {
			return "", fmt.Errorf("render report page: %d %s placeholders, want 1", count, placeholder)
		}
		positions = append(positions, position{strings.Index(template, placeholder), placeholder})
	}
	slices.SortFunc(positions, func(a, b position) int { return cmp.Compare(a.start, b.start) })

	var builder strings.Builder
	previous := 0
	for _, found := range positions {
		builder.WriteString(template[previous:found.start])
		builder.WriteString(values[found.placeholder])
		previous = found.start + len(found.placeholder)
	}
	builder.WriteString(template[previous:])
	return builder.String(), nil
}
