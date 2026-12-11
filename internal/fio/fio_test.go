package fio

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The testdata files come from a real fio 3.41 run of a job file with a
// mixed reader group, a concurrent two-clone writer group and a stonewalled
// fdatasync group. A warning line was added in front of the JSON.

func loadOutput(t *testing.T) Output {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "output.json"))
	require.NoError(t, err)
	output, err := ParseOutput(data)
	require.NoError(t, err)
	return output
}

func openFixture(t *testing.T, name string) *os.File {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", name))
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })
	return file
}

func TestParseOutput(t *testing.T) {
	// Act
	output := loadOutput(t)

	// Assert
	assert.True(t, strings.HasPrefix(output.Version, "fio-"))
	assert.Equal(t, "32M", output.GlobalOptions["size"])
	require.Len(t, output.Jobs, 3)

	reader, writer, wal := output.Jobs[0], output.Jobs[1], output.Jobs[2]
	assert.Equal(t, "reader", reader.Name)
	assert.Equal(t, 1, writer.GroupID)
	assert.Equal(t, 2, wal.GroupID)
	assert.Greater(t, wal.StartMs, reader.StartMs, "the stonewalled group starts later")
	assert.Positive(t, reader.Read.TotalIOs)
	assert.Positive(t, reader.Write.TotalIOs)
	assert.Positive(t, reader.Read.IOPS)
	assert.Positive(t, wal.Sync.Latency.Samples)
}

func TestParseOutputRejectsGarbage(t *testing.T) {
	for name, input := range map[string]string{
		"empty":         "",
		"no JSON":       "fio: error\n",
		"no jobs array": `{"jobs": []}`,
	} {
		t.Run(name, func(t *testing.T) {
			// Act
			_, err := ParseOutput([]byte(input))

			// Assert
			assert.Error(t, err)
		})
	}
}

// TestPercentilesMatchFio checks the histogram maths against the
// percentiles fio itself printed for the same distributions.
func TestPercentilesMatchFio(t *testing.T) {
	// Arrange
	output := loadOutput(t)
	distributions := map[string]LatencyResult{
		"reader read":  output.Jobs[0].Read.CompletionLatency,
		"reader write": output.Jobs[0].Write.CompletionLatency,
		"writer write": output.Jobs[1].Write.CompletionLatency,
		"wal sync":     output.Jobs[2].Sync.Latency,
	}

	for name, latency := range distributions {
		t.Run(name, func(t *testing.T) {
			// Act
			histogram, err := latency.Histogram()

			// Assert
			require.NoError(t, err)
			assert.Equal(t, uint64(latency.Samples), histogram.Total())
			for key, want := range latency.Percentiles {
				percent, err := strconv.ParseFloat(key, 64)
				require.NoError(t, err)
				assert.InDelta(t, want, histogram.Percentile(percent), 0, "p%v", percent)
			}
		})
	}
}

func TestBucketValuesMatchFioBins(t *testing.T) {
	// Arrange
	known := map[float64]bool{}
	for index := range HistogramBuckets {
		known[BucketValue(index)] = true
	}
	bins := loadOutput(t).Jobs[0].Read.CompletionLatency.Bins

	for key := range bins {
		// Act
		value, err := strconv.ParseFloat(key, 64)

		// Assert
		require.NoError(t, err)
		assert.True(t, known[value], "fio bin %v is a bucket value", value)
	}
}

func TestBucketValue(t *testing.T) {
	tests := map[int]float64{
		0:   0,
		127: 127,
		128: 129,  // group 2: width 2, middle of [128, 130)
		191: 255,  // last bucket of group 2: middle of [254, 256)
		192: 258,  // group 3: width 4, middle of [256, 260)
		256: 516,  // group 4: width 8, middle of [512, 520)
		320: 1032, // group 5: width 16, middle of [1024, 1040)
	}
	for index, want := range tests {
		t.Run(strconv.Itoa(index), func(t *testing.T) {
			// Act
			got := BucketValue(index)

			// Assert
			assert.InDelta(t, want, got, 0)
		})
	}
}

func TestCoarseBucketValue(t *testing.T) {
	// Act
	merged := coarseBucketValue(128, 1)
	full := coarseBucketValue(256, 0)

	// Assert
	assert.InDelta(t, 520, merged, 0, "coarseness 1 merges buckets 256 and 257, covering [512, 528)")
	assert.InDelta(t, BucketValue(256), full, 0, "coarseness 0 matches BucketValue")
}

func TestParseLog(t *testing.T) {
	// Arrange
	file := openFixture(t, "bw.log")

	// Act
	samples, err := ParseLog(file)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []Sample{
		{TimeMs: 1068, Value: 188026, Direction: DirectionRead},
		{TimeMs: 1068, Value: 80561, Direction: DirectionWrite},
		{TimeMs: 2068, Value: 171152, Direction: DirectionRead},
		{TimeMs: 2068, Value: 73044, Direction: DirectionWrite},
	}, samples)
}

func TestParseLogRejectsMalformedLines(t *testing.T) {
	for name, input := range map[string]string{
		"too few fields": "1000, 5\n",
		"bad time":       "x, 5, 0\n",
		"bad value":      "1000, y, 0\n",
	} {
		t.Run(name, func(t *testing.T) {
			// Act
			_, err := ParseLog(strings.NewReader(input))

			// Assert
			assert.Error(t, err)
		})
	}
}

func TestParseHistogramLog(t *testing.T) {
	// Arrange
	file := openFixture(t, "clat_hist.log")
	reader := loadOutput(t).Jobs[0].Read

	// Act
	samples, err := ParseHistogramLog(file)

	// Assert
	require.NoError(t, err)
	// fio writes no line for the final, partial interval, so this 2 s
	// run logged only its first second, once per direction.
	require.Len(t, samples, 2)
	assert.Equal(t, int64(1001), samples[0].TimeMs)
	assert.Equal(t, DirectionRead, samples[0].Direction)
	assert.Equal(t, DirectionWrite, samples[1].Direction)

	// The logged second holds about half of the reads of the 2 s run,
	// with a median close to the one fio reported for the whole run.
	logged := samples[0].Histogram
	assert.LessOrEqual(t, logged.Total(), uint64(reader.TotalIOs))
	assert.GreaterOrEqual(t, float64(logged.Total()), 0.4*float64(reader.TotalIOs))
	fioMedian := reader.CompletionLatency.Percentiles["50.000000"]
	assert.InEpsilon(t, fioMedian, logged.Percentile(50), 0.1)
}

func TestMerge(t *testing.T) {
	// Arrange
	first := Histogram{{LatencyNs: 100, Count: 2}, {LatencyNs: 300, Count: 1}}
	second := Histogram{{LatencyNs: 100, Count: 1}, {LatencyNs: 200, Count: 4}}

	// Act
	merged := Merge(first, second)

	// Assert
	assert.Equal(t, Histogram{{LatencyNs: 100, Count: 3}, {LatencyNs: 200, Count: 4}, {LatencyNs: 300, Count: 1}}, merged)
	assert.InDelta(t, 200, merged.Percentile(50), 0)
}

func TestHistogramMathOnEmptyInput(t *testing.T) {
	// Arrange
	var empty Histogram

	// Act
	_, err := LatencyResult{Samples: 5}.Histogram()

	// Assert
	assert.Zero(t, empty.Percentile(99))
	assert.Zero(t, empty.Mean())
	assert.Zero(t, empty.Total())
	assert.ErrorContains(t, err, "json+")
}
