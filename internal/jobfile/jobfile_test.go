package jobfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// parseFixture parses testdata/name with the file name, without its
// extension, as the job ID.
func parseFixture(t *testing.T, name string) Job {
	t.Helper()
	job, err := parseFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return job
}

func parseFile(path string) (Job, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return Job{}, err
	}
	return Parse(strings.TrimSuffix(filepath.Base(path), ".fio"), source)
}

func sectionNames(sections []Section) []string {
	names := make([]string, 0, len(sections))
	for _, section := range sections {
		names = append(names, section.Name)
	}
	return names
}

func TestParseReadsHeaderAndSections(t *testing.T) {
	// Act
	job := parseFixture(t, "sweep.fio")

	// Assert
	assert.Equal(t, "sweep", job.ID)
	assert.Equal(t, "Queue depth scaling", job.Title)
	assert.Equal(t, "scaling", job.Category)
	assert.Equal(t, "Random reads at rising queue depth.", job.Description)
	assert.Equal(t, Metric{Direction: Read, Kind: IOPS}, job.Metric)
	assert.Equal(t, SweepIODepth, job.Sweep)
	assert.Equal(t, AnyTarget, job.Requires)
	assert.Equal(t, []string{"global", "qd1", "qd4"}, sectionNames(job.Sections))
	assert.Equal(t, []string{"POINT_RUNTIME", "RAMP_TIME", "TARGET"}, job.Variables())
}

func TestParseReadsReference(t *testing.T) {
	// Arrange
	source := []byte("# diskbench:title = Under load\n# diskbench:category = mixed\n" +
		"# diskbench:metric = read.p99\n# diskbench:reference = latency/randread-4k-qd1\n\n[reader]\nrw=randread\n")

	// Act
	job, err := Parse("mixed/under-load", source)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "latency/randread-4k-qd1", job.Reference)
}

func TestParseRejectsInvalidFiles(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "invalid-header", "*.fio"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			// Act
			_, err := parseFile(path)

			// Assert
			assert.Error(t, err)
		})
	}
}

func TestParseMetric(t *testing.T) {
	tests := map[string]Metric{
		"read.iops":       {Direction: Read, Kind: IOPS},
		"write.bandwidth": {Direction: Write, Kind: Bandwidth},
		"total.iops":      {Direction: Total, Kind: IOPS},
		"sync.p99":        {Direction: Sync, Kind: Latency, Percentile: 99},
		"read.p99.9":      {Direction: Read, Kind: Latency, Percentile: 99.9},
	}
	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			// Act
			got, err := ParseMetric(text)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, want, got)
			assert.Equal(t, text, got.String())
		})
	}
}

func TestParseMetricRejectsInvalidMetrics(t *testing.T) {
	for _, text := range []string{"read", "up.iops", "sync.iops", "total.p99", "read.p100", "read.px"} {
		t.Run(text, func(t *testing.T) {
			// Act
			_, err := ParseMetric(text)

			// Assert
			assert.Error(t, err)
		})
	}
}

func TestCheckVariables(t *testing.T) {
	// Arrange
	job := parseFixture(t, "sweep.fio")
	complete := map[string]string{"TARGET": "/dev/null", "POINT_RUNTIME": "20", "RAMP_TIME": "5"}
	partial := map[string]string{"TARGET": "/dev/null"}

	// Act
	completeErr := job.CheckVariables(complete)
	partialErr := job.CheckVariables(partial)

	// Assert
	require.NoError(t, completeErr)
	require.Error(t, partialErr)
	assert.Contains(t, partialErr.Error(), "${POINT_RUNTIME}, ${RAMP_TIME}")
}

func TestLayoutOfSweep(t *testing.T) {
	// Arrange
	job := parseFixture(t, "sweep.fio")
	variables := map[string]string{"TARGET": "/dev/null", "POINT_RUNTIME": "20", "RAMP_TIME": "5"}

	// Act
	layout, err := job.Layout(variables)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []Group{
		{ID: 0, Sections: []string{"qd1"}, Clones: 1, FirstLog: 1, Stage: 0},
		{ID: 1, Sections: []string{"qd4"}, Clones: 2, FirstLog: 2, Stage: 1},
	}, layout.Groups)

	bounded, unbounded := layout.Estimate()
	assert.Equal(t, 50*time.Second, bounded)
	assert.Zero(t, unbounded)
}

func TestLayoutOfConcurrentGroups(t *testing.T) {
	// Arrange
	job := parseFixture(t, "concurrent.fio")

	// Act
	layout, err := job.Layout(map[string]string{"TARGET": "/dev/null"})

	// Assert
	require.NoError(t, err)
	assert.Equal(t, []Group{
		{ID: 0, Sections: []string{"reader"}, Clones: 1, FirstLog: 1, Stage: 0},
		{ID: 1, Sections: []string{"writer"}, Clones: 3, FirstLog: 2, Stage: 0},
		{ID: 2, Sections: []string{"follow-up"}, Clones: 1, FirstLog: 5, Stage: 1},
	}, layout.Groups)
	assert.Len(t, layout.Stages, 2)

	bounded, unbounded := layout.Estimate()
	assert.Equal(t, 2*time.Minute, bounded)
	assert.Zero(t, unbounded)

	writer, found := layout.GroupOf("writer")
	assert.True(t, found)
	assert.Equal(t, 1, writer.ID)
}

func TestLayoutOfSizeBoundJob(t *testing.T) {
	// Arrange
	job := parseFixture(t, "size-bound.fio")

	// Act
	layout, err := job.Layout(nil)

	// Assert
	require.NoError(t, err)
	_, unbounded := layout.Estimate()
	assert.Equal(t, 1, unbounded)
}

func TestLayoutRejectsInvalidOptions(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("testdata", "invalid-layout", "*.fio"))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			// Arrange
			job, err := parseFile(path)
			require.NoError(t, err)

			// Act
			_, err = job.Layout(nil)

			// Assert
			assert.Error(t, err)
		})
	}
}

func TestParseFioDuration(t *testing.T) {
	tests := map[string]time.Duration{
		"60":    time.Minute,
		"90s":   90 * time.Second,
		"5m":    5 * time.Minute,
		"500ms": 500 * time.Millisecond,
		"1h":    time.Hour,
	}
	for text, want := range tests {
		t.Run(text, func(t *testing.T) {
			// Act
			got, err := ParseFioDuration(text)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestParseFioDurationRejectsFractions(t *testing.T) {
	// Act
	_, err := ParseFioDuration("1.5m")

	// Assert
	assert.Error(t, err)
}
