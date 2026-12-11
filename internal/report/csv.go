package report

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/results"
)

// CSV files use decimal megabytes per second and microseconds, the
// units of drive specifications, and one row per observation so they
// load straight into spreadsheets, pandas or R.
const (
	summaryFile     = "summary.csv"
	percentilesFile = "latency-percentiles.csv"
	timeseriesFile  = "timeseries.csv"
	deviceFile      = "device-timeseries.csv"
)

// File is a named file held in memory.
type File struct {
	Name    string
	Content []byte
}

// CSVFiles renders the CSV files of the runs, one row per run and
// observation. Comparisons between runs are downloads of the report
// page, which computes them.
func CSVFiles(reports []RunReport) ([]File, error) {
	tables := []struct {
		name string
		rows func([]RunReport) [][]string
	}{
		{summaryFile, summaryRows},
		{percentilesFile, percentileRows},
		{timeseriesFile, timeseriesRows},
		{deviceFile, deviceRows},
	}

	files := make([]File, 0, len(tables))
	for _, table := range tables {
		var buffer bytes.Buffer
		if err := csv.NewWriter(&buffer).WriteAll(table.rows(reports)); err != nil {
			return nil, fmt.Errorf("render %s: %w", table.name, err)
		}
		files = append(files, File{Name: table.name, Content: buffer.Bytes()})
	}
	return files, nil
}

// WriteCSVFiles writes the CSV files of the runs into directory.
func WriteCSVFiles(directory string, reports []RunReport) error {
	files, err := CSVFiles(reports)
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := os.WriteFile(filepath.Join(directory, file.Name), file.Content, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", file.Name, err)
		}
	}
	return nil
}

func formatNumber(value Float, scale float64, decimals int) string {
	scaled := float64(value) * scale
	if math.IsNaN(scaled) || math.IsInf(scaled, 0) {
		return ""
	}
	return strconv.FormatFloat(scaled, 'f', decimals, 64)
}

// Unit conversions from the model's bytes per second and nanoseconds.
const (
	toMegabytes    = 1e-6
	toMicroseconds = 1e-3
)

// eachDirection visits every direction of every group of every test of
// every run.
func eachDirection(reports []RunReport, visit func(run RunModel, test TestReport, group GroupModel, direction DirectionModel)) {
	for _, report := range reports {
		for _, test := range report.Tests {
			for _, group := range test.Result.Groups {
				for _, direction := range group.Directions {
					visit(report.Run, test, group, direction)
				}
			}
		}
	}
}

func summaryRows(reports []RunReport) [][]string {
	header := []string{
		"run", "test_id", "test_title", "category", "group", "sweep_value", "direction",
		"rw", "bs", "iodepth", "numjobs", "ioengine", "direct", "rwmixread", "sync",
		"iops", "bandwidth_mb_s", "ios",
		"latency_mean_us", "latency_min_us", "latency_max_us", "latency_stddev_us",
	}
	for _, percent := range results.TimelinePercentiles {
		header = append(header, "latency_"+percentileName(percent)+"_us")
	}
	header = append(header, "usr_cpu_pct", "sys_cpu_pct")

	rows := [][]string{header}
	eachDirection(reports, func(run RunModel, test TestReport, group GroupModel, direction DirectionModel) {
		row := []string{
			run.Label, test.ID, test.Title, test.Category, group.Name, group.SweepValue, direction.Name,
			group.Params["rw"], group.Params["bs"], group.Params["iodepth"], group.Params["numjobs"],
			group.Params["ioengine"], group.Params["direct"], group.Params["rwmixread"], group.Params["sync"],
		}
		if direction.Name == string(jobfile.Sync) {
			row = append(row, "", "", strconv.FormatInt(direction.Latency.Samples, 10))
		} else {
			row = append(row,
				formatNumber(direction.IOPS, 1, 1),
				formatNumber(direction.Bandwidth, toMegabytes, 3),
				strconv.FormatInt(direction.IOs, 10))
		}
		latency := direction.Latency
		row = append(row,
			formatNumber(latency.Mean, toMicroseconds, 3),
			formatNumber(latency.Min, toMicroseconds, 3),
			formatNumber(latency.Max, toMicroseconds, 3),
			formatNumber(latency.StdDev, toMicroseconds, 3))
		for _, value := range latency.Percentiles {
			row = append(row, formatNumber(value, toMicroseconds, 3))
		}
		row = append(row, formatNumber(group.UserCPU, 1, 2), formatNumber(group.SystemCPU, 1, 2))
		rows = append(rows, row)
	})
	return rows
}

func percentileRows(reports []RunReport) [][]string {
	rows := [][]string{{"run", "test_id", "group", "direction", "percentile", "latency_us"}}
	eachDirection(reports, func(run RunModel, test TestReport, group GroupModel, direction DirectionModel) {
		for _, point := range direction.Latency.Curve {
			rows = append(rows, []string{
				run.Label, test.ID, group.Name, direction.Name,
				strconv.FormatFloat(float64(point[0]), 'f', -1, 64),
				formatNumber(point[1], toMicroseconds, 3),
			})
		}
	})
	return rows
}

func timeseriesRows(reports []RunReport) [][]string {
	header := []string{"run", "test_id", "group", "direction", "time_s", "iops", "bandwidth_mb_s"}
	for _, percent := range results.TimelinePercentiles {
		header = append(header, "clat_"+percentileName(percent)+"_us")
	}

	rows := [][]string{header}
	eachDirection(reports, func(run RunModel, test TestReport, group GroupModel, direction DirectionModel) {
		timeline := direction.Timeline
		if timeline == nil {
			return
		}
		for index, timeS := range timeline.Time {
			row := []string{
				run.Label, test.ID, group.Name, direction.Name,
				formatNumber(timeS, 1, 3),
				formatNumber(timeline.IOPS[index], 1, 1),
				formatNumber(timeline.Bandwidth[index], toMegabytes, 3),
			}
			for _, series := range timeline.Latency {
				row = append(row, formatNumber(series[index], toMicroseconds, 3))
			}
			rows = append(rows, row)
		}
	})
	return rows
}

func deviceRows(reports []RunReport) [][]string {
	rows := [][]string{{
		"run", "test_id", "time_s", "util_pct", "queue_size", "read_iops", "write_iops",
		"read_mb_s", "write_mb_s", "read_await_ms", "write_await_ms", "temperature_c",
	}}
	for _, report := range reports {
		for _, test := range report.Tests {
			samples := test.Result.Monitor
			if samples == nil {
				continue
			}
			for index, timeS := range samples.Time {
				rows = append(rows, []string{
					report.Run.Label, test.ID,
					formatNumber(timeS, 1, 1),
					formatNumber(samples.Util[index], 1, 1),
					formatNumber(samples.QueueSize[index], 1, 2),
					formatNumber(samples.ReadIOPS[index], 1, 1),
					formatNumber(samples.WriteIOPS[index], 1, 1),
					formatNumber(samples.ReadBandwidth[index], toMegabytes, 3),
					formatNumber(samples.WriteBandwidth[index], toMegabytes, 3),
					formatNumber(samples.ReadAwaitMs[index], 1, 3),
					formatNumber(samples.WriteAwaitMs[index], 1, 3),
					formatNumber(samples.Temperature[index], 1, 1),
				})
			}
		}
	}
	return rows
}

// percentileName turns 99.9 into "p99_9" for column names.
func percentileName(percent float64) string {
	return "p" + strings.ReplaceAll(strconv.FormatFloat(percent, 'f', -1, 64), ".", "_")
}
