package compare

import (
	"math"
	"testing"

	"github.com/pkgshed/benchmarking-io/internal/fio"
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/results"
)

func job(id, category, metric string, sweep jobfile.Sweep) jobfile.Job {
	parsed, err := jobfile.ParseMetric(metric)
	if err != nil {
		panic(err)
	}
	return jobfile.Job{ID: id, Title: id, Category: category, Metric: parsed, Sweep: sweep}
}

// latencyOf builds a distribution whose every sample has the latency.
func latencyOf(nanoseconds float64) results.Latency {
	return results.Latency{Samples: 100, Histogram: fio.Histogram{{LatencyNs: nanoseconds, Count: 100}}}
}

func group(name, sweepValue string, directions ...results.Direction) results.Group {
	return results.Group{Name: name, SweepValue: sweepValue, Directions: directions}
}

func read(iops, bandwidth, latencyNs float64) results.Direction {
	return results.Direction{Name: jobfile.Read, IOPS: iops, BandwidthBytes: bandwidth, Latency: latencyOf(latencyNs)}
}

func write(iops, bandwidth, latencyNs float64) results.Direction {
	return results.Direction{Name: jobfile.Write, IOPS: iops, BandwidthBytes: bandwidth, Latency: latencyOf(latencyNs)}
}

func completed(job jobfile.Job, groups ...results.Group) results.Test {
	return results.Test{Job: job, Status: manifest.JobCompleted, Groups: groups}
}

func TestHeadlinesOf(t *testing.T) {
	sweep := completed(job("scaling/qd", "scaling", "read.iops", jobfile.SweepIODepth),
		group("qd1", "1", read(10e3, 0, 0)),
		group("qd8", "8", read(80e3, 0, 0)),
		group("qd64", "64", read(75e3, 0, 0)))
	mixed := completed(job("mixed/7030", "mixed", "total.iops", jobfile.NoSweep),
		group("mix", "", read(70e3, 0, 0), write(30e3, 0, 0)))
	interference := completed(job("mixed/interference", "mixed", "read.p99", jobfile.NoSweep),
		group("reader", "", read(1e3, 0, 250e3)),
		group("writer", "", write(2e3, 2e9, 5e6)))

	tests := []struct {
		name string
		test results.Test
		want []Measured
	}{
		{"sweep takes its best point", sweep, []Measured{{
			Headline: Headline{TestID: "scaling/qd", Title: "scaling/qd", Category: "scaling", Metric: sweep.Job.Metric},
			Value:    Value{Value: 80e3, At: "8"},
		}}},
		{"total sums directions", mixed, []Measured{{
			Headline: Headline{TestID: "mixed/7030", Title: "mixed/7030", Category: "mixed", Metric: mixed.Job.Metric},
			Value:    Value{Value: 100e3},
		}}},
		{"groups without the direction are left out", interference, []Measured{{
			Headline: Headline{TestID: "mixed/interference", Title: "mixed/interference", Category: "mixed", Group: "reader", Metric: interference.Job.Metric},
			Value:    Value{Value: 250e3},
		}}},
	}
	for _, test := range tests {
		got := HeadlinesOf(test.test)
		if len(got) != len(test.want) {
			t.Errorf("%s: got %+v, want %+v", test.name, got, test.want)
			continue
		}
		for index := range got {
			if got[index] != test.want[index] {
				t.Errorf("%s: got %+v, want %+v", test.name, got[index], test.want[index])
			}
		}
	}
}

func TestHeadlinesSkipUnfinishedTests(t *testing.T) {
	failed := completed(job("random/a", "random", "read.iops", jobfile.NoSweep), group("a", "", read(1, 0, 0)))
	failed.Status = manifest.JobFailed
	if got := HeadlinesOf(failed); got != nil {
		t.Errorf("headlines of a failed test = %+v, want none", got)
	}
}

func TestCompare(t *testing.T) {
	iopsJob := job("random/randread", "random", "read.iops", jobfile.NoSweep)
	latencyJob := job("latency/qd1", "latency", "read.p99", jobfile.NoSweep)
	fillJob := job("prepare/fill", "prepare", "write.bandwidth", jobfile.NoSweep)

	baseline := results.Run{Tests: []results.Test{
		completed(iopsJob, group("a", "", read(100e3, 0, 0))),
		completed(latencyJob, group("a", "", read(1, 0, 100e3))),
		completed(fillJob, group("a", "", write(1, 1e9, 0))),
	}}
	faster := results.Run{Tests: []results.Test{
		completed(iopsJob, group("a", "", read(200e3, 0, 0))),
		completed(latencyJob, group("a", "", read(1, 0, 50e3))),
		completed(fillJob, group("a", "", write(1, 4e9, 0))),
	}}
	partial := results.Run{Tests: []results.Test{
		completed(iopsJob, group("a", "", read(50e3, 0, 0))),
	}}

	comparison := Compare([]results.Run{baseline, faster, partial}, 0)
	if len(comparison.Entries) != 3 {
		t.Fatalf("entries = %d, want 3", len(comparison.Entries))
	}
	if comparison.Entries[2].Category != "prepare" {
		t.Errorf("preparation must sort last, got order %s, %s, %s",
			comparison.Entries[0].TestID, comparison.Entries[1].TestID, comparison.Entries[2].TestID)
	}

	// Twice the IOPS and half the latency both count as 2, and the fill
	// job is left out of the score.
	scoreFaster := comparison.Scores[1]
	if math.Abs(scoreFaster.Overall-2) > 1e-9 || scoreFaster.Entries != 2 {
		t.Errorf("faster score = %+v, want 2 over 2 entries", scoreFaster)
	}
	if len(scoreFaster.Categories) != 2 || scoreFaster.Categories[0].Category != "random" {
		t.Errorf("faster categories = %+v", scoreFaster.Categories)
	}

	scorePartial := comparison.Scores[2]
	if math.Abs(scorePartial.Overall-0.5) > 1e-9 || scorePartial.Entries != 1 {
		t.Errorf("partial score = %+v, want 0.5 over 1 entry", scorePartial)
	}
	if comparison.Entries[1].Ratios[2] != nil {
		t.Error("a run without the test must have no ratio")
	}
	if math.Abs(comparison.Scores[0].Overall-1) > 1e-9 {
		t.Errorf("baseline score = %v, want 1", comparison.Scores[0].Overall)
	}
}
