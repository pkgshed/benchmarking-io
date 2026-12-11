package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/report"
	"github.com/pkgshed/benchmarking-io/internal/results"
)

// reportPage is the HTML file inside a report directory.
const reportPage = "index.html"

// ReportCmd builds a report from finished runs.
type ReportCmd struct {
	Output   string   `type:"path" placeholder:"DIR" help:"Report directory; RUN-DIR/report for a single run. Required for several runs."`
	Baseline string   `default:"1" placeholder:"N|LABEL" help:"Run the others are compared with: its position among the run directories, counted from 1, or its label."`
	RunDirs  []string `arg:"" name:"run-dir" type:"existingdir" help:"Run directories to report on, at most eight."`
}

// Validate checks the run count. kong calls it after parsing.
func (c *ReportCmd) Validate() error {
	switch {
	case len(c.RunDirs) > report.MaxRuns:
		return fmt.Errorf("compare at most %d runs, so every run keeps a distinguishable colour", report.MaxRuns)
	case len(c.RunDirs) > 1 && c.Output == "":
		return errors.New("--output is required when comparing several runs")
	}
	return nil
}

// Run writes the report and prints the path of its page.
func (c *ReportCmd) Run(env *environment) error {
	baseline, err := resolveBaseline(c.Baseline, c.RunDirs)
	if err != nil {
		return err
	}

	outputDir := c.Output
	if outputDir == "" {
		outputDir = filepath.Join(c.RunDirs[0], manifest.ReportDir)
	}
	if err := writeReport(c.RunDirs, baseline, outputDir, env.tool); err != nil {
		return err
	}
	_, err = fmt.Fprintln(env.stdout, filepath.Join(outputDir, reportPage))
	return err
}

// resolveBaseline accepts a position counted from 1 or a run label.
func resolveBaseline(text string, runDirs []string) (int, error) {
	if position, err := strconv.Atoi(text); err == nil {
		if position < 1 || position > len(runDirs) {
			return 0, fmt.Errorf("--baseline %d: want a position between 1 and %d", position, len(runDirs))
		}
		return position - 1, nil
	}

	for index, runDir := range runDirs {
		run, err := manifest.Read(runDir)
		if err != nil {
			return 0, err
		}
		if run.Label == text {
			return index, nil
		}
	}
	return 0, fmt.Errorf("--baseline %q: no run has this label", text)
}

func writeReport(runDirs []string, baseline int, outputDir, tool string) error {
	var runs []results.Run
	for _, runDir := range runDirs {
		run, err := results.Load(runDir)
		if err != nil {
			return err
		}
		runs = append(runs, run)
	}
	data := report.NewPageData(runs, baseline, tool, time.Now())
	return report.Write(outputDir, data)
}
