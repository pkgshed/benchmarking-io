// Package headline derives the headline numbers of a run: the one
// number per test that its job file declares, for example read.iops.
//
// A sweep contributes its best point. A test with several groups and no
// sweep, such as buffered against direct reads, contributes one headline
// per group that has the metric's direction. The report page compares
// these numbers between runs.
package headline

import (
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/results"
)

// Headline identifies one headline number of a test.
type Headline struct {
	TestID   string
	Title    string
	Category string
	// Group is set when a test has one headline per group.
	Group  string
	Metric jobfile.Metric
}

// Value is a run's number for a headline.
type Value struct {
	Value float64
	// At is the sweep value at which a sweep reached its best result.
	At string
}

// Measured pairs a headline with one run's value for it.
type Measured struct {
	Headline
	Value
}

// Of returns the headlines of a completed test with their values, and
// nothing for a test that did not complete.
func Of(test results.Test) []Measured {
	if test.Status != manifest.JobCompleted || len(test.Groups) == 0 {
		return nil
	}

	base := Headline{TestID: test.Job.ID, Title: test.Job.Title, Category: test.Job.Category, Metric: test.Job.Metric}
	if test.Job.Sweep != jobfile.NoSweep {
		if value, found := bestOfSweep(test); found {
			return []Measured{{base, value}}
		}
		return nil
	}

	var measured []Measured
	for _, group := range test.Groups {
		value, found := MetricValue(group, test.Job.Metric)
		if !found {
			continue
		}
		headline := base
		if len(test.Groups) > 1 {
			headline.Group = group.Name
		}
		measured = append(measured, Measured{headline, Value{Value: value}})
	}
	return measured
}

func bestOfSweep(test results.Test) (Value, bool) {
	var best Value
	found := false
	for _, group := range test.Groups {
		value, present := MetricValue(group, test.Job.Metric)
		if !present {
			continue
		}
		if !found || isBetter(value, best.Value, test.Job.Metric) {
			best, found = Value{Value: value, At: group.SweepValue}, true
		}
	}
	return best, found
}

func isBetter(candidate, current float64, metric jobfile.Metric) bool {
	if metric.HigherIsBetter() {
		return candidate > current
	}
	return candidate < current
}

// MetricValue returns a group's value for a metric: IOPS, bytes per
// second, or latency in nanoseconds.
func MetricValue(group results.Group, metric jobfile.Metric) (float64, bool) {
	if metric.Direction == jobfile.Total {
		return totalThroughput(group, metric.Kind)
	}

	direction, found := group.FindDirection(metric.Direction)
	if !found {
		return 0, false
	}
	switch metric.Kind {
	case jobfile.IOPS:
		return direction.IOPS, true
	case jobfile.Bandwidth:
		return direction.BandwidthBytes, true
	}
	if direction.Latency.Samples == 0 {
		return 0, false
	}
	return direction.Latency.Percentile(metric.Percentile), true
}

func totalThroughput(group results.Group, kind jobfile.MetricKind) (float64, bool) {
	var total float64
	found := false
	for _, direction := range group.Directions {
		if direction.Name == jobfile.Sync {
			continue
		}
		found = true
		if kind == jobfile.Bandwidth {
			total += direction.BandwidthBytes
		} else {
			total += direction.IOPS
		}
	}
	return total, found
}
