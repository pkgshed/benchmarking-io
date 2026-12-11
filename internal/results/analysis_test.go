package results

import (
	"math"
	"testing"

	"github.com/pkgshed/benchmarking-io/internal/jobfile"
)

// stepTimeline builds one sample per second: fast for the first
// fastSeconds, slow afterwards, like an SSD whose SLC cache fills up.
func stepTimeline(seconds, fastSeconds int, fast, slow float64) *Timeline {
	timeline := &Timeline{}
	for second := 1; second <= seconds; second++ {
		value := slow
		if second <= fastSeconds {
			value = fast
		}
		timeline.TimeS = append(timeline.TimeS, float64(second))
		timeline.BandwidthBytes = append(timeline.BandwidthBytes, value)
		timeline.IOPS = append(timeline.IOPS, value/1e6)
	}
	return timeline
}

func TestAnalyseFindsCacheCliff(t *testing.T) {
	timeline := stepTimeline(120, 40, 3e9, 1e9)

	analysis := analyse(timeline, jobfile.Bandwidth)
	if analysis == nil {
		t.Fatal("analyse returned nil for 120 samples")
	}
	if analysis.InitialMedian != 3e9 || analysis.SteadyMedian != 1e9 {
		t.Errorf("initial and steady = %v, %v; want 3e9, 1e9", analysis.InitialMedian, analysis.SteadyMedian)
	}
	if analysis.Cliff == nil {
		t.Fatal("no cliff found")
	}
	if analysis.Cliff.TimeS != 41 {
		t.Errorf("cliff at %v s, want 41 s", analysis.Cliff.TimeS)
	}
	if want := 40 * 3e9; analysis.Cliff.BytesBefore != want {
		t.Errorf("bytes before cliff = %v, want %v", analysis.Cliff.BytesBefore, want)
	}
	if analysis.Consistency != 1 {
		t.Errorf("consistency of a flat steady state = %v, want 1", analysis.Consistency)
	}
}

func TestAnalyseIgnoresSingleDips(t *testing.T) {
	timeline := stepTimeline(60, 0, 0, 2e9)
	// A one-second stall early on and a short dip later must not count
	// as a cliff: the steady state matches the start.
	timeline.BandwidthBytes[3] = 1e8
	timeline.BandwidthBytes[30] = 5e8
	timeline.BandwidthBytes[31] = 5e8

	analysis := analyse(timeline, jobfile.Bandwidth)
	if analysis == nil || analysis.Cliff != nil {
		t.Errorf("analysis = %+v, want no cliff", analysis)
	}
}

func TestAnalyseUsesIOPSForIOPSMetrics(t *testing.T) {
	timeline := stepTimeline(40, 40, 2e9, 2e9)
	analysis := analyse(timeline, jobfile.Latency)
	if analysis == nil || analysis.Measure != jobfile.IOPS || analysis.SteadyMedian != 2000 {
		t.Errorf("analysis = %+v, want the IOPS series", analysis)
	}
}

func TestAnalyseSkipsShortTimelines(t *testing.T) {
	if analysis := analyse(stepTimeline(29, 5, 2, 1), jobfile.Bandwidth); analysis != nil {
		t.Errorf("analysis of 29 samples = %+v, want nil", analysis)
	}
}

func TestPercentile(t *testing.T) {
	values := []float64{5, 1, 4, 2, 3}
	tests := map[float64]float64{1: 1, 50: 3, 99: 5, 100: 5}
	for percent, want := range tests {
		if got := percentile(values, percent); got != want {
			t.Errorf("percentile(%v) = %v, want %v", percent, got, want)
		}
	}
	if !math.IsNaN(percentile(nil, 50)) {
		t.Error("percentile of no values must be NaN")
	}
}
