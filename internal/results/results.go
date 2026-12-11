// Package results loads a run directory into per-test results: summary
// statistics per reporting group and direction, time series merged over
// the clones of each group, device samples, and their analysis.
package results

import (
	"github.com/pkgshed/benchmarking-io/internal/fio"
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/monitor"
)

// Run is a loaded run directory.
type Run struct {
	Dir      string
	Manifest manifest.Run
	Tests    []Test
	Health   []DiskHealth
}

// Test is the outcome of one job.
type Test struct {
	Job    jobfile.Job
	Status manifest.JobStatus
	Reason string
	// OriginMs is the Unix time in milliseconds at which the first group
	// started measuring. Every time series of the test counts from it.
	OriginMs int64
	Groups   []Group
	Monitor  []MonitorPoint
}

// Group is one fio reporting group of a test.
type Group struct {
	Name   string
	Params Params
	// SweepValue is the value of the swept option for this group, empty
	// for tests without a sweep.
	SweepValue string
	// OffsetS is the group's measurement start relative to the test
	// origin, in seconds.
	OffsetS    float64
	Directions []Direction
	UserCPU    float64
	SystemCPU  float64
}

// Params are the fio options that describe a group's workload.
type Params struct {
	RW        string
	BlockSize string
	IODepth   string
	NumJobs   string
	IOEngine  string
	Direct    string
	RWMixRead string
	Sync      string
}

// Direction holds the results of one I/O direction of a group. The sync
// direction has latency only.
type Direction struct {
	Name           jobfile.Direction
	IOPS           float64
	BandwidthBytes float64
	TotalIOs       int64
	Latency        Latency
	// Timeline is nil when fio logged nothing for the direction.
	Timeline *Timeline
}

// Latency is a completion latency distribution in nanoseconds.
type Latency struct {
	MeanNs    float64
	MinNs     float64
	MaxNs     float64
	StdDevNs  float64
	Samples   int64
	Histogram fio.Histogram
}

// Percentile returns the latency at the given percentage.
func (l Latency) Percentile(percent float64) float64 {
	return l.Histogram.Percentile(percent)
}

// MonitorPoint is a device sample placed on the test's timeline.
type MonitorPoint struct {
	TimeS float64
	monitor.Sample
}

// FindDirection returns the group's results for a direction.
func (g Group) FindDirection(name jobfile.Direction) (Direction, bool) {
	for _, direction := range g.Directions {
		if direction.Name == name {
			return direction, true
		}
	}
	return Direction{}, false
}
