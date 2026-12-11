package report

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkgshed/benchmarking-io/internal/jobfile"
)

// CSV files use decimal megabytes per second and microseconds, the
// units of drive specifications, and one row per observation so they
// load straight into spreadsheets, pandas or R.
const (
	summaryFile     = "summary.csv"
	percentilesFile = "latency-percentiles.csv"
	timeseriesFile  = "timeseries.csv"
	deviceFile      = "device-timeseries.csv"
	comparisonFile  = "comparison.csv"
	scoresFile      = "scores.csv"
)

func writeCSVFiles(directory string, model Model) error {
	writers := []struct {
		name  string
		write func(Model) [][]string
	}{
		{summaryFile, summaryRows},
		{percentilesFile, percentileRows},
		{timeseriesFile, timeseriesRows},
		{deviceFile, deviceRows},
		{comparisonFile, comparisonRows},
		{scoresFile, scoreRows},
	}
	for _, writer := range writers {
		if err := writeCSV(filepath.Join(directory, writer.name), writer.write(model)); err != nil {
			return err
		}
	}
	return nil
}

func writeCSV(path string, rows [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", filepath.Base(path), err)
	}

	if err := csv.NewWriter(file).WriteAll(rows); err != nil {
		// The write error is the one to report.
		_ = file.Close()
		return fmt.Errorf("write %s: %w", filepath.Base(path), err)
	}
	return file.Close()
}

func formatNumber(value Number, scale float64, decimals int) string {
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

// eachDirection visits every direction of every group of every run.
func eachDirection(model Model, visit func(run RunModel, test TestModel, group GroupModel, direction DirectionModel)) {
	for _, test := range model.Tests {
		for runIndex, result := range test.Results {
			if result == nil {
				continue
			}
			for _, group := range result.Groups {
				for _, direction := range group.Directions {
					visit(model.Runs[runIndex], test, group, direction)
				}
			}
		}
	}
}

func summaryRows(model Model) [][]string {
	header := []string{
		"run", "test_id", "test_title", "category", "group", "sweep_value", "direction",
		"rw", "bs", "iodepth", "numjobs", "ioengine", "direct", "rwmixread", "sync",
		"iops", "bandwidth_mb_s", "ios",
		"latency_mean_us", "latency_min_us", "latency_max_us", "latency_stddev_us",
	}
	for _, percent := range model.Percentiles {
		header = append(header, "latency_"+percentileName(percent)+"_us")
	}
	header = append(header, "usr_cpu_pct", "sys_cpu_pct")

	rows := [][]string{header}
	eachDirection(model, func(run RunModel, test TestModel, group GroupModel, direction DirectionModel) {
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

func percentileRows(model Model) [][]string {
	rows := [][]string{{"run", "test_id", "group", "direction", "percentile", "latency_us"}}
	eachDirection(model, func(run RunModel, test TestModel, group GroupModel, direction DirectionModel) {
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

func timeseriesRows(model Model) [][]string {
	header := []string{"run", "test_id", "group", "direction", "time_s", "iops", "bandwidth_mb_s"}
	for _, percent := range model.Percentiles {
		header = append(header, "clat_"+percentileName(percent)+"_us")
	}

	rows := [][]string{header}
	eachDirection(model, func(run RunModel, test TestModel, group GroupModel, direction DirectionModel) {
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

func deviceRows(model Model) [][]string {
	rows := [][]string{{
		"run", "test_id", "time_s", "util_pct", "queue_size", "read_iops", "write_iops",
		"read_mb_s", "write_mb_s", "read_await_ms", "write_await_ms", "temperature_c",
	}}
	for _, test := range model.Tests {
		for runIndex, result := range test.Results {
			if result == nil || result.Monitor == nil {
				continue
			}
			samples := result.Monitor
			for index, timeS := range samples.Time {
				rows = append(rows, []string{
					model.Runs[runIndex].Label, test.ID,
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

// comparisonRows lists every headline with one value and one ratio
// column per run. Values are IOPS, MB/s or microseconds by metric.
func comparisonRows(model Model) [][]string {
	header := []string{"test_id", "title", "category", "group", "metric", "unit"}
	for _, run := range model.Runs {
		header = append(header, run.Label, run.Label+" vs baseline")
	}

	rows := [][]string{header}
	for _, entry := range model.Comparison.Entries {
		unit, scale, decimals := metricUnit(entry.MetricKind)
		row := []string{entry.TestID, entry.Title, entry.Category, entry.Group, entry.Metric, unit}
		for index := range model.Runs {
			value, ratio := "", ""
			if entry.Values[index] != nil {
				value = formatNumber(entry.Values[index].Value, scale, decimals)
			}
			if entry.Ratios[index] != nil {
				ratio = formatNumber(*entry.Ratios[index], 1, 4)
			}
			row = append(row, value, ratio)
		}
		rows = append(rows, row)
	}
	return rows
}

func metricUnit(kind string) (string, float64, int) {
	switch jobfile.MetricKind(kind) {
	case jobfile.Bandwidth:
		return "MB/s", toMegabytes, 3
	case jobfile.Latency:
		return "us", toMicroseconds, 3
	}
	return "IOPS", 1, 1
}

func scoreRows(model Model) [][]string {
	rows := [][]string{{"run", "category", "score_vs_baseline", "entries"}}
	for runIndex, score := range model.Comparison.Scores {
		label := model.Runs[runIndex].Label
		rows = append(rows, []string{label, "overall", formatNumber(score.Overall, 1, 4), strconv.Itoa(score.Entries)})
		for _, category := range score.Categories {
			rows = append(rows, []string{label, category.Category, formatNumber(category.Score, 1, 4), strconv.Itoa(category.Entries)})
		}
	}
	return rows
}

// percentileName turns 99.9 into "p99_9" for column names.
func percentileName(percent float64) string {
	return "p" + strings.ReplaceAll(strconv.FormatFloat(percent, 'f', -1, 64), ".", "_")
}
