package results

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkgshed/benchmarking-io/internal/fio"
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/monitor"
	"github.com/pkgshed/benchmarking-io/internal/smart"
)

// Load reads a run directory. A job whose files cannot be read becomes a
// failed test with the reason, so one damaged job does not hide the rest.
func Load(runDir string) (Run, error) {
	run, err := manifest.Read(runDir)
	if err != nil {
		return Run{}, err
	}

	loaded := Run{Dir: runDir, Manifest: run, Health: loadHealth(runDir, run.Health)}
	for _, record := range run.Jobs {
		loaded.Tests = append(loaded.Tests, loadTest(runDir, run.Variables, record))
	}
	return loaded, nil
}

func loadTest(runDir string, variables map[string]string, record manifest.Job) Test {
	test := Test{Job: jobfile.Job{ID: record.ID}, Status: record.Status, Reason: record.Reason}
	if record.Dir == "" {
		return test
	}

	jobDir := filepath.Join(runDir, filepath.FromSlash(record.Dir))
	err := test.load(jobDir, variables)

	// A failed or interrupted job may lack some files; it keeps the
	// reason the runner recorded, and whatever did load.
	unfinished := record.Status == manifest.JobInterrupted || record.Status == manifest.JobFailed
	if err != nil && !unfinished {
		test.Status = manifest.JobFailed
		test.Reason = "load results: " + err.Error()
	}
	return test
}

func (t *Test) load(jobDir string, variables map[string]string) error {
	source, err := os.ReadFile(filepath.Join(jobDir, manifest.JobFile))
	if err != nil {
		return err
	}
	job, err := jobfile.Parse(t.Job.ID, source)
	if err != nil {
		return err
	}
	t.Job = job

	layout, err := job.Layout(variables)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(filepath.Join(jobDir, manifest.OutputFile))
	if err != nil {
		return err
	}
	output, err := fio.ParseOutput(data)
	if err != nil {
		return err
	}
	if len(output.Jobs) != len(layout.Groups) {
		return fmt.Errorf("fio reported %d groups, the job file has %d; was group_reporting set?",
			len(output.Jobs), len(layout.Groups))
	}

	t.OriginMs = originOf(output.Jobs)
	for index, result := range output.Jobs {
		group, err := loadGroup(jobDir, job, layout.Groups[index], result, output.GlobalOptions, t.OriginMs)
		if err != nil {
			return fmt.Errorf("group %s: %w", result.Name, err)
		}
		t.Groups = append(t.Groups, group)
	}

	t.Monitor, err = loadMonitor(filepath.Join(jobDir, manifest.MonitorFile), t.OriginMs)
	return err
}

// originOf returns the earliest measurement start among groups that ran.
func originOf(jobs []fio.JobResult) int64 {
	var origin int64
	for _, job := range jobs {
		if job.StartMs > 0 && (origin == 0 || job.StartMs < origin) {
			origin = job.StartMs
		}
	}
	return origin
}

func loadGroup(jobDir string, job jobfile.Job, layoutGroup jobfile.Group, result fio.JobResult, globals map[string]string, originMs int64) (Group, error) {
	params := paramsOf(globals, result.Options)
	group := Group{
		Name:      result.Name,
		Params:    params,
		UserCPU:   result.UserCPU,
		SystemCPU: result.SystemCPU,
	}
	if job.Sweep != jobfile.NoSweep {
		group.SweepValue = params.value(string(job.Sweep))
	}
	if result.StartMs > 0 {
		group.OffsetS = float64(result.StartMs-originMs) / 1000
	}

	timelines, err := loadTimelines(filepath.Join(jobDir, manifest.LogsDir), layoutGroup, group.OffsetS)
	if err != nil {
		return Group{}, err
	}

	measure := job.Metric.Kind
	directions := []struct {
		name   jobfile.Direction
		result fio.DirectionResult
	}{
		{jobfile.Read, result.Read},
		{jobfile.Write, result.Write},
		{jobfile.Trim, result.Trim},
	}
	for _, entry := range directions {
		if entry.result.TotalIOs == 0 {
			continue
		}
		direction, err := directionOf(entry.name, entry.result)
		if err != nil {
			return Group{}, err
		}
		if timeline := timelines[entry.name]; timeline != nil && len(timeline.TimeS) > 0 {
			timeline.Analysis = analyse(timeline, measure)
			direction.Timeline = timeline
		}
		group.Directions = append(group.Directions, direction)
	}

	if result.Sync.Latency.Samples > 0 {
		latency, err := latencyOf(result.Sync.Latency)
		if err != nil {
			return Group{}, fmt.Errorf("sync: %w", err)
		}
		group.Directions = append(group.Directions, Direction{Name: jobfile.Sync, Latency: latency})
	}
	return group, nil
}

func directionOf(name jobfile.Direction, result fio.DirectionResult) (Direction, error) {
	latency, err := latencyOf(result.CompletionLatency)
	if err != nil {
		return Direction{}, fmt.Errorf("%s: %w", name, err)
	}
	return Direction{
		Name:           name,
		IOPS:           result.IOPS,
		BandwidthBytes: result.Bandwidth,
		TotalIOs:       result.TotalIOs,
		Latency:        latency,
	}, nil
}

func latencyOf(result fio.LatencyResult) (Latency, error) {
	histogram, err := result.Histogram()
	if err != nil {
		return Latency{}, err
	}
	return Latency{
		MeanNs:    result.Mean,
		MinNs:     result.Min,
		MaxNs:     result.Max,
		StdDevNs:  result.StdDev,
		Samples:   result.Samples,
		Histogram: histogram,
	}, nil
}

// paramDefaults are fio's documented defaults for options a job file may
// leave out.
var paramDefaults = map[string]string{"bs": "4k", "iodepth": "1", "numjobs": "1", "direct": "0"}

func paramsOf(globals, options map[string]string) Params {
	value := func(key string) string {
		if text, present := options[key]; present {
			return text
		}
		if text, present := globals[key]; present {
			return text
		}
		return paramDefaults[key]
	}

	return Params{
		RW:        value("rw"),
		BlockSize: value("bs"),
		IODepth:   value("iodepth"),
		NumJobs:   value("numjobs"),
		IOEngine:  value("ioengine"),
		Direct:    value("direct"),
		RWMixRead: value("rwmixread"),
		Sync:      syncDescription(value("fsync"), value("fdatasync"), value("sync")),
	}
}

// syncDescription condenses fio's three durability options.
func syncDescription(fsync, fdatasync, syncMode string) string {
	var parts []string
	if fsync != "" && fsync != "0" {
		parts = append(parts, "fsync every "+fsync)
	}
	if fdatasync != "" && fdatasync != "0" {
		parts = append(parts, "fdatasync every "+fdatasync)
	}
	if syncMode != "" && syncMode != "0" && syncMode != "none" {
		parts = append(parts, "O_"+strings.ToUpper(syncMode))
	}
	return strings.Join(parts, ", ")
}

func (p Params) value(key string) string {
	switch key {
	case "bs":
		return p.BlockSize
	case "iodepth":
		return p.IODepth
	case "numjobs":
		return p.NumJobs
	}
	return ""
}

func loadMonitor(path string, originMs int64) ([]MonitorPoint, error) {
	file, err := os.Open(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// A target without a local block device has no samples.
		return nil, nil
	case err != nil:
		return nil, err
	}
	defer func() { _ = file.Close() }()

	samples, err := monitor.ReadCSV(file)
	if err != nil {
		return nil, err
	}

	var points []MonitorPoint
	for _, sample := range samples {
		timeS := float64(sample.UnixMs-originMs) / 1000
		// Samples before the origin cover file layout and ramp-up.
		if timeS < 0 {
			continue
		}
		points = append(points, MonitorPoint{TimeS: math.Round(timeS*10) / 10, Sample: sample})
	}
	return points, nil
}

// DiskHealth compares a disk's smartctl snapshots from before and after
// the run.
type DiskHealth struct {
	Disk     string
	Model    string
	Firmware string
	Changes  []smart.Change
	Error    string
}

func loadHealth(runDir string, records []manifest.Health) []DiskHealth {
	var health []DiskHealth
	for _, record := range records {
		entry := DiskHealth{Disk: record.Disk, Error: record.Error}
		if record.Before != "" && record.After != "" {
			before, beforeErr := readSnapshot(runDir, record.Before)
			after, afterErr := readSnapshot(runDir, record.After)
			if err := errors.Join(beforeErr, afterErr); err != nil {
				entry.Error = err.Error()
			} else {
				entry.Model, entry.Firmware = after.Model, after.Firmware
				entry.Changes = smart.Compare(before, after)
			}
		}
		health = append(health, entry)
	}
	return health
}

func readSnapshot(runDir, relativePath string) (smart.Snapshot, error) {
	data, err := os.ReadFile(filepath.Join(runDir, filepath.FromSlash(relativePath)))
	if err != nil {
		return smart.Snapshot{}, err
	}
	return smart.Parse(data)
}
