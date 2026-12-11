package compare

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pkgshed/benchmarking-io/internal/fio"
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/results"
)

func job(t *testing.T, id, category, metric string, sweep jobfile.Sweep) jobfile.Job {
	t.Helper()
	parsed, err := jobfile.ParseMetric(metric)
	require.NoError(t, err)
	return jobfile.Job{ID: id, Title: id, Category: category, Metric: parsed, Sweep: sweep}
}

// latencyOf builds a distribution whose every sample has the latency.
func latencyOf(nanoseconds float64) results.Latency {
	return results.Latency{Samples: 100, Histogram: fio.Histogram{{LatencyNs: nanoseconds, Count: 100}}}
}

func group(name, sweepValue string, directions ...results.Direction) results.Group {
	return results.Group{Name: name, SweepValue: sweepValue, Directions: directions}
}

func reads(iops, latencyNs float64) results.Direction {
	return results.Direction{Name: jobfile.Read, IOPS: iops, Latency: latencyOf(latencyNs)}
}

func writes(iops, bandwidth float64) results.Direction {
	return results.Direction{Name: jobfile.Write, IOPS: iops, BandwidthBytes: bandwidth, Latency: latencyOf(1)}
}

func completed(job jobfile.Job, groups ...results.Group) results.Test {
	return results.Test{Job: job, Status: manifest.JobCompleted, Groups: groups}
}

func TestHeadlinesOfSweepTakesBestPoint(t *testing.T) {
	// Arrange
	sweep := completed(job(t, "scaling/qd", "scaling", "read.iops", jobfile.SweepIODepth),
		group("qd1", "1", reads(10e3, 0)),
		group("qd8", "8", reads(80e3, 0)),
		group("qd64", "64", reads(75e3, 0)))

	// Act
	headlines := HeadlinesOf(sweep)

	// Assert
	assert.Equal(t, []Measured{{
		Headline: Headline{TestID: "scaling/qd", Title: "scaling/qd", Category: "scaling", Metric: sweep.Job.Metric},
		Value:    Value{Value: 80e3, At: "8"},
	}}, headlines)
}

func TestHeadlinesOfTotalSumsDirections(t *testing.T) {
	// Arrange
	mixed := completed(job(t, "mixed/7030", "mixed", "total.iops", jobfile.NoSweep),
		group("mix", "", reads(70e3, 0), writes(30e3, 0)))

	// Act
	headlines := HeadlinesOf(mixed)

	// Assert
	require.Len(t, headlines, 1)
	assert.InDelta(t, 100e3, headlines[0].Value.Value, 0)
	assert.Empty(t, headlines[0].Group)
}

func TestHeadlinesOfSkipsGroupsWithoutTheDirection(t *testing.T) {
	// Arrange
	interference := completed(job(t, "mixed/interference", "mixed", "read.p99", jobfile.NoSweep),
		group("reader", "", reads(1e3, 250e3)),
		group("writer", "", writes(2e3, 2e9)))

	// Act
	headlines := HeadlinesOf(interference)

	// Assert
	require.Len(t, headlines, 1)
	assert.Equal(t, "reader", headlines[0].Group)
	assert.InDelta(t, 250e3, headlines[0].Value.Value, 0)
}

func TestHeadlinesSkipUnfinishedTests(t *testing.T) {
	// Arrange
	failed := completed(job(t, "random/a", "random", "read.iops", jobfile.NoSweep), group("a", "", reads(1, 0)))
	failed.Status = manifest.JobFailed

	// Act
	headlines := HeadlinesOf(failed)

	// Assert
	assert.Nil(t, headlines)
}

func TestCompare(t *testing.T) {
	// Arrange
	iopsJob := job(t, "random/randread", "random", "read.iops", jobfile.NoSweep)
	latencyJob := job(t, "latency/qd1", "latency", "read.p99", jobfile.NoSweep)
	fillJob := job(t, "prepare/fill", "prepare", "write.bandwidth", jobfile.NoSweep)
	baseline := results.Run{Tests: []results.Test{
		completed(iopsJob, group("a", "", reads(100e3, 0))),
		completed(latencyJob, group("a", "", reads(1, 100e3))),
		completed(fillJob, group("a", "", writes(1, 1e9))),
	}}
	faster := results.Run{Tests: []results.Test{
		completed(iopsJob, group("a", "", reads(200e3, 0))),
		completed(latencyJob, group("a", "", reads(1, 50e3))),
		completed(fillJob, group("a", "", writes(1, 4e9))),
	}}
	partial := results.Run{Tests: []results.Test{
		completed(iopsJob, group("a", "", reads(50e3, 0))),
	}}

	// Act
	comparison := Compare([]results.Run{baseline, faster, partial}, 0)

	// Assert
	require.Len(t, comparison.Entries, 3)
	assert.Equal(t, "prepare", comparison.Entries[2].Category, "preparation sorts last")
	assert.Nil(t, comparison.Entries[1].Ratios[2], "a run without the test has no ratio")

	baselineScore, fasterScore, partialScore := comparison.Scores[0], comparison.Scores[1], comparison.Scores[2]
	assert.InDelta(t, 1, baselineScore.Overall, 1e-9)
	// Twice the IOPS and half the latency both count as 2, and the fill
	// job is left out of the score.
	assert.InDelta(t, 2, fasterScore.Overall, 1e-9)
	assert.Equal(t, 2, fasterScore.Entries)
	require.Len(t, fasterScore.Categories, 2)
	assert.Equal(t, "random", fasterScore.Categories[0].Category)
	assert.InDelta(t, 0.5, partialScore.Overall, 1e-9)
	assert.Equal(t, 1, partialScore.Entries)
}
