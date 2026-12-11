package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/fio"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/monitor"
	"github.com/pkgshed/benchmarking-io/internal/units"
)

// percentileList is what fio prints in its own report. diskbench computes
// its percentiles from the json+ histograms, so this only matters to
// readers of fio.json.
const percentileList = "1:5:10:20:30:40:50:60:70:80:90:95:99:99.5:99.9:99.95:99.99"

// fioShutdownGrace is how long fio may take to write its results after
// an interrupt before it is killed.
const fioShutdownGrace = 30 * time.Second

// executeJob runs fio for one job and records how it ended.
func executeJob(ctx context.Context, options Options, runDir string, planned PlannedJob) manifest.Job {
	relativeDir := filepath.Join(manifest.JobsDir, filepath.FromSlash(planned.Job.ID))
	record := manifest.Job{ID: planned.Job.ID, Dir: filepath.ToSlash(relativeDir), StartedAt: time.Now()}
	jobDir := filepath.Join(runDir, relativeDir)

	err := runJobSteps(ctx, options, jobDir, planned)
	record.FinishedAt = time.Now()
	switch {
	case ctx.Err() != nil:
		record.Status, record.Reason = manifest.JobInterrupted, "run interrupted"
	case err != nil:
		record.Status, record.Reason = manifest.JobFailed, err.Error()
	default:
		record.Status = manifest.JobCompleted
	}
	return record
}

// runJobSteps prepares the job directory, runs fio and checks what it
// reported.
func runJobSteps(ctx context.Context, options Options, jobDir string, planned PlannedJob) error {
	if err := prepareJobDir(jobDir, planned, options); err != nil {
		return err
	}
	if err := runFio(ctx, options, jobDir); err != nil {
		return err
	}
	return checkFioOutput(jobDir)
}

// prepareJobDir stores the job file as run and the exact command, so the
// job can be repeated by hand.
func prepareJobDir(jobDir string, planned PlannedJob, options Options) error {
	if err := os.MkdirAll(filepath.Join(jobDir, manifest.LogsDir), 0o755); err != nil {
		return fmt.Errorf("create job directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(jobDir, manifest.JobFile), planned.Job.Source, 0o644); err != nil {
		return fmt.Errorf("write job file: %w", err)
	}

	command := strings.Join(sortedVariables(options.Plan.Variables), " \\\n") + " \\\n" +
		options.FioPath + " " + strings.Join(fioArguments(jobDir, etaMode(options)), " \\\n    ") + "\n"
	if err := os.WriteFile(filepath.Join(jobDir, manifest.CommandFile), []byte(command), 0o644); err != nil {
		return fmt.Errorf("write command file: %w", err)
	}
	return nil
}

// etaMode makes fio draw its live status line only when there is a
// terminal to draw it on.
func etaMode(options Options) string {
	if options.Status == nil {
		return "never"
	}
	return "always"
}

// fioArguments are the reporting options diskbench owns. fio applies
// options given before a job file as defaults for every job in it.
func fioArguments(jobDir, eta string) []string {
	logPrefix := filepath.Join(jobDir, manifest.LogsDir, manifest.LogPrefix)
	return []string{
		"--output-format=json+",
		"--output=" + filepath.Join(jobDir, manifest.OutputFile),
		"--group_reporting",
		"--percentile_list=" + percentileList,
		"--write_bw_log=" + logPrefix,
		"--write_iops_log=" + logPrefix,
		"--write_hist_log=" + logPrefix,
		fmt.Sprintf("--log_avg_msec=%d", manifest.LogIntervalMs),
		fmt.Sprintf("--log_hist_msec=%d", manifest.LogIntervalMs),
		"--eta=" + eta,
		filepath.Join(jobDir, manifest.JobFile),
	}
}

// runFio runs fio with the device monitor alongside. On cancellation fio
// gets SIGINT, which makes it stop its jobs and still write results.
func runFio(ctx context.Context, options Options, jobDir string) error {
	stderrFile, err := os.Create(filepath.Join(jobDir, manifest.StderrFile))
	if err != nil {
		return fmt.Errorf("create fio error log: %w", err)
	}
	defer func() { _ = stderrFile.Close() }()

	var stderrTail tailBuffer
	command := exec.CommandContext(ctx, options.FioPath, fioArguments(jobDir, etaMode(options))...)
	command.Env = append(os.Environ(), sortedVariables(options.Plan.Variables)...)
	command.Stderr = io.MultiWriter(stderrFile, &stderrTail)
	command.Stdout = io.Discard
	if options.Status != nil {
		command.Stdout = options.Status
	}
	// A separate process group keeps the terminal's Ctrl-C away from fio,
	// so diskbench decides how fio stops. Pdeathsig stops fio as well if
	// diskbench itself is killed, so fio never keeps writing unattended.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGINT}
	command.Cancel = func() error { return command.Process.Signal(os.Interrupt) }
	command.WaitDelay = fioShutdownGrace

	stopMonitor, err := startMonitor(options, jobDir)
	if err != nil {
		return err
	}
	runErr := command.Run()
	monitorErr := stopMonitor()

	if options.Status != nil {
		// Clear fio's status line before the next log line. A terminal
		// that cannot take the escape sequence loses nothing.
		_, _ = io.WriteString(options.Status, "\r\033[K")
	}
	// fio exits with an error after an interrupt; the caller records
	// that case as interrupted rather than failed.
	switch {
	case runErr != nil && ctx.Err() == nil:
		return fmt.Errorf("fio: %w: %s", runErr, stderrTail.lastLine())
	case monitorErr != nil:
		return fmt.Errorf("monitor: %w", monitorErr)
	}
	return nil
}

// startMonitor samples the target device into monitor.csv until the
// returned function is called.
func startMonitor(options Options, jobDir string) (func() error, error) {
	config := monitorConfig(options)
	if !config.Enabled() {
		return func() error { return nil }, nil
	}

	file, err := os.Create(filepath.Join(jobDir, manifest.MonitorFile))
	if err != nil {
		return nil, fmt.Errorf("create monitor file: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var waitGroup sync.WaitGroup
	var monitorErr error
	waitGroup.Go(func() {
		monitorErr = monitor.Run(ctx, config, file)
	})

	return func() error {
		cancel()
		waitGroup.Wait()
		return errors.Join(monitorErr, file.Close())
	}, nil
}

func monitorConfig(options Options) monitor.Config {
	device := options.Plan.Target.Device
	if device == nil {
		return monitor.Config{}
	}

	config := monitor.Config{Device: device.Name, Interval: manifest.LogIntervalMs * time.Millisecond}
	for _, disk := range device.Disks {
		if disk.TemperatureSensor != "" {
			config.TemperatureSensors = append(config.TemperatureSensors, disk.TemperatureSensor)
		}
	}
	return config
}

// checkFioOutput fails when fio reported an error for any group, which
// it can do while still exiting with status zero.
func checkFioOutput(jobDir string) error {
	output, err := readFioOutput(jobDir)
	if err != nil {
		return err
	}

	for _, job := range output.Jobs {
		if job.Error != 0 {
			return fmt.Errorf("fio group %s: %w", job.Name, syscall.Errno(job.Error))
		}
	}
	return nil
}

func readFioOutput(jobDir string) (fio.Output, error) {
	data, err := os.ReadFile(filepath.Join(jobDir, manifest.OutputFile))
	if err != nil {
		return fio.Output{}, fmt.Errorf("read fio output: %w", err)
	}
	return fio.ParseOutput(data)
}

// logOutcome logs how a job ended: throughput and p99 latency per group
// and direction, or why it did not complete.
func logOutcome(logger *slog.Logger, record manifest.Job, runDir string) {
	switch record.Status {
	case manifest.JobFailed:
		logger.Error("job failed", "job", record.ID, "reason", record.Reason)
		return
	case manifest.JobInterrupted:
		logger.Warn("job interrupted", "job", record.ID)
		return
	}

	output, err := readFioOutput(filepath.Join(runDir, filepath.FromSlash(record.Dir)))
	if err != nil {
		logger.Warn("job finished without readable results", "job", record.ID, "error", err)
		return
	}
	for _, job := range output.Jobs {
		logger.Info("group finished", groupSummary(record.ID, job)...)
	}
}

// groupSummary lists a group's directions as log key-value pairs, for
// example read="286k IOPS, 1.17 GB/s, p99 1.24 µs".
func groupSummary(jobID string, job fio.JobResult) []any {
	summary := []any{"job", jobID, "group", job.Name}
	directions := []struct {
		name   string
		result fio.DirectionResult
	}{
		{"read", job.Read},
		{"write", job.Write},
		{"trim", job.Trim},
	}
	for _, direction := range directions {
		if direction.result.TotalIOs == 0 {
			continue
		}
		text := units.FormatIOPS(direction.result.IOPS) + ", " + units.FormatBandwidth(direction.result.Bandwidth)
		if histogram, err := direction.result.CompletionLatency.Histogram(); err == nil {
			text += ", p99 " + units.FormatLatency(histogram.Percentile(99))
		}
		summary = append(summary, direction.name, text)
	}
	if histogram, err := job.Sync.Latency.Histogram(); err == nil && job.Sync.Latency.Samples > 0 {
		summary = append(summary, "sync", "p99 "+units.FormatLatency(histogram.Percentile(99)))
	}
	return summary
}

// tailBuffer keeps the end of fio's error output for error messages.
type tailBuffer struct {
	mutex sync.Mutex
	data  []byte
}

const tailLimit = 4096

func (t *tailBuffer) Write(chunk []byte) (int, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.data = append(t.data, chunk...)
	if len(t.data) > tailLimit {
		t.data = t.data[len(t.data)-tailLimit:]
	}
	return len(chunk), nil
}

func (t *tailBuffer) lastLine() string {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	lines := bytes.Split(bytes.TrimSpace(t.data), []byte("\n"))
	return string(lines[len(lines)-1])
}
