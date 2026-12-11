// Package compare derives each test's headline number and compares runs
// against a baseline run.
//
// A test's job file declares its headline metric, for example read.iops.
// A sweep contributes its best point. A test with several groups and no
// sweep, such as buffered against direct reads, contributes one headline
// per group that has the metric's direction.
//
// Scores are geometric means of per-headline ratios to the baseline,
// oriented so that above 1 is better: throughput ratios are run over
// baseline, latency ratios baseline over run. The geometric mean keeps
// one extreme test from dominating, as in SPEC benchmarks.
package compare

import (
	"math"
	"slices"

	"github.com/pkgshed/benchmarking-io/internal/catalogue"
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/results"
)

// Headline identifies one compared number.
type Headline struct {
	TestID   string
	Title    string
	Category string
	// Group is set when a test has one headline per group.
	Group  string
	Metric jobfile.Metric
}

// Key identifies the headline across runs.
func (h Headline) Key() string {
	return h.TestID + "#" + h.Group
}

// Value is a run's number for a headline.
type Value struct {
	Value float64
	// At is the sweep value at which a sweep reached its best result.
	At string
}

// Entry is one headline with the value of every run.
type Entry struct {
	Headline
	// Values and Ratios have one element per run, nil where the run has
	// no value. Ratios are relative to the baseline, above 1 is better.
	Values []*Value
	Ratios []*float64
}

// CategoryScore is a run's score within one category.
type CategoryScore struct {
	Category string
	Score    float64
	Entries  int
}

// Score summarizes one run against the baseline.
type Score struct {
	Overall    float64
	Entries    int
	Categories []CategoryScore
}

// Comparison is the comparison of all runs.
type Comparison struct {
	Baseline int
	Entries  []Entry
	Scores   []Score
}

// Compare compares runs against runs[baseline].
func Compare(runs []results.Run, baseline int) Comparison {
	entries := collectEntries(runs)
	for index := range entries {
		entries[index].Ratios = ratios(entries[index], baseline)
	}

	comparison := Comparison{Baseline: baseline, Entries: entries}
	for run := range runs {
		comparison.Scores = append(comparison.Scores, scoreOf(entries, run))
	}
	return comparison
}

// Measured pairs a headline with one run's value for it.
type Measured struct {
	Headline
	Value
}

// HeadlinesOf returns the headlines of a completed test with its values.
func HeadlinesOf(test results.Test) []Measured {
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

// collectEntries gathers the headlines of all runs in report order:
// by category, then by first appearance.
func collectEntries(runs []results.Run) []Entry {
	var entries []Entry
	positions := map[string]int{}

	for runIndex, run := range runs {
		for _, test := range run.Tests {
			for _, measured := range HeadlinesOf(test) {
				position, known := positions[measured.Key()]
				if !known {
					position = len(entries)
					positions[measured.Key()] = position
					entries = append(entries, Entry{Headline: measured.Headline, Values: make([]*Value, len(runs))})
				}
				value := measured.Value
				entries[position].Values[runIndex] = &value
			}
		}
	}

	slices.SortStableFunc(entries, func(a, b Entry) int {
		return catalogue.CategoryRank(a.Category) - catalogue.CategoryRank(b.Category)
	})
	return entries
}

func ratios(entry Entry, baseline int) []*float64 {
	result := make([]*float64, len(entry.Values))
	reference := entry.Values[baseline]
	if reference == nil || reference.Value <= 0 {
		return result
	}

	for run, value := range entry.Values {
		if value == nil || value.Value <= 0 {
			continue
		}
		ratio := value.Value / reference.Value
		if !entry.Metric.HigherIsBetter() {
			ratio = reference.Value / value.Value
		}
		result[run] = &ratio
	}
	return result
}

// scoreOf takes geometric means of a run's ratios, overall and per
// category. Preparation jobs are left out: they set up, not measure.
func scoreOf(entries []Entry, run int) Score {
	var overall []float64
	byCategory := map[string][]float64{}
	var categoryOrder []string

	for _, entry := range entries {
		ratio := entry.Ratios[run]
		if ratio == nil || entry.Category == catalogue.Prepare {
			continue
		}
		overall = append(overall, *ratio)
		if _, seen := byCategory[entry.Category]; !seen {
			categoryOrder = append(categoryOrder, entry.Category)
		}
		byCategory[entry.Category] = append(byCategory[entry.Category], *ratio)
	}

	score := Score{Overall: geometricMean(overall), Entries: len(overall)}
	for _, category := range categoryOrder {
		score.Categories = append(score.Categories, CategoryScore{
			Category: category,
			Score:    geometricMean(byCategory[category]),
			Entries:  len(byCategory[category]),
		})
	}
	return score
}

func geometricMean(values []float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	var logSum float64
	for _, value := range values {
		logSum += math.Log(value)
	}
	return math.Exp(logSum / float64(len(values)))
}
