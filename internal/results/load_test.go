package results

import (
	"testing"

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
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	return run
}

func findTest(t *testing.T, run Run, id string) Test {
	t.Helper()
	for _, test := range run.Tests {
		if test.Job.ID == id {
			return test
		}
	}
	t.Fatalf("test %s missing", id)
	return Test{}
}

func TestLoadFixture(t *testing.T) {
	run := loadFixture(t)

	if run.Manifest.Label != "Fixture disk" || len(run.Tests) != 6 {
		t.Fatalf("label %q with %d tests", run.Manifest.Label, len(run.Tests))
	}

	skipped := findTest(t, run, "trim/randtrim-1m")
	if skipped.Status != manifest.JobSkipped || skipped.Reason != "needs a block device target" {
		t.Errorf("trim test = %s, %q", skipped.Status, skipped.Reason)
	}

	for _, test := range run.Tests {
		if test.Status == manifest.JobCompleted && len(test.Groups) == 0 {
			t.Errorf("completed test %s has no groups (%s)", test.Job.ID, test.Reason)
		}
	}
}

func TestLoadSingleGroup(t *testing.T) {
	test := findTest(t, loadFixture(t), "random/randread-4k-qd32")
	if len(test.Groups) != 1 {
		t.Fatalf("groups = %d, want 1", len(test.Groups))
	}

	group := test.Groups[0]
	want := Params{RW: "randread", BlockSize: "4k", IODepth: "32", NumJobs: "1", IOEngine: "libaio", Direct: "1"}
	if group.Params != want {
		t.Errorf("params = %+v, want %+v", group.Params, want)
	}

	read, found := group.FindDirection(jobfile.Read)
	if !found || read.IOPS <= 0 || read.Latency.Samples == 0 {
		t.Fatalf("read direction = %+v", read)
	}
	if p50, p99 := read.Latency.Percentile(50), read.Latency.Percentile(99); !(p50 > 0 && p99 >= p50) {
		t.Errorf("percentiles p50 %v, p99 %v", p50, p99)
	}
	if read.Timeline == nil || len(read.Timeline.TimeS) == 0 {
		t.Fatal("read direction has no timeline")
	}
	if len(read.Timeline.Latency) != len(TimelinePercentiles) {
		t.Errorf("latency series = %d, want %d", len(read.Timeline.Latency), len(TimelinePercentiles))
	}
	if _, found := group.FindDirection(jobfile.Write); found {
		t.Error("a read-only test must not report a write direction")
	}
}

func TestLoadSweep(t *testing.T) {
	test := findTest(t, loadFixture(t), "scaling/qd-randread-4k")
	want := []string{"1", "2", "4", "8", "16", "32", "64"}
	if len(test.Groups) != len(want) {
		t.Fatalf("groups = %d, want %d", len(test.Groups), len(want))
	}

	previousOffset := -1.0
	for index, group := range test.Groups {
		if group.SweepValue != want[index] {
			t.Errorf("group %d sweep value = %q, want %q", index, group.SweepValue, want[index])
		}
		if group.OffsetS <= previousOffset {
			t.Errorf("group %d starts at %v s, not after the previous group", index, group.OffsetS)
		}
		previousOffset = group.OffsetS
	}
	if test.Groups[0].OffsetS != 0 {
		t.Errorf("first group offset = %v, want 0", test.Groups[0].OffsetS)
	}
}

func TestLoadConcurrentGroupsAndClones(t *testing.T) {
	test := findTest(t, loadFixture(t), "mixed/read-under-seq-write")
	if len(test.Groups) != 2 || test.Groups[0].Name != "reader" || test.Groups[1].Name != "writer" {
		t.Fatalf("groups = %+v", test.Groups)
	}

	// The writer starts with the reader, so both offsets are close to 0.
	if offset := test.Groups[1].OffsetS; offset < 0 || offset > 0.5 {
		t.Errorf("writer offset = %v s, want about 0", offset)
	}

	writer, found := test.Groups[1].FindDirection(jobfile.Write)
	if !found || writer.Timeline == nil {
		t.Fatalf("writer direction = %+v", writer)
	}
	var logged float64
	for _, value := range writer.Timeline.BandwidthBytes {
		logged += value
	}
	if logged <= 0 {
		t.Error("writer timeline holds no bandwidth")
	}
}

func TestLoadSyncLatency(t *testing.T) {
	test := findTest(t, loadFixture(t), "durability/write-4k-fdatasync")
	sync, found := test.Groups[0].FindDirection(jobfile.Sync)
	if !found || sync.Latency.Samples == 0 || sync.Timeline != nil {
		t.Errorf("sync direction = %+v", sync)
	}
	if test.Groups[0].Params.Sync != "fdatasync every 1" {
		t.Errorf("sync description = %q", test.Groups[0].Params.Sync)
	}
}

func TestLoadRejectsMissingRun(t *testing.T) {
	if _, err := Load("testdata/missing"); err == nil {
		t.Error("Load of a missing directory succeeded")
	}
}
