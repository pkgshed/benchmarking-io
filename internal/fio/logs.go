package fio

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// DataDirection is fio's numeric direction field in log files.
type DataDirection int

const (
	DirectionRead  DataDirection = 0
	DirectionWrite DataDirection = 1
	DirectionTrim  DataDirection = 2
)

// Sample is one line of a bandwidth or IOPS log. Bandwidth values are in
// KiB/s, IOPS values in operations per second, both averaged over the
// interval that ends at TimeMs.
type Sample struct {
	// TimeMs counts milliseconds from the job's measurement start.
	TimeMs    int64
	Value     float64
	Direction DataDirection
}

// HistogramSample is one line of a completion latency histogram log: the
// latencies of the I/Os that completed in the interval ending at TimeMs.
type HistogramSample struct {
	TimeMs    int64
	Direction DataDirection
	Histogram Histogram
}

// ParseLog reads a bandwidth or IOPS log written with log_avg_msec.
// Each line holds time, value, direction, block size and optional
// further fields; only the first three are used.
func ParseLog(reader io.Reader) ([]Sample, error) {
	var samples []Sample
	err := eachLine(reader, func(lineNumber int, fields []string) error {
		if len(fields) < 3 {
			return fmt.Errorf("line %d: want at least 3 fields, got %d", lineNumber, len(fields))
		}

		timeMs, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			return fmt.Errorf("line %d: time: %w", lineNumber, err)
		}
		value, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return fmt.Errorf("line %d: value: %w", lineNumber, err)
		}
		direction, err := strconv.Atoi(fields[2])
		if err != nil {
			return fmt.Errorf("line %d: direction: %w", lineNumber, err)
		}

		samples = append(samples, Sample{TimeMs: timeMs, Value: value, Direction: DataDirection(direction)})
		return nil
	})
	return samples, err
}

// ParseHistogramLog reads a log written with write_hist_log. Each line
// holds time, direction, block size and then the bucket counts.
func ParseHistogramLog(reader io.Reader) ([]HistogramSample, error) {
	var samples []HistogramSample
	err := eachLine(reader, func(lineNumber int, fields []string) error {
		sample, err := parseHistogramLine(fields)
		if err != nil {
			return fmt.Errorf("line %d: %w", lineNumber, err)
		}
		samples = append(samples, sample)
		return nil
	})
	return samples, err
}

func parseHistogramLine(fields []string) (HistogramSample, error) {
	const leadingFields = 3
	if len(fields) <= leadingFields {
		return HistogramSample{}, fmt.Errorf("want time, direction, block size and buckets, got %d fields", len(fields))
	}

	timeMs, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return HistogramSample{}, fmt.Errorf("time: %w", err)
	}
	direction, err := strconv.Atoi(fields[1])
	if err != nil {
		return HistogramSample{}, fmt.Errorf("direction: %w", err)
	}

	counts := fields[leadingFields:]
	coarseness, err := coarsenessOf(len(counts))
	if err != nil {
		return HistogramSample{}, err
	}

	var histogram Histogram
	for index, text := range counts {
		count, err := strconv.ParseUint(text, 10, 64)
		if err != nil {
			return HistogramSample{}, fmt.Errorf("bucket %d: %w", index, err)
		}
		if count == 0 {
			continue
		}
		histogram = append(histogram, Bucket{LatencyNs: coarseBucketValue(index, coarseness), Count: count})
	}

	return HistogramSample{TimeMs: timeMs, Direction: DataDirection(direction), Histogram: histogram}, nil
}

// eachLine splits comma-separated log lines into trimmed fields and
// skips blank lines.
func eachLine(reader io.Reader, handle func(lineNumber int, fields []string) error) error {
	scanner := bufio.NewScanner(reader)
	// Histogram lines hold close to two thousand fields.
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)

	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Split(line, ",")
		for index := range fields {
			fields[index] = strings.TrimSpace(fields[index])
		}
		if err := handle(lineNumber, fields); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read log: %w", err)
	}
	return nil
}
