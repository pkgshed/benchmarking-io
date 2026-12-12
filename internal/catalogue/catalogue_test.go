package catalogue

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pkgshed/diskbench/internal/jobfile"
	"github.com/pkgshed/diskbench/internal/profile"
	"github.com/pkgshed/diskbench/suite"
)

// builtinVariables mirrors what the runner defines for a filesystem
// target, so the tests catch job files that use anything else.
func builtinVariables(p profile.Profile) map[string]string {
	variables := p.Variables()
	variables["TARGET"] = "/mnt/test/diskbench.data"
	variables["SIZE"] = "1073741824"
	variables["LOG_SIZE"] = "134217728"
	variables["DATA_SIZE"] = "939524096"
	variables["META_DIR"] = "/mnt/test/diskbench.meta"
	variables["IOENGINE"] = "libaio"
	return variables
}

func loadBuiltin(t *testing.T) Suite {
	t.Helper()
	loaded, err := Load(suite.Files)
	require.NoError(t, err)
	return loaded
}

func TestBuiltinSuiteHasItsProfiles(t *testing.T) {
	// Act
	loaded := loadBuiltin(t)

	// Assert
	assert.Equal(t, []string{"full", "quick", "standard"}, loaded.SortedProfileNames())
	assert.Len(t, loaded.Profiles["full"].Jobs, len(loaded.Jobs), "the full profile runs every job")
}

func TestBuiltinJobsAreConsistent(t *testing.T) {
	// Arrange
	loaded := loadBuiltin(t)
	variables := builtinVariables(loaded.Profiles["full"])

	for _, id := range loaded.SortedJobIDs() {
		job := loaded.Jobs[id]
		t.Run(id, func(t *testing.T) {
			// Act
			variablesErr := job.CheckVariables(variables)
			_, layoutErr := job.Layout(variables)

			// Assert
			require.NoError(t, variablesErr)
			require.NoError(t, layoutErr)
			assert.Less(t, CategoryRank(job.Category), len(categories), "known category")
			assert.True(t, strings.HasPrefix(id, job.Category+"/"), "job lives in the directory of its category")
		})
	}
}

func TestBuiltinSweepsVaryTheirOption(t *testing.T) {
	// Arrange
	loaded := loadBuiltin(t)

	for _, id := range loaded.SortedJobIDs() {
		job := loaded.Jobs[id]
		if job.Sweep == jobfile.NoSweep {
			continue
		}
		t.Run(id, func(t *testing.T) {
			for _, section := range job.Sections {
				if section.IsGlobal() {
					continue
				}

				// Act
				setsSweep := slices.ContainsFunc(section.Options, func(option jobfile.Option) bool {
					return option.Key == string(job.Sweep)
				})

				// Assert
				assert.True(t, setsSweep, "section [%s] sets %s", section.Name, job.Sweep)
			}
		})
	}
}

func TestLoadRejectsUnknownProfileJob(t *testing.T) {
	// Arrange
	fsys := os.DirFS("testdata/unknown-job")

	// Act
	_, err := Load(fsys)

	// Assert
	assert.ErrorContains(t, err, "unknown job random/b")
}

func TestLoadRejectsBadReferences(t *testing.T) {
	tests := map[string]string{
		"unknown-reference":    "job random/a: reference to unknown job random/c",
		"self-reference":       "job random/a: reference to itself",
		"mismatched-reference": "job random/a: reference random/b measures latency, not iops",
	}
	for name, want := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			fsys := os.DirFS(filepath.Join("testdata", name))

			// Act
			_, err := Load(fsys)

			// Assert
			assert.ErrorContains(t, err, want)
		})
	}
}

func TestBuiltinReferencesNameTheirTwins(t *testing.T) {
	// Arrange
	loaded := loadBuiltin(t)

	// Act
	references := map[string]string{}
	for _, id := range loaded.SortedJobIDs() {
		if reference := loaded.Jobs[id].Reference; reference != "" {
			references[id] = reference
		}
	}

	// Assert
	assert.Equal(t, map[string]string{
		"durability/fdatasync-under-seq-write": "durability/write-4k-fdatasync",
		"mixed/read-under-randwrite":           "latency/randread-4k-qd1",
		"mixed/read-under-seq-write":           "latency/randread-4k-qd1",
		"sustained/randwrite-4k-qd32":          "random/randwrite-4k-qd32",
		"sustained/seq-read-1m-qd32":           "peak/burst-seq-read-1m-qd32",
		"sustained/seq-write-1m-qd32":          "peak/burst-seq-write-1m-qd32",
		"sustained/seq-write-1m-qd32-medium":   "peak/burst-seq-write-1m-qd32",
	}, references)
}

func TestLookupCategory(t *testing.T) {
	// Act
	known := LookupCategory("random")
	unknown := LookupCategory("custom")

	// Assert
	assert.Equal(t, "Random performance", known.Title)
	assert.Equal(t, "custom", unknown.Title)
	assert.Less(t, CategoryRank("peak"), CategoryRank("custom"), "known categories sort first")
}
