package runner

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gotest.tools/v3/golden"

	"github.com/pkgshed/benchmarking-io/internal/catalogue"
	"github.com/pkgshed/benchmarking-io/internal/profile"
	"github.com/pkgshed/benchmarking-io/internal/target"
	"github.com/pkgshed/benchmarking-io/internal/units"
)

// testdata/suite holds three jobs: one for any target, one that needs a
// filesystem and one that needs a block device.
func loadSuite(t *testing.T) (catalogue.Suite, profile.Profile) {
	t.Helper()
	suite, err := catalogue.Load(os.DirFS(filepath.Join("testdata", "suite")))
	require.NoError(t, err)
	return suite, suite.Profiles["test"]
}

var (
	directoryTarget = target.Target{
		Kind:     target.Filesystem,
		Path:     "/mnt/bench",
		DataPath: "/mnt/bench/diskbench.data",
		MetaDir:  "/mnt/bench/diskbench.meta",
	}
	deviceTarget = target.Target{Kind: target.BlockDevice, Path: "/dev/sdx", DataPath: "/dev/sdx"}
)

func skipReasons(plan Plan) map[string]string {
	reasons := map[string]string{}
	for _, planned := range plan.Jobs {
		reasons[planned.Job.ID] = planned.SkipReason
	}
	return reasons
}

func TestNewPlanForDirectory(t *testing.T) {
	// Arrange
	suite, chosen := loadSuite(t)

	// Act
	plan, err := NewPlan(suite, chosen, directoryTarget, "libaio", nil)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"random/read":   "",
		"metadata/meta": "",
		"trim/discard":  "needs a block device target",
	}, skipReasons(plan))
	assert.Equal(t, "/mnt/bench/diskbench.data", plan.Variables["TARGET"])
	assert.Equal(t, "1073741824", plan.Variables["SIZE"])
	assert.Equal(t, "/mnt/bench/diskbench.meta", plan.Variables["META_DIR"])
	assert.Equal(t, "libaio", plan.Variables["IOENGINE"])
}

func TestNewPlanForBlockDevice(t *testing.T) {
	// Arrange
	suite, chosen := loadSuite(t)

	// Act
	plan, err := NewPlan(suite, chosen, deviceTarget, "io_uring", nil)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "needs a filesystem target", skipReasons(plan)["metadata/meta"])
	assert.Empty(t, skipReasons(plan)["trim/discard"])
	assert.NotContains(t, plan.Variables, "META_DIR")
}

func TestEstimate(t *testing.T) {
	// Arrange
	suite, chosen := loadSuite(t)
	plan, err := NewPlan(suite, chosen, directoryTarget, "libaio", nil)
	require.NoError(t, err)

	// Act
	bounded, unbounded := plan.Estimate()

	// Assert
	// The read job takes 5 s ramp plus 60 s, one 10 s settle pause sits
	// between the two runnable jobs, and the metadata job is size-bound.
	assert.Equal(t, 75*time.Second, bounded)
	assert.Equal(t, 1, unbounded)
}

func TestVariablesSplitTheWorkingSet(t *testing.T) {
	tests := map[string]struct {
		size     string
		wantLog  string
		wantData string
	}{
		"capped at 256 MiB":   {"17179869184", "268435456", "16911433728"},
		"an eighth below cap": {"1073741824", "134217728", "939524096"},
		"whole 4 KiB blocks":  {"1000000", "122880", "877120"},
		"below one block":     {"20000", "0", "20000"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			_, chosen := loadSuite(t)
			size, err := units.ParseBytes(test.size)
			require.NoError(t, err)
			chosen.Size = size

			// Act
			variables := Variables(chosen, directoryTarget, "libaio")

			// Assert
			assert.Equal(t, test.size, variables["SIZE"])
			assert.Equal(t, test.wantLog, variables["LOG_SIZE"])
			assert.Equal(t, test.wantData, variables["DATA_SIZE"])
		})
	}
}

func TestDescribe(t *testing.T) {
	// Arrange
	suite, chosen := loadSuite(t)
	plan, err := NewPlan(suite, chosen, directoryTarget, "libaio", nil)
	require.NoError(t, err)

	// Act
	description := plan.Describe()

	// Assert
	golden.Assert(t, description, "describe-directory.golden")
}

func TestNewPlanFiltersByCategory(t *testing.T) {
	// Arrange
	suite, chosen := loadSuite(t)

	// Act
	plan, err := NewPlan(suite, chosen, directoryTarget, "libaio", []string{"metadata"})

	// Assert
	require.NoError(t, err)
	require.Len(t, plan.Jobs, 1)
	assert.Equal(t, "metadata/meta", plan.Jobs[0].Job.ID)
}

func TestNewPlanRejectsUnusableFilters(t *testing.T) {
	tests := map[string]struct {
		only []string
		want string
	}{
		"typo":            {[]string{"randon"}, "--only randon matches no job"},
		"nothing to run":  {[]string{"trim"}, "no job of profile test can run"},
		"one entry wrong": {[]string{"random", "trims"}, "--only trims"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			suite, chosen := loadSuite(t)

			// Act
			_, err := NewPlan(suite, chosen, directoryTarget, "libaio", test.only)

			// Assert
			assert.ErrorContains(t, err, test.want)
		})
	}
}

func TestCreateRunDir(t *testing.T) {
	// Arrange
	results := t.TempDir()
	started := time.Date(2026, 12, 11, 15, 3, 1, 0, time.UTC)

	// Act
	runDir, err := createRunDir(results, "Samsung 990 PRO / ext4", started)
	_, repeatErr := createRunDir(results, "Samsung 990 PRO / ext4", started)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(results, "20261211T150301Z-samsung-990-pro-ext4"), runDir)
	assert.Error(t, repeatErr, "a second run never mixes into an existing directory")
}
