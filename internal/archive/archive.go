// Package archive writes run archives: one zip file per run that the
// report page opens from the reader's disk. An archive holds:
//
//	diskbench-archive.json   what the file is, and its schema version
//	run-report.json          the run document the report page reads
//	csv/                     the CSV files of the run
//	raw/                     the run directory: manifest, fio output and logs
//
// The raw run lets a later diskbench rebuild the run document after a
// schema change. Entries are sorted and stamped with the run's start
// time, so the same run always gives the same bytes.
package archive

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/report"
	"github.com/pkgshed/benchmarking-io/internal/results"
)

// Names inside an archive, and the archive file extension.
const (
	ManifestName = "diskbench-archive.json"
	ReportName   = "run-report.json"
	csvDir       = "csv"
	rawDir       = "raw"
	Extension    = ".diskbench.zip"
	// Format identifies diskbench run archives in their manifest.
	Format = "diskbench-run-archive"
)

// Manifest describes an archive. SchemaVersion is the version of the run
// document inside.
type Manifest struct {
	Format        string `json:"format"`
	SchemaVersion int    `json:"schemaVersion"`
	Label         string `json:"label"`
	Tool          string `json:"tool"`
}

// PathFor returns where the archive of a run directory goes by default:
// next to it, named after it.
func PathFor(runDir string) string {
	return filepath.Clean(runDir) + Extension
}

// Write builds the archive of a loaded run at path. tool names the
// diskbench that writes it. It never replaces a file: an existing path
// is an error that wraps fs.ErrExist.
func Write(path string, run results.Run, tool string) (err error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("create archive: %w", err)
	}
	defer func() {
		closeErr := file.Close()
		if err == nil && closeErr != nil {
			err = fmt.Errorf("close archive: %w", closeErr)
		}
		if err != nil {
			// A partial archive would fail later, far from the cause.
			_ = os.Remove(path)
		}
	}()

	writer := &entryWriter{zip: zip.NewWriter(file), modified: run.Manifest.StartedAt.UTC().Truncate(time.Second)}
	if err := writeContent(writer, run, tool); err != nil {
		return err
	}
	if err := writer.zip.Close(); err != nil {
		return fmt.Errorf("finish archive: %w", err)
	}
	return nil
}

func writeContent(writer *entryWriter, run results.Run, tool string) error {
	document := report.NewRunReport(run, tool)
	manifestJSON, err := json.MarshalIndent(Manifest{
		Format:        Format,
		SchemaVersion: report.SchemaVersion,
		Label:         run.Manifest.Label,
		Tool:          tool,
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode archive manifest: %w", err)
	}
	reportJSON, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode run document: %w", err)
	}
	csvFiles, err := report.CSVFiles([]report.RunReport{document})
	if err != nil {
		return err
	}

	// The manifest comes first, so a reader can tell the file apart
	// from other zip files at once.
	if err := writer.bytes(ManifestName, append(manifestJSON, '\n')); err != nil {
		return err
	}
	if err := writer.bytes(ReportName, reportJSON); err != nil {
		return err
	}
	for _, csvFile := range csvFiles {
		if err := writer.bytes(path.Join(csvDir, csvFile.Name), csvFile.Content); err != nil {
			return err
		}
	}
	return writeRawRun(writer, run.Dir)
}

// writeRawRun adds every regular file of the run directory, except the
// report, which the archive already holds in its own form.
func writeRawRun(writer *entryWriter, runDir string) error {
	files, err := rawFiles(runDir)
	if err != nil {
		return err
	}
	for _, name := range files {
		if err := writer.file(path.Join(rawDir, name), filepath.Join(runDir, filepath.FromSlash(name))); err != nil {
			return err
		}
	}
	return nil
}

// rawFiles lists the run directory's regular files, slash-separated and
// sorted.
func rawFiles(runDir string) ([]string, error) {
	var files []string
	err := fs.WalkDir(os.DirFS(runDir), ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir() && name == manifest.ReportDir:
			return fs.SkipDir
		case entry.Type().IsRegular():
			files = append(files, name)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list run directory: %w", err)
	}
	slices.Sort(files)
	return files, nil
}

// entryWriter adds deflated entries that all carry the same time.
type entryWriter struct {
	zip      *zip.Writer
	modified time.Time
}

func (w *entryWriter) create(name string) (io.Writer, error) {
	if !fs.ValidPath(name) {
		return nil, fmt.Errorf("add %s: invalid entry name", name)
	}
	entry, err := w.zip.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: w.modified})
	if err != nil {
		return nil, fmt.Errorf("add %s: %w", name, err)
	}
	return entry, nil
}

func (w *entryWriter) bytes(name string, content []byte) error {
	entry, err := w.create(name)
	if err != nil {
		return err
	}
	if _, err := entry.Write(content); err != nil {
		return fmt.Errorf("add %s: %w", name, err)
	}
	return nil
}

func (w *entryWriter) file(name, source string) error {
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("add %s: %w", name, err)
	}
	defer func() { _ = input.Close() }()

	entry, err := w.create(name)
	if err != nil {
		return err
	}
	if _, err := io.Copy(entry, input); err != nil {
		return fmt.Errorf("add %s: %w", name, err)
	}
	return nil
}
