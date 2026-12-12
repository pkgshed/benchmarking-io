// Package manifest defines run.json, the record of one benchmark run.
// The runner writes it after every job; the report reads it together
// with the raw fio output kept next to it.
//
// A run directory looks like this:
//
//	run.json
//	smart/<disk>.before.json, smart/<disk>.after.json
//	jobs/<category>/<name>/job.fio        the job file as run
//	jobs/<category>/<name>/command.txt    the fio command and variables
//	jobs/<category>/<name>/fio.json       fio's json+ output
//	jobs/<category>/<name>/fio.stderr     fio's error output
//	jobs/<category>/<name>/monitor.csv    device samples
//	jobs/<category>/<name>/logs/          per-job bandwidth, IOPS and histogram logs
package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/pkgshed/diskbench/internal/sysinfo"
	"github.com/pkgshed/diskbench/internal/target"
)

// SchemaVersion changes when run.json changes incompatibly. Version 2
// renamed the label of a run to its name and added the labels.
const SchemaVersion = 2

// labelSchemaVersion is the version that diskbench 0.1.0 wrote. It kept
// the name of a run in the label field and had no labels.
const labelSchemaVersion = 1

// File names inside a run directory.
const (
	FileName    = "run.json"
	JobsDir     = "jobs"
	SmartDir    = "smart"
	JobFile     = "job.fio"
	CommandFile = "command.txt"
	OutputFile  = "fio.json"
	StderrFile  = "fio.stderr"
	MonitorFile = "monitor.csv"
	LogsDir     = "logs"
	LogPrefix   = "fio"
	// ReportDir is the report directory that diskbench 0.1.0 wrote into a
	// run directory. Later versions write none. Archives leave it out.
	ReportDir       = "report"
	temporarySuffix = ".tmp"
)

// LogIntervalMs is the averaging interval of the bandwidth, IOPS and
// histogram logs. The report's time series have this resolution.
const LogIntervalMs = 1000

// RunStatus is the state of a whole run.
type RunStatus string

const (
	RunRunning     RunStatus = "running"
	RunCompleted   RunStatus = "completed"
	RunInterrupted RunStatus = "interrupted"
)

// JobStatus is the state of one job.
type JobStatus string

const (
	JobPending     JobStatus = "pending"
	JobCompleted   JobStatus = "completed"
	JobFailed      JobStatus = "failed"
	JobSkipped     JobStatus = "skipped"
	JobInterrupted JobStatus = "interrupted"
)

// Run is the content of run.json.
type Run struct {
	SchemaVersion int    `json:"schema_version"`
	Tool          string `json:"tool"`
	// Name is what the viewer calls the run. The run directory and the
	// archive are named after it.
	Name string `json:"name"`
	// Labels are the free-text labels that the user gave the run.
	// diskbench sets none itself.
	Labels     map[string]string `json:"labels,omitempty"`
	Status     RunStatus         `json:"status"`
	StartedAt  time.Time         `json:"started_at"`
	FinishedAt time.Time         `json:"finished_at,omitzero"`
	Profile    Profile           `json:"profile"`
	IOEngine   string            `json:"ioengine"`
	Target     target.Target     `json:"target"`
	System     sysinfo.System    `json:"system"`
	Variables  map[string]string `json:"variables"`
	Jobs       []Job             `json:"jobs"`
	Health     []Health          `json:"health,omitempty"`
	Notes      []string          `json:"notes,omitempty"`
}

// Profile records the profile settings a run used, overrides included.
type Profile struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	SizeBytes   int64             `json:"size_bytes"`
	RampTime    string            `json:"ramp_time"`
	SettleTime  string            `json:"settle_time"`
	Runtimes    map[string]string `json:"runtimes"`
}

// Job records one job of the run.
type Job struct {
	ID         string    `json:"id"`
	Dir        string    `json:"dir,omitempty"`
	Status     JobStatus `json:"status"`
	Reason     string    `json:"reason,omitempty"`
	StartedAt  time.Time `json:"started_at,omitzero"`
	FinishedAt time.Time `json:"finished_at,omitzero"`
}

// Health points to the smartctl snapshots of one disk.
type Health struct {
	Disk   string `json:"disk"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
	Error  string `json:"error,omitempty"`
}

// Write stores the manifest atomically, so an interrupted write never
// leaves a truncated run.json behind.
func Write(runDir string, run Run) error {
	data, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}

	finalPath := filepath.Join(runDir, FileName)
	temporaryPath := finalPath + temporarySuffix
	if err := os.WriteFile(temporaryPath, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	if err := os.Rename(temporaryPath, finalPath); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	return nil
}

// Read loads run.json from a run directory.
func Read(runDir string) (Run, error) {
	data, err := os.ReadFile(filepath.Join(runDir, FileName))
	if err != nil {
		return Run{}, fmt.Errorf("read manifest: %w", err)
	}

	var run Run
	if err := json.Unmarshal(data, &run); err != nil {
		return Run{}, fmt.Errorf("decode manifest %s: %w", runDir, err)
	}
	switch run.SchemaVersion {
	case SchemaVersion:
		return run, nil
	case labelSchemaVersion:
		return upgradeLabel(run, data, runDir)
	default:
		return Run{}, fmt.Errorf("decode manifest %s: schema version %d, want %d", runDir, run.SchemaVersion, SchemaVersion)
	}
}

// upgradeLabel reads the name of a run from the label field, where
// diskbench 0.1.0 kept it.
func upgradeLabel(run Run, data []byte, runDir string) (Run, error) {
	var old struct {
		Label string `json:"label"`
	}
	if err := json.Unmarshal(data, &old); err != nil {
		return Run{}, fmt.Errorf("decode manifest %s: %w", runDir, err)
	}
	run.Name = old.Label
	run.SchemaVersion = SchemaVersion
	return run, nil
}
