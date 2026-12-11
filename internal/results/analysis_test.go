package results

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	// Arrange
	timeline := stepTimeline(120, 40, 3e9, 1e9)

	// Act
	analysis := analyse(timeline, jobfile.Bandwidth)

	// Assert
	require.NotNil(t, analysis)
	assert.InDelta(t, 3e9, analysis.InitialMedian, 0)
	assert.InDelta(t, 1e9, analysis.SteadyMedian, 0)
	assert.InDelta(t, 1, analysis.Consistency, 0, "a flat steady state is fully consistent")
	require.NotNil(t, analysis.Cliff)
	assert.InDelta(t, 41, analysis.Cliff.TimeS, 0)
	assert.InDelta(t, 40*3e9, analysis.Cliff.BytesBefore, 0)
}

func TestAnalyseIgnoresShortDips(t *testing.T) {
	// Arrange
	timeline := stepTimeline(60, 0, 0, 2e9)
	timeline.BandwidthBytes[3] = 1e8
	timeline.BandwidthBytes[30] = 5e8
	timeline.BandwidthBytes[31] = 5e8

	// Act
	analysis := analyse(timeline, jobfile.Bandwidth)

	// Assert
	require.NotNil(t, analysis)
	assert.Nil(t, analysis.Cliff, "a one-second stall and a short dip are no lasting drop")
}

func TestAnalyseUsesIOPSForOtherMetrics(t *testing.T) {
	// Arrange
	timeline := stepTimeline(40, 40, 2e9, 2e9)

	// Act
	analysis := analyse(timeline, jobfile.Latency)

	// Assert
	require.NotNil(t, analysis)
	assert.Equal(t, jobfile.IOPS, analysis.Measure)
	assert.InDelta(t, 2000, analysis.SteadyMedian, 0)
}

func TestAnalyseSkipsShortTimelines(t *testing.T) {
	// Arrange
	timeline := stepTimeline(minimumAnalysisSamples-1, 5, 2, 1)

	// Act
	analysis := analyse(timeline, jobfile.Bandwidth)

	// Assert
	assert.Nil(t, analysis)
}

func TestPercentile(t *testing.T) {
	values := []float64{5, 1, 4, 2, 3}
	tests := map[float64]float64{1: 1, 50: 3, 99: 5, 100: 5}
	for percent, want := range tests {
		// Act
		got := percentile(values, percent)

		// Assert
		assert.InDelta(t, want, got, 0, "p%v", percent)
	}
}

func TestPercentileOfNothingIsNaN(t *testing.T) {
	// Act
	got := percentile(nil, 50)

	// Assert
	assert.True(t, math.IsNaN(got))
}
