package jobfile

import (
	"fmt"
	"strconv"
	"strings"
)

// Direction names an I/O direction as fio reports it.
type Direction string

const (
	Read  Direction = "read"
	Write Direction = "write"
	Trim  Direction = "trim"
	// Sync is fio's fsync and fdatasync statistic. It has latency but no
	// throughput of its own.
	Sync Direction = "sync"
	// Total sums the throughput of reads, writes and trims.
	Total Direction = "total"
)

// MetricKind says what a headline metric measures.
type MetricKind string

const (
	IOPS      MetricKind = "iops"
	Bandwidth MetricKind = "bandwidth"
	Latency   MetricKind = "latency"
)

// Metric is the headline number of a test, written as
// "<direction>.<measure>" in a job file, for example "read.iops",
// "write.bandwidth" or "sync.p99".
type Metric struct {
	Direction Direction
	Kind      MetricKind
	// Percentile is set for latency metrics, for example 99 or 99.9.
	Percentile float64
}

// ParseMetric parses a metric declaration.
func ParseMetric(text string) (Metric, error) {
	directionText, measure, found := strings.Cut(text, ".")
	if !found {
		return Metric{}, fmt.Errorf("parse metric %q: want <direction>.<measure>, for example read.iops", text)
	}

	direction, err := parseDirection(directionText)
	if err != nil {
		return Metric{}, fmt.Errorf("parse metric %q: %w", text, err)
	}

	metric, err := parseMeasure(measure)
	if err != nil {
		return Metric{}, fmt.Errorf("parse metric %q: %w", text, err)
	}
	metric.Direction = direction

	if direction == Sync && metric.Kind != Latency {
		return Metric{}, fmt.Errorf("parse metric %q: sync has latency only", text)
	}
	if direction == Total && metric.Kind == Latency {
		return Metric{}, fmt.Errorf("parse metric %q: total has throughput only", text)
	}
	return metric, nil
}

func parseDirection(text string) (Direction, error) {
	direction := Direction(text)
	switch direction {
	case Read, Write, Trim, Sync, Total:
		return direction, nil
	}
	return "", fmt.Errorf("unknown direction %q, want read, write, trim, sync or total", text)
}

func parseMeasure(text string) (Metric, error) {
	switch MetricKind(text) {
	case IOPS, Bandwidth:
		return Metric{Kind: MetricKind(text)}, nil
	}

	percentileText, isPercentile := strings.CutPrefix(text, "p")
	if !isPercentile {
		return Metric{}, fmt.Errorf("unknown measure %q, want iops, bandwidth or a percentile such as p99", text)
	}

	percentile, err := strconv.ParseFloat(percentileText, 64)
	if err != nil || percentile <= 0 || percentile >= 100 {
		return Metric{}, fmt.Errorf("invalid percentile %q, want a value between 0 and 100 such as p99.9", text)
	}
	return Metric{Kind: Latency, Percentile: percentile}, nil
}

// String returns the metric in its job file notation.
func (m Metric) String() string {
	if m.Kind == Latency {
		return string(m.Direction) + ".p" + strconv.FormatFloat(m.Percentile, 'f', -1, 64)
	}
	return string(m.Direction) + "." + string(m.Kind)
}

// HigherIsBetter reports whether a larger value of the metric means better
// performance. Throughput is better when higher, latency when lower.
func (m Metric) HigherIsBetter() bool {
	return m.Kind != Latency
}
