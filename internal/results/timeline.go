package results

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/pkgshed/benchmarking-io/internal/fio"
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
)

// TimelinePercentiles are the completion latency percentiles tracked per
// interval.
var TimelinePercentiles = []float64{50, 90, 95, 99, 99.9, 99.99}

// Timeline is a direction's activity per logging interval, summed over
// the clones of its group.
type Timeline struct {
	// TimeS are the interval ends in seconds from the test origin.
	TimeS          []float64
	IOPS           []float64
	BandwidthBytes []float64
	// Latency holds one series per entry of TimelinePercentiles, in
	// nanoseconds. An interval without a histogram line is NaN; fio does
	// not log the final, partial interval.
	Latency  [][]float64
	Analysis *Analysis
}

// intervalSeries accumulates one direction's samples per interval.
type intervalSeries struct {
	iops       map[int64]float64
	bandwidth  map[int64]float64
	histograms map[int64][]fio.Histogram
}

func newIntervalSeries() *intervalSeries {
	return &intervalSeries{
		iops:       map[int64]float64{},
		bandwidth:  map[int64]float64{},
		histograms: map[int64][]fio.Histogram{},
	}
}

var logDirections = map[fio.DataDirection]jobfile.Direction{
	fio.DirectionRead:  jobfile.Read,
	fio.DirectionWrite: jobfile.Write,
	fio.DirectionTrim:  jobfile.Trim,
}

// loadTimelines reads the logs of a group's clones and merges them per
// direction.
func loadTimelines(logsDir string, group jobfile.Group, offsetS float64) (map[jobfile.Direction]*Timeline, error) {
	series := map[jobfile.Direction]*intervalSeries{}
	seriesOf := func(direction fio.DataDirection) *intervalSeries {
		name, known := logDirections[direction]
		if !known {
			return nil
		}
		if series[name] == nil {
			series[name] = newIntervalSeries()
		}
		return series[name]
	}

	for clone := group.FirstLog; clone < group.FirstLog+group.Clones; clone++ {
		if err := addCloneLogs(logsDir, clone, seriesOf); err != nil {
			return nil, err
		}
	}

	timelines := map[jobfile.Direction]*Timeline{}
	for name, accumulated := range series {
		timelines[name] = accumulated.timeline(offsetS)
	}
	return timelines, nil
}

func addCloneLogs(logsDir string, clone int, seriesOf func(fio.DataDirection) *intervalSeries) error {
	prefix := filepath.Join(logsDir, manifest.LogPrefix)

	bandwidth, err := readLog(fmt.Sprintf("%s_bw.%d.log", prefix, clone))
	if err != nil {
		return err
	}
	for _, sample := range bandwidth {
		if accumulated := seriesOf(sample.Direction); accumulated != nil {
			// fio logs bandwidth in KiB/s.
			accumulated.bandwidth[interval(sample.TimeMs)] += sample.Value * 1024
		}
	}

	iops, err := readLog(fmt.Sprintf("%s_iops.%d.log", prefix, clone))
	if err != nil {
		return err
	}
	for _, sample := range iops {
		if accumulated := seriesOf(sample.Direction); accumulated != nil {
			accumulated.iops[interval(sample.TimeMs)] += sample.Value
		}
	}

	histograms, err := readHistogramLog(fmt.Sprintf("%s_clat_hist.%d.log", prefix, clone))
	if err != nil {
		return err
	}
	for _, sample := range histograms {
		if accumulated := seriesOf(sample.Direction); accumulated != nil {
			key := interval(sample.TimeMs)
			accumulated.histograms[key] = append(accumulated.histograms[key], sample.Histogram)
		}
	}
	return nil
}

// interval maps a log timestamp to the number of the interval it ends.
// fio writes averaged samples a few milliseconds after each boundary.
func interval(timeMs int64) int64 {
	return int64(math.Round(float64(timeMs) / manifest.LogIntervalMs))
}

func (s *intervalSeries) timeline(offsetS float64) *Timeline {
	keys := map[int64]bool{}
	for key := range s.iops {
		keys[key] = true
	}
	for key := range s.bandwidth {
		keys[key] = true
	}
	for key := range s.histograms {
		keys[key] = true
	}
	ordered := make([]int64, 0, len(keys))
	for key := range keys {
		ordered = append(ordered, key)
	}
	slices.Sort(ordered)

	timeline := &Timeline{Latency: make([][]float64, len(TimelinePercentiles))}
	for _, key := range ordered {
		timeline.TimeS = append(timeline.TimeS, offsetS+float64(key)*manifest.LogIntervalMs/1000)
		timeline.IOPS = append(timeline.IOPS, s.iops[key])
		timeline.BandwidthBytes = append(timeline.BandwidthBytes, s.bandwidth[key])

		merged := fio.Merge(s.histograms[key]...)
		for index, percent := range TimelinePercentiles {
			value := math.NaN()
			if merged.Total() > 0 {
				value = merged.Percentile(percent)
			}
			timeline.Latency[index] = append(timeline.Latency[index], value)
		}
	}
	return timeline
}

// readLog parses a log file. A missing or empty file yields no samples:
// fio skips logs of clones that never ran.
func readLog(path string) ([]fio.Sample, error) {
	file, err := os.Open(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("open log: %w", err)
	}
	defer func() { _ = file.Close() }()

	samples, err := fio.ParseLog(file)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	return samples, nil
}

func readHistogramLog(path string) ([]fio.HistogramSample, error) {
	file, err := os.Open(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("open histogram log: %w", err)
	}
	defer func() { _ = file.Close() }()

	samples, err := fio.ParseHistogramLog(file)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	return samples, nil
}
