package report

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"text/template"
)

// The report page is one self-contained HTML file: ECharts, the page
// script, the style sheet and the data are all inlined, so it opens
// offline and can be mailed or archived as a single file.
//
//go:embed assets/report.html assets/report.css assets/report.js assets/echarts/echarts.min.js
var assets embed.FS

const (
	htmlFile = "index.html"
	jsonFile = "report.json"
)

// Write generates the report into directory: index.html, report.json
// with the same data, and the CSV files.
func Write(directory string, model Model) error {
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("create report directory: %w", err)
	}

	data, err := json.Marshal(model)
	if err != nil {
		return fmt.Errorf("encode report data: %w", err)
	}
	if err := writeHTML(filepath.Join(directory, htmlFile), model.Title, data); err != nil {
		return err
	}

	indented, err := json.MarshalIndent(model, "", "  ")
	if err != nil {
		return fmt.Errorf("encode report data: %w", err)
	}
	if err := os.WriteFile(filepath.Join(directory, jsonFile), append(indented, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", jsonFile, err)
	}
	return writeCSVFiles(directory, model)
}

// page holds the pieces inlined into the HTML template. The template is
// text/template, so Title is escaped here. The JSON is safe inside a
// script element because encoding/json escapes <, > and &.
type page struct {
	Title   string
	Style   string
	ECharts string
	Data    string
	Script  string
}

func writeHTML(path, title string, data []byte) error {
	layout, err := assets.ReadFile("assets/report.html")
	if err != nil {
		return err
	}
	parsed, err := template.New("report").Parse(string(layout))
	if err != nil {
		return fmt.Errorf("parse report template: %w", err)
	}

	content := page{Title: html.EscapeString(title), Data: string(data)}
	for _, asset := range []struct {
		name   string
		target *string
	}{
		{"assets/report.css", &content.Style},
		{"assets/echarts/echarts.min.js", &content.ECharts},
		{"assets/report.js", &content.Script},
	} {
		text, err := assets.ReadFile(asset.name)
		if err != nil {
			return err
		}
		*asset.target = string(text)
	}

	var buffer bytes.Buffer
	if err := parsed.Execute(&buffer, content); err != nil {
		return fmt.Errorf("render report: %w", err)
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return nil
}
