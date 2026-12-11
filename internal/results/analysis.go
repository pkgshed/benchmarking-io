package results

import (
	"math"
	"slices"

	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
)

// Analysis describes how a throughput series behaves over time: where it
// starts, where it settles, how steady it stays, and whether it falls
// off a cliff, as SSDs do once their SLC write cache is full.
type Analysis struct {
	// Measure is the series analysed: IOPS or Bandwidth.
	Measure jobfile.MetricKind
	Samples int
	// InitialMedian is the median of the first initialWindow intervals.
	InitialMedian float64
	// SteadyMedian, SteadyP1 and SteadyP99 describe the second half of
	// the run, after caches have had time to fill.
	SteadyMedian float64
	SteadyP1     float64
	SteadyP99    float64
	// Consistency is SteadyP1 divided by SteadyMedian: 1 means every
	// interval ran at the median, 0.5 means the slowest 1 % of intervals
	// ran at half of it.
	Consistency float64
	Cliff       *Cliff
}

// Cliff is a lasting drop in throughput.
type Cliff struct {
	// TimeS is when the smoothed throughput first fell below halfway
	// between the initial and the steady level.
	TimeS float64
	// BytesBefore is the data moved before the drop. For a write cliff
	// it estimates the size of the drive's write cache.
	BytesBefore float64
}

const (
	// minimumAnalysisSamples keeps short tests out of the analysis.
	minimumAnalysisSamples = 30
	initialWindow          = 10
	smoothingRadius        = 2
	// cliffRatio is how far the steady level must sit below the initial
	// level to count as a cliff.
	cliffRatio = 0.8
)

// analyse returns nil when the timeline is too short for meaningful
// statistics.
func analyse(timeline *Timeline, measure jobfile.MetricKind) *Analysis {
	values := timeline.IOPS
	if measure == jobfile.Bandwidth {
		values = timeline.BandwidthBytes
	} else {
		measure = jobfile.IOPS
	}
	if len(values) < minimumAnalysisSamples {
		return nil
	}

	steady := values[len(values)/2:]
	analysis := &Analysis{
		Measure:       measure,
		Samples:       len(values),
		InitialMedian: percentile(values[:initialWindow], 50),
		SteadyMedian:  percentile(steady, 50),
		SteadyP1:      percentile(steady, 1),
		SteadyP99:     percentile(steady, 99),
	}
	if analysis.SteadyMedian > 0 {
		analysis.Consistency = analysis.SteadyP1 / analysis.SteadyMedian
	}
	analysis.Cliff = findCliff(timeline, values, analysis.InitialMedian, analysis.SteadyMedian)
	return analysis
}

func findCliff(timeline *Timeline, values []float64, initial, steady float64) *Cliff {
	if initial <= 0 || steady >= cliffRatio*initial {
		return nil
	}

	threshold := (initial + steady) / 2
	smoothed := movingMedian(values, smoothingRadius)
	index := slices.IndexFunc(smoothed, func(value float64) bool { return value < threshold })
	if index == -1 {
		return nil
	}

	intervalSeconds := float64(manifest.LogIntervalMs) / 1000
	var bytesBefore float64
	for _, bandwidth := range timeline.BandwidthBytes[:index] {
		bytesBefore += bandwidth * intervalSeconds
	}
	return &Cliff{TimeS: timeline.TimeS[index], BytesBefore: bytesBefore}
}

// movingMedian smooths single-interval dips and spikes without shifting
// a step in time.
func movingMedian(values []float64, radius int) []float64 {
	smoothed := make([]float64, len(values))
	for index := range values {
		low, high := max(0, index-radius), min(len(values), index+radius+1)
		smoothed[index] = percentile(values[low:high], 50)
	}
	return smoothed
}

// percentile uses the nearest-rank method on a copy of values.
func percentile(values []float64, percent float64) float64 {
	if len(values) == 0 {
		return math.NaN()
	}
	sorted := slices.Clone(values)
	slices.Sort(sorted)

	rank := int(math.Ceil(percent / 100 * float64(len(sorted))))
	return sorted[min(max(rank, 1), len(sorted))-1]
}
