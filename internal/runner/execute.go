package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pkgshed/diskbench/internal/manifest"
	"github.com/pkgshed/diskbench/internal/sysinfo"
	"github.com/pkgshed/diskbench/internal/target"
)

// Options configure a run.
type Options struct {
	Plan Plan
	// Name is what the viewer calls the run. The run directory is named
	// after it.
	Name string
	// Labels are the free-text labels of the run.
	Labels     map[string]string
	ResultsDir string
	FioPath    string
	// SmartctlPath enables health snapshots when set.
	SmartctlPath string
	// KeepData leaves the data file of a filesystem target in place.
	KeepData bool
	// Tool names the program and version for the manifest.
	Tool string
	// Logger receives progress and outcome of every job.
	Logger *slog.Logger
	// Status receives fio's live status line. Pass a terminal, or nil
	// to keep fio quiet.
	Status io.Writer
}

// Execute runs the plan and returns the run directory. Failed jobs are
// recorded and do not stop the run; cancelling ctx stops the current
// job cleanly and skips the rest. The error is for problems that make
// the run itself impossible, such as an unwritable results directory.
func Execute(ctx context.Context, options Options) (string, error) {
	startedAt := time.Now()
	runDir, err := createRunDir(options.ResultsDir, options.Name, startedAt)
	if err != nil {
		return "", err
	}

	logger := options.Logger
	run := newManifest(ctx, options, startedAt)
	if err := manifest.Write(runDir, run); err != nil {
		return runDir, err
	}
	logger.Info("run started", "dir", runDir, "jobs", countRunnable(options.Plan.Jobs))

	if err := prepareTarget(options.Plan.Target); err != nil {
		return runDir, err
	}

	recorder := healthRecorder{smartctlPath: options.SmartctlPath, runDir: runDir, logger: logger}
	health, healthNotes := recorder.before(ctx, options.Plan.Target)
	run.Health = health
	run.Notes = append(run.Notes, healthNotes...)
	logNotes(logger, run.Notes)

	if err := runJobs(ctx, options, runDir, &run); err != nil {
		return runDir, err
	}

	// Cancellation must not stop the after-snapshot and the cleanup.
	finishing := context.WithoutCancel(ctx)
	run.Health = recorder.after(finishing, run.Health)
	cleanupNotes := cleanUp(options)
	logNotes(logger, cleanupNotes)
	run.Notes = append(run.Notes, cleanupNotes...)

	run.FinishedAt = time.Now()
	run.Status = manifest.RunCompleted
	if ctx.Err() != nil {
		run.Status = manifest.RunInterrupted
	}
	logger.Info("run finished", "status", run.Status, "duration", run.FinishedAt.Sub(startedAt).Round(time.Second))
	return runDir, manifest.Write(runDir, run)
}

// logNotes repeats the remarks recorded in the manifest as warnings.
func logNotes(logger *slog.Logger, notes []string) {
	for _, note := range notes {
		logger.Warn("run note", "note", note)
	}
}

func runJobs(ctx context.Context, options Options, runDir string, run *manifest.Run) error {
	plan := options.Plan
	runnable := countRunnable(plan.Jobs)
	position := 0

	for index, planned := range plan.Jobs {
		record := &run.Jobs[index]
		if !planned.Runs() {
			continue
		}
		if ctx.Err() != nil {
			record.Status, record.Reason = manifest.JobSkipped, "run interrupted"
			continue
		}

		position++
		options.Logger.Info("job started",
			"job", planned.Job.ID,
			"position", fmt.Sprintf("%d/%d", position, runnable),
			"title", planned.Job.Title,
			"expected", planned.describeDuration())

		*record = executeJob(ctx, options, runDir, planned)
		logOutcome(options.Logger, *record, runDir)

		if err := manifest.Write(runDir, *run); err != nil {
			return err
		}
		if position < runnable {
			settle(ctx, options)
		}
	}
	return nil
}

func countRunnable(jobs []PlannedJob) int {
	count := 0
	for _, planned := range jobs {
		if planned.Runs() {
			count++
		}
	}
	return count
}

func settle(ctx context.Context, options Options) {
	pause := options.Plan.Profile.SettleTime
	if pause <= 0 {
		return
	}
	options.Logger.Info("settling", "duration", pause)

	timer := time.NewTimer(pause)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

func newManifest(ctx context.Context, options Options, startedAt time.Time) manifest.Run {
	plan := options.Plan
	run := manifest.Run{
		SchemaVersion: manifest.SchemaVersion,
		Tool:          options.Tool,
		Name:          options.Name,
		Labels:        options.Labels,
		Status:        manifest.RunRunning,
		StartedAt:     startedAt,
		Profile:       profileRecord(plan),
		IOEngine:      plan.IOEngine,
		Target:        plan.Target,
		System:        sysinfo.Collect(ctx, options.FioPath),
		Variables:     plan.Variables,
	}

	for _, planned := range plan.Jobs {
		record := manifest.Job{ID: planned.Job.ID, Status: manifest.JobPending}
		if !planned.Runs() {
			record.Status, record.Reason = manifest.JobSkipped, planned.SkipReason
		}
		run.Jobs = append(run.Jobs, record)
	}

	if plan.Target.Mount != nil && plan.Target.Mount.FSType == "tmpfs" {
		run.Notes = append(run.Notes, "The target is on tmpfs, so results measure memory, not a disk.")
	}
	return run
}

func profileRecord(plan Plan) manifest.Profile {
	runtimes := map[string]string{}
	for class, runtime := range plan.Profile.Runtimes {
		runtimes[string(class)] = runtime.String()
	}
	return manifest.Profile{
		Name:        plan.Profile.Name,
		Description: plan.Profile.Description,
		SizeBytes:   int64(plan.Profile.Size),
		RampTime:    plan.Profile.RampTime.String(),
		SettleTime:  plan.Profile.SettleTime.String(),
		Runtimes:    runtimes,
	}
}

var unsafeNameCharacters = regexp.MustCompile(`[^a-z0-9]+`)

// createRunDir makes results/<UTC time>-<name>, for example
// results/20261211T150301Z-example-nvme-2tb.
func createRunDir(resultsDir, name string, startedAt time.Time) (string, error) {
	slug := strings.Trim(unsafeNameCharacters.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if slug == "" {
		slug = "run"
	}

	// An absolute path keeps the fio commands in command.txt valid from
	// any working directory.
	absoluteResults, err := filepath.Abs(resultsDir)
	if err != nil {
		return "", fmt.Errorf("create results directory: %w", err)
	}
	runDir := filepath.Join(absoluteResults, startedAt.UTC().Format("20060102T150405Z")+"-"+slug)
	if err := os.MkdirAll(absoluteResults, 0o755); err != nil {
		return "", fmt.Errorf("create results directory: %w", err)
	}
	if err := os.Mkdir(runDir, 0o755); err != nil {
		return "", fmt.Errorf("create run directory: %w", err)
	}
	return runDir, nil
}

// prepareTarget creates the directory the metadata jobs work in; fio
// refuses a directory option that does not exist.
func prepareTarget(inspected target.Target) error {
	if inspected.Kind != target.Filesystem {
		return nil
	}
	if err := os.MkdirAll(inspected.MetaDir, 0o755); err != nil {
		return fmt.Errorf("create metadata directory: %w", err)
	}
	return nil
}

// cleanUp removes the data file and metadata directory of a filesystem
// target, so a finished run does not leave gigabytes behind.
func cleanUp(options Options) []string {
	inspected := options.Plan.Target
	if inspected.Kind != target.Filesystem || options.KeepData {
		return nil
	}

	var notes []string
	if err := os.Remove(inspected.DataPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		notes = append(notes, fmt.Sprintf("Could not remove the data file: %v", err))
	}
	if err := os.RemoveAll(inspected.MetaDir); err != nil {
		notes = append(notes, fmt.Sprintf("Could not remove the metadata directory: %v", err))
	}
	return notes
}

// sortedVariables lists variables as NAME=value lines in name order.
func sortedVariables(variables map[string]string) []string {
	lines := make([]string, 0, len(variables))
	for _, name := range slices.Sorted(maps.Keys(variables)) {
		lines = append(lines, name+"="+variables[name])
	}
	return lines
}
