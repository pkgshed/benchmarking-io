package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkgshed/benchmarking-io/internal/catalogue"
	"github.com/pkgshed/benchmarking-io/suite"
)

// loadSuite reads the suite from directory, or the built-in suite when
// directory is empty.
func loadSuite(directory string) (catalogue.Suite, error) {
	if directory == "" {
		return catalogue.Load(suite.Files)
	}
	return catalogue.Load(os.DirFS(directory))
}

func runList(arguments []string) error {
	flags := flag.NewFlagSet("list", flag.ContinueOnError)
	suiteDir := flags.String("suite", "", "suite directory with jobs/ and profiles/ (default: built-in suite)")
	if err := flags.Parse(arguments); err != nil {
		return err
	}

	loaded, err := loadSuite(*suiteDir)
	if err != nil {
		return err
	}

	fmt.Println("Profiles")
	for _, name := range loaded.SortedProfileNames() {
		chosen := loaded.Profiles[name]
		fmt.Printf("  %-10s %d jobs, working set %s. %s\n", name, len(chosen.Jobs), chosen.Size, chosen.Description)
	}

	fmt.Println("\nJobs")
	for _, id := range loaded.SortedJobIDs() {
		job := loaded.Jobs[id]
		notes := []string{job.Metric.String()}
		if job.Sweep != "" {
			notes = append(notes, "sweeps "+string(job.Sweep))
		}
		if job.Requires != "" {
			notes = append(notes, "needs "+string(job.Requires))
		}
		fmt.Printf("  %-42s %s (%s)\n", id, job.Title, strings.Join(notes, ", "))
	}
	return nil
}

func runExportSuite(arguments []string) error {
	flags := flag.NewFlagSet("export-suite", flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: diskbench export-suite DIR\n\n")
		fmt.Fprintf(flags.Output(), "Copies the built-in jobs/ and profiles/ to DIR. Edit them and pass\n")
		fmt.Fprintf(flags.Output(), "--suite DIR to run, plan or list to use your copy.\n")
	}
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return errors.New("want exactly one directory")
	}
	destination := flags.Arg(0)

	return fs.WalkDir(suite.Files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(destination, filepath.FromSlash(path))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		data, err := fs.ReadFile(suite.Files, path)
		if err != nil {
			return err
		}
		// O_EXCL refuses to overwrite a file the user may have edited.
		file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fmt.Errorf("export %s: %w", path, err)
		}
		if _, err := file.Write(data); err != nil {
			file.Close()
			return fmt.Errorf("export %s: %w", path, err)
		}
		return file.Close()
	})
}
