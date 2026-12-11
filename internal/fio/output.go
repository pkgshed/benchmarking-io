// Package fio reads what fio writes: its JSON+ result file, its per-job
// bandwidth and IOPS logs, and its completion latency histogram logs.
package fio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// Output is fio's JSON result for one job file.
type Output struct {
	Version       string            `json:"fio version"`
	TimestampMs   int64             `json:"timestamp_ms"`
	GlobalOptions map[string]string `json:"global options"`
	Jobs          []JobResult       `json:"jobs"`
}

// JobResult is one entry of fio's jobs array. With group_reporting it
// covers a whole reporting group.
type JobResult struct {
	Name    string `json:"jobname"`
	GroupID int    `json:"groupid"`
	Error   int    `json:"error"`
	// StartMs is the Unix time in milliseconds at which measurement
	// started, after ramp_time. fio log timestamps count from here.
	StartMs int64             `json:"job_start"`
	Options map[string]string `json:"job options"`

	Read  DirectionResult `json:"read"`
	Write DirectionResult `json:"write"`
	Trim  DirectionResult `json:"trim"`
	Sync  SyncResult      `json:"sync"`

	UserCPU   float64 `json:"usr_cpu"`
	SystemCPU float64 `json:"sys_cpu"`
}

// DirectionResult holds the statistics of one I/O direction.
type DirectionResult struct {
	IOBytes   int64   `json:"io_bytes"`
	Bandwidth float64 `json:"bw_bytes"`
	IOPS      float64 `json:"iops"`
	RuntimeMs int64   `json:"runtime"`
	TotalIOs  int64   `json:"total_ios"`
	// CompletionLatency is the time from submission to completion.
	CompletionLatency LatencyResult `json:"clat_ns"`
}

// SyncResult holds the latency of fsync and fdatasync calls.
type SyncResult struct {
	Latency LatencyResult `json:"lat_ns"`
}

// LatencyResult is a latency distribution in nanoseconds.
type LatencyResult struct {
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Mean    float64 `json:"mean"`
	StdDev  float64 `json:"stddev"`
	Samples int64   `json:"N"`
	// Percentiles maps percentages such as "99.000000" to the latency
	// fio computed for them.
	Percentiles map[string]float64 `json:"percentile"`
	// Bins maps the representative latency of each non-empty fio
	// histogram bucket, in nanoseconds, to its sample count. Only the
	// json+ output format includes it.
	Bins map[string]int64 `json:"bins"`
}

// ParseOutput decodes fio's JSON output.
//
// fio sometimes writes warnings into the output file ahead of the JSON
// document, so parsing starts at the first line that opens an object.
func ParseOutput(data []byte) (Output, error) {
	start := jsonStart(data)
	if start == -1 {
		return Output{}, fmt.Errorf("decode fio output: no JSON object found")
	}

	var output Output
	if err := json.Unmarshal(data[start:], &output); err != nil {
		return Output{}, fmt.Errorf("decode fio output: %w", err)
	}
	if len(output.Jobs) == 0 {
		return Output{}, fmt.Errorf("decode fio output: no jobs")
	}
	return output, nil
}

func jsonStart(data []byte) int {
	if bytes.HasPrefix(data, []byte("{")) {
		return 0
	}
	index := bytes.Index(data, []byte("\n{"))
	if index == -1 {
		return -1
	}
	return index + 1
}

// Histogram returns the latency histogram as buckets sorted by latency.
// It fails when the output came without bins, that is, without json+.
func (l LatencyResult) Histogram() (Histogram, error) {
	if l.Samples > 0 && len(l.Bins) == 0 {
		return nil, fmt.Errorf("latency histogram missing: run fio with --output-format=json+")
	}

	histogram := make(Histogram, 0, len(l.Bins))
	for key, count := range l.Bins {
		latency, err := strconv.ParseFloat(key, 64)
		if err != nil {
			return nil, fmt.Errorf("parse histogram bucket %q: %w", key, err)
		}
		histogram = append(histogram, Bucket{LatencyNs: latency, Count: uint64(count)})
	}
	histogram.sort()
	return histogram, nil
}
