package runner

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/catalogue"
	"github.com/pkgshed/benchmarking-io/internal/jobfile"
	"github.com/pkgshed/benchmarking-io/internal/profile"
	"github.com/pkgshed/benchmarking-io/internal/target"
)

func mustParse(t *testing.T, id, source string) jobfile.Job {
	t.Helper()
	job, err := jobfile.Parse(id, []byte(source))
	if err != nil {
		t.Fatalf("parse %s: %v", id, err)
	}
	return job
}

func testSuite(t *testing.T) (catalogue.Suite, profile.Profile) {
	t.Helper()
	header := func(category, extra string) string {
		return "# diskbench:title = T\n# diskbench:category = " + category + "\n# diskbench:metric = read.iops\n" + extra
	}
	jobs := map[string]jobfile.Job{
		"random/read":   mustParse(t, "random/read", header("random", "")+"[a]\nfilename=${TARGET}\nruntime=${RUNTIME}\nramp_time=${RAMP_TIME}\n"),
		"metadata/meta": mustParse(t, "metadata/meta", header("metadata", "# diskbench:requires = filesystem\n")+"[a]\ndirectory=${META_DIR}\n"),
		"trim/discard":  mustParse(t, "trim/discard", header("trim", "# diskbench:requires = block-device\n")+"[a]\nfilename=${TARGET}\nruntime=${RUNTIME}\n"),
	}
	chosen := profile.Profile{
		Name:       "test",
		Size:       1 << 30,
		RampTime:   5 * time.Second,
		SettleTime: 10 * time.Second,
		Runtimes: map[profile.RuntimeClass]time.Duration{
			profile.Burst: time.Second, profile.Point: time.Second, profile.Standard: 60 * time.Second,
			profile.Medium: time.Minute, profile.Sustained: time.Minute,
		},
		Jobs: []string{"random/read", "metadata/meta", "trim/discard"},
	}
	return catalogue.Suite{Jobs: jobs, Profiles: map[string]profile.Profile{"test": chosen}}, chosen
}

func TestNewPlanSkipsJobsForOtherTargets(t *testing.T) {
	suite, chosen := testSuite(t)
	directory := target.Target{Kind: target.Filesystem, Path: "/mnt", DataPath: "/mnt/diskbench.data", MetaDir: "/mnt/diskbench.meta"}

	plan, err := NewPlan(suite, chosen, directory, "libaio", nil)
	if err != nil {
		t.Fatalf("NewPlan returned error: %v", err)
	}

	reasons := map[string]string{}
	for _, planned := range plan.Jobs {
		reasons[planned.Job.ID] = planned.SkipReason
	}
	if reasons["random/read"] != "" || reasons["metadata/meta"] != "" {
		t.Errorf("runnable jobs were skipped: %v", reasons)
	}
	if reasons["trim/discard"] != "needs a block device target" {
		t.Errorf("trim skip reason = %q", reasons["trim/discard"])
	}

	if plan.Variables["TARGET"] != "/mnt/diskbench.data" || plan.Variables["SIZE"] != "1073741824" || plan.Variables["META_DIR"] != "/mnt/diskbench.meta" {
		t.Errorf("variables = %v", plan.Variables)
	}

	// Two runnable jobs: 65 s of the read job, the size-bound metadata
	// job, and one settle pause between them.
	bounded, unbounded := plan.Estimate()
	if bounded != 75*time.Second || unbounded != 1 {
		t.Errorf("Estimate = %v, %d; want 1m15s, 1", bounded, unbounded)
	}
}

func TestNewPlanOnBlockDeviceLeavesOutMetaDir(t *testing.T) {
	suite, chosen := testSuite(t)
	device := target.Target{Kind: target.BlockDevice, Path: "/dev/sdx", DataPath: "/dev/sdx"}

	plan, err := NewPlan(suite, chosen, device, "io_uring", nil)
	if err != nil {
		t.Fatalf("NewPlan returned error: %v", err)
	}
	if _, present := plan.Variables["META_DIR"]; present {
		t.Error("META_DIR must not be set for a block device")
	}
	if plan.Jobs[1].SkipReason != "needs a filesystem target" {
		t.Errorf("metadata skip reason = %q", plan.Jobs[1].SkipReason)
	}
}

func TestNewPlanFilters(t *testing.T) {
	suite, chosen := testSuite(t)
	directory := target.Target{Kind: target.Filesystem, Path: "/mnt", DataPath: "/mnt/d", MetaDir: "/mnt/m"}

	plan, err := NewPlan(suite, chosen, directory, "libaio", []string{"metadata"})
	if err != nil {
		t.Fatalf("NewPlan returned error: %v", err)
	}
	if len(plan.Jobs) != 1 || plan.Jobs[0].Job.ID != "metadata/meta" {
		t.Errorf("filtered jobs = %+v", plan.Jobs)
	}

	_, err = NewPlan(suite, chosen, directory, "libaio", []string{"randon"})
	if err == nil || !strings.Contains(err.Error(), "--only randon") {
		t.Errorf("typo in filter: error = %v", err)
	}

	_, err = NewPlan(suite, chosen, directory, "libaio", []string{"trim"})
	if err == nil {
		t.Error("a filter that leaves no runnable job must be an error")
	}
}

func TestCreateRunDir(t *testing.T) {
	results := t.TempDir()
	started := time.Date(2026, 12, 11, 15, 3, 1, 0, time.UTC)

	runDir, err := createRunDir(results, "Samsung 990 PRO / ext4", started)
	if err != nil {
		t.Fatalf("createRunDir returned error: %v", err)
	}
	if want := filepath.Join(results, "20261211T150301Z-samsung-990-pro-ext4"); runDir != want {
		t.Errorf("run directory = %q, want %q", runDir, want)
	}

	if _, err := createRunDir(results, "Samsung 990 PRO / ext4", started); err == nil {
		t.Error("creating the same run directory twice must fail rather than mix runs")
	}
}
