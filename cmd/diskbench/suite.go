package main

import (
	"fmt"
	"io"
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

// ListCmd shows the profiles and jobs of a suite.
type ListCmd struct {
	Suite string `type:"existingdir" placeholder:"DIR" help:"Suite directory with jobs/ and profiles/; the built-in suite when unset."`
}

// Run prints the listing.
func (c *ListCmd) Run(env *environment) error {
	loaded, err := loadSuite(c.Suite)
	if err != nil {
		return err
	}
	_, err = io.WriteString(env.stdout, describeSuite(loaded))
	return err
}

func describeSuite(loaded catalogue.Suite) string {
	var builder strings.Builder
	builder.WriteString("Profiles\n")
	for _, name := range loaded.SortedProfileNames() {
		chosen := loaded.Profiles[name]
		fmt.Fprintf(&builder, "  %-10s %d jobs, working set %s. %s\n", name, len(chosen.Jobs), chosen.Size, chosen.Description)
	}

	builder.WriteString("\nJobs\n")
	for _, id := range loaded.SortedJobIDs() {
		job := loaded.Jobs[id]
		notes := []string{job.Metric.String()}
		if job.Sweep != "" {
			notes = append(notes, "sweeps "+string(job.Sweep))
		}
		if job.Requires != "" {
			notes = append(notes, "needs "+string(job.Requires))
		}
		fmt.Fprintf(&builder, "  %-42s %s (%s)\n", id, job.Title, strings.Join(notes, ", "))
	}
	return builder.String()
}

// ExportSuiteCmd copies the built-in suite for customization.
type ExportSuiteCmd struct {
	Directory string `arg:"" type:"path" help:"Directory that receives jobs/ and profiles/. Existing files are never overwritten."`
}

// Run writes the files.
func (c *ExportSuiteCmd) Run(env *environment) error {
	if err := exportSuite(suite.Files, c.Directory); err != nil {
		return err
	}
	env.logger.Info("suite exported", "dir", c.Directory)
	return nil
}

func exportSuite(files fs.FS, destination string) error {
	return fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(destination, filepath.FromSlash(path))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		return writeNewFile(target, data)
	})
}

// writeNewFile refuses to overwrite a file the user may have edited.
func writeNewFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("export %s: %w", path, err)
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return fmt.Errorf("export %s: %w", path, err)
	}
	return file.Close()
}
