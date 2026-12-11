package main

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alecthomas/kong"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gotest.tools/v3/golden"

	"github.com/pkgshed/benchmarking-io/internal/archive"
	"github.com/pkgshed/benchmarking-io/internal/profile"
)

// fixtureRun is the recorded run of the results package.
const fixtureRun = "../../internal/results/testdata/run"

// parse runs kong's parser over args, as main does.
func parse(t *testing.T, args ...string) (*kong.Context, *CLI, error) {
	t.Helper()
	var cli CLI
	parser, err := kong.New(&cli, parserOptions()...)
	require.NoError(t, err)
	command, err := parser.Parse(args)
	return command, &cli, err
}

// run parses args and runs the command with a quiet logger, returning
// what it printed.
func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	command, _, err := parse(t, args...)
	require.NoError(t, err)

	var stdout bytes.Buffer
	env := &environment{stdout: &stdout, logger: slog.New(slog.DiscardHandler), tool: "diskbench test"}
	command.BindTo(t.Context(), (*context.Context)(nil))
	err = command.Run(env)
	return stdout.String(), err
}

func TestListPrintsTheBuiltinSuite(t *testing.T) {
	// Act
	output, err := run(t, "list")

	// Assert
	require.NoError(t, err)
	golden.Assert(t, output, "list.golden")
}

func TestRunFlagsParse(t *testing.T) {
	// Act
	_, cli, err := parse(t, "plan",
		"--target", "/mnt/bench",
		"--size", "32GiB",
		"--runtime", "sustained=45m",
		"--runtime", "burst=30s",
		"--only", "random,latency",
		"--ioengine", "io_uring")

	// Assert
	require.NoError(t, err)
	plan := cli.Plan
	assert.Equal(t, "/mnt/bench", plan.Target)
	require.NotNil(t, plan.Size)
	assert.EqualValues(t, 32<<30, *plan.Size)
	assert.Nil(t, plan.RampTime, "an unset override stays nil")
	assert.Equal(t, map[profile.RuntimeClass]time.Duration{
		profile.Sustained: 45 * time.Minute,
		profile.Burst:     30 * time.Second,
	}, plan.Runtime)
	assert.Equal(t, []string{"random", "latency"}, plan.Only)
	assert.Equal(t, "io_uring", plan.IOEngine)
}

func TestRunFlagsRejectInvalidValues(t *testing.T) {
	tests := map[string]struct {
		args []string
		want string
	}{
		"fractional runtime": {[]string{"--runtime", "sustained=1.5s"}, "not a whole number of seconds"},
		"unknown class":      {[]string{"--runtime", "long=5m"}, "unknown runtime class"},
		"negative settle":    {[]string{"--settle-time=-5s"}, "negative"},
		"unknown engine":     {[]string{"--ioengine", "spdk"}, "libaio"},
		"unparsable size":    {[]string{"--size", "huge"}, "unknown unit"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Arrange
			args := append([]string{"plan", "--target", "/mnt/bench"}, test.args...)

			// Act
			_, _, err := parse(t, args...)

			// Assert
			assert.ErrorContains(t, err, test.want)
		})
	}
}

func TestReportWritesThePage(t *testing.T) {
	// Arrange
	output := t.TempDir()

	// Act
	printed, err := run(t, "report", "--output", output, fixtureRun)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(output, reportPage)+"\n", printed)
	assert.FileExists(t, filepath.Join(output, reportPage))
	assert.FileExists(t, filepath.Join(output, "summary.csv"))
}

func TestReportNeedsOutputForSeveralRuns(t *testing.T) {
	// Act
	_, _, err := parse(t, "report", fixtureRun, fixtureRun)

	// Assert
	assert.ErrorContains(t, err, "--output is required")
}

func TestResolveBaseline(t *testing.T) {
	tests := map[string]struct {
		text string
		want int
	}{
		"position": {"2", 1},
		"label":    {"Fixture disk", 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			// Act
			got, err := resolveBaseline(test.text, []string{fixtureRun, fixtureRun})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestResolveBaselineRejectsUnknownRuns(t *testing.T) {
	for _, text := range []string{"0", "3", "Other disk"} {
		t.Run(text, func(t *testing.T) {
			// Act
			_, err := resolveBaseline(text, []string{fixtureRun, fixtureRun})

			// Assert
			assert.Error(t, err)
		})
	}
}

func TestArchiveWritesTheRunArchive(t *testing.T) {
	// Arrange
	output := filepath.Join(t.TempDir(), "fixture"+archive.Extension)

	// Act
	printed, err := run(t, "archive", "--output", output, fixtureRun)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, output+"\n", printed)
	assert.FileExists(t, output)
}

func TestArchiveNeverReplacesAFile(t *testing.T) {
	// Arrange
	output := filepath.Join(t.TempDir(), "fixture"+archive.Extension)
	_, firstErr := run(t, "archive", "--output", output, fixtureRun)
	require.NoError(t, firstErr)

	// Act
	_, err := run(t, "archive", "--output", output, fixtureRun)

	// Assert
	assert.ErrorIs(t, err, os.ErrExist)
}

func TestExportSuiteNeverOverwrites(t *testing.T) {
	// Arrange
	destination := t.TempDir()

	// Act
	_, firstErr := run(t, "export-suite", destination)
	_, secondErr := run(t, "export-suite", destination)

	// Assert
	require.NoError(t, firstErr)
	assert.FileExists(t, filepath.Join(destination, "profiles", "standard.json"))
	assert.FileExists(t, filepath.Join(destination, "jobs", "random", "randread-4k-qd32.fio"))
	assert.ErrorIs(t, secondErr, os.ErrExist)
}
