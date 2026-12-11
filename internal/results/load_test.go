package results

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
)

// testdata/run is a real run of six jobs on tmpfs with one- and
// two-second runtimes, with host details replaced. It holds a single
// group test, a concurrent two-group test, a sweep, a sequential
// two-group test, an fdatasync test and a skipped trim job.
const fixtureRun = "testdata/run"

func loadFixture(t *testing.T) Run {
	t.Helper()
	run, err := Load(fixtureRun)
	require.NoError(t, err)
	return run
}

func findTest(t *testing.T, run Run, id string) Test {
	t.Helper()
	for _, test := range run.Tests {
		if test.Job.ID == id {
			return test
		}
	}
	require.FailNow(t, "test missing", id)
	return Test{}
}

func TestLoadFixture(t *testing.T) {
	// Act
	run := loadFixture(t)

	// Assert
	assert.Equal(t, "Fixture disk", run.Manifest.Label)
	assert.Len(t, run.Tests, 6)

	skipped := findTest(t, run, "trim/randtrim-1m")
	assert.Equal(t, manifest.JobSkipped, skipped.Status)
	assert.Equal(t, "needs a block device target", skipped.Reason)

	for _, test := range run.Tests {
		if test.Status == manifest.JobCompleted {
			assert.NotEmpty(t, test.Groups, "completed test %s has groups", test.Job.ID)
		}
	}
}

func TestLoadSingleGroup(t *testing.T) {
	// Act
	test := findTest(t, loadFixture(t), "random/randread-4k-qd32")

	// Assert
	require.Len(t, test.Groups, 1)
	group := test.Groups[0]
	assert.Equal(t, Params{RW: "randread", BlockSize: "4k", IODepth: "32", NumJobs: "1", IOEngine: "libaio", Direct: "1"}, group.Params)

	read, found := group.FindDirection(jobfile.Read)
	require.True(t, found)
	assert.Positive(t, read.IOPS)
	assert.Positive(t, read.Latency.Samples)
	assert.Positive(t, read.Latency.Percentile(50))
	assert.GreaterOrEqual(t, read.Latency.Percentile(99), read.Latency.Percentile(50))

	require.NotNil(t, read.Timeline)
	assert.NotEmpty(t, read.Timeline.TimeS)
	assert.Len(t, read.Timeline.Latency, len(TimelinePercentiles))

	_, hasWrites := group.FindDirection(jobfile.Write)
	assert.False(t, hasWrites, "a read-only test reports no write direction")
}

func TestLoadSweep(t *testing.T) {
	// Act
	test := findTest(t, loadFixture(t), "scaling/qd-randread-4k")

	// Assert
	var sweepValues []string
	var offsets []float64
	for _, group := range test.Groups {
		sweepValues = append(sweepValues, group.SweepValue)
		offsets = append(offsets, group.OffsetS)
	}
	assert.Equal(t, []string{"1", "2", "4", "8", "16", "32", "64"}, sweepValues)
	assert.Zero(t, offsets[0], "the first group starts the timeline")
	assert.IsIncreasing(t, offsets, "stonewalled groups start one after another")
}

func TestLoadConcurrentGroups(t *testing.T) {
	// Act
	test := findTest(t, loadFixture(t), "mixed/read-under-seq-write")

	// Assert
	require.Len(t, test.Groups, 2)
	assert.Equal(t, "reader", test.Groups[0].Name)
	assert.Equal(t, "writer", test.Groups[1].Name)
	assert.InDelta(t, 0, test.Groups[1].OffsetS, 0.5, "the writer starts with the reader")

	writer, found := test.Groups[1].FindDirection(jobfile.Write)
	require.True(t, found)
	require.NotNil(t, writer.Timeline)
	var logged float64
	for _, value := range writer.Timeline.BandwidthBytes {
		logged += value
	}
	assert.Positive(t, logged, "the logs of both writer clones are summed")
}

func TestLoadSyncLatency(t *testing.T) {
	// Act
	test := findTest(t, loadFixture(t), "durability/write-4k-fdatasync")

	// Assert
	require.NotEmpty(t, test.Groups)
	sync, found := test.Groups[0].FindDirection(jobfile.Sync)
	require.True(t, found)
	assert.Positive(t, sync.Latency.Samples)
	assert.Nil(t, sync.Timeline, "fio logs no sync timeline")
	assert.Equal(t, "fdatasync every 1", test.Groups[0].Params.Sync)
}

func TestLoadRejectsMissingRun(t *testing.T) {
	// Act
	_, err := Load("testdata/missing")

	// Assert
	assert.Error(t, err)
}
