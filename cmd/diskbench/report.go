package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/report"
)

func runReport(arguments []string) error {
	flags := flag.NewFlagSet("report", flag.ContinueOnError)
	output := flags.String("output", "", "report directory (default: RUN_DIR/report for a single run; required for several)")
	baseline := flags.String("baseline", "1", "run the others are compared with: its position in the argument list, counted from 1, or its label")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: diskbench report [--output DIR] [--baseline N|LABEL] RUN_DIR...\n\n")
		fmt.Fprintf(flags.Output(), "Builds index.html, report.json and CSV files from one run, or a\n")
		fmt.Fprintf(flags.Output(), "comparison of up to %d runs.\n\n", report.MaxRuns)
		flags.PrintDefaults()
	}
	if err := flags.Parse(arguments); err != nil {
		return err
	}

	runDirs := flags.Args()
	switch {
	case len(runDirs) == 0:
		flags.Usage()
		return errors.New("want at least one run directory")
	case len(runDirs) > report.MaxRuns:
		return fmt.Errorf("compare at most %d runs, so every run keeps a distinguishable colour", report.MaxRuns)
	case len(runDirs) > 1 && *output == "":
		return errors.New("--output is required when comparing several runs")
	}

	baselineIndex, err := resolveBaseline(*baseline, runDirs)
	if err != nil {
		return err
	}

	outputDir := *output
	if outputDir == "" {
		outputDir = filepath.Join(runDirs[0], manifest.ReportDir)
	}
	if err := writeReport(runDirs, baselineIndex, outputDir); err != nil {
		return err
	}
	fmt.Println(filepath.Join(outputDir, "index.html"))
	return nil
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
