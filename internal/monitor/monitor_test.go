package monitor

import (
	"bytes"
	"context"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openFixture(t *testing.T, name string) *os.File {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", name))
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })
	return file
}

func TestParseDiskstats(t *testing.T) {
	// Arrange
	file := openFixture(t, "diskstats")

	// Act
	got, err := parseDiskstats(file, "dm-2")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, counters{
		reads:        22396,
		readSectors:  1195298,
		readMs:       15752,
		writes:       18196,
		writeSectors: 827272,
		writeMs:      27100,
		ioTicksMs:    12828,
		queueMs:      42852,
	}, got)
}

func TestParseDiskstatsRejectsMissingDevice(t *testing.T) {
	// Arrange
	file := openFixture(t, "diskstats")

	// Act
	_, err := parseDiskstats(file, "nvme0n1")

	// Assert
	assert.ErrorContains(t, err, "nvme0n1 not found")
}

func TestDerive(t *testing.T) {
	// Arrange
	previous := counters{reads: 100, readSectors: 800, readMs: 50, writes: 10, writeSectors: 2048, writeMs: 40, ioTicksMs: 1000, queueMs: 2000}
	current := counters{reads: 1100, readSectors: 8800, readMs: 550, writes: 60, writeSectors: 4096, writeMs: 140, ioTicksMs: 1500, queueMs: 4000}

	// Act
	got := derive(previous, current, time.Second)

	// Assert
	assert.Equal(t, Sample{
		UtilPercent:      50,
		ReadIOPS:         1000,
		WriteIOPS:        50,
		ReadBytesPerSec:  8000 * 512,
		WriteBytesPerSec: 2048 * 512,
		QueueSize:        2,
		ReadAwaitMs:      0.5,
		WriteAwaitMs:     2,
	}, got)
}

func TestDeriveCapsUtilisation(t *testing.T) {
	// Act
	got := derive(counters{ioTicksMs: 0}, counters{ioTicksMs: 1100}, time.Second)

	// Assert
	assert.InDelta(t, 100, got.UtilPercent, 0)
}

func TestHottest(t *testing.T) {
	// Arrange
	directory := t.TempDir()
	cool := filepath.Join(directory, "temp1_input")
	hot := filepath.Join(directory, "temp2_input")
	require.NoError(t, os.WriteFile(cool, []byte("38850\n"), 0o644))
	require.NoError(t, os.WriteFile(hot, []byte("71000\n"), 0o644))

	// Act
	withSensors := hottest([]string{cool, hot, filepath.Join(directory, "missing")})
	withoutSensors := hottest(nil)

	// Assert
	assert.InDelta(t, 71, withSensors, 0)
	assert.True(t, math.IsNaN(withoutSensors))
}

func TestReadCSV(t *testing.T) {
	// Arrange
	file := openFixture(t, "samples.csv")

	// Act
	samples, err := ReadCSV(file)

	// Assert
	require.NoError(t, err)
	require.Len(t, samples, 2)
	assert.Equal(t, Sample{UnixMs: 1000, UtilPercent: 99.5, ReadIOPS: 1234.5, QueueSize: 31.2, TemperatureC: 45}, samples[0])
	assert.InDelta(t, 3e9, samples[1].WriteBytesPerSec, 0)
	assert.True(t, math.IsNaN(samples[1].TemperatureC), "an empty cell reads as NaN")
}

func TestReadCSVRejectsUnknownHeader(t *testing.T) {
	// Act
	_, err := ReadCSV(bytes.NewBufferString("time,util\n1,2\n"))

	// Assert
	assert.ErrorContains(t, err, "unexpected header")
}

func TestRunWritesSamplesUntilCancelled(t *testing.T) {
	// Arrange
	sensor := filepath.Join(t.TempDir(), "temp1_input")
	require.NoError(t, os.WriteFile(sensor, []byte("40000\n"), 0o644))
	ctx, cancel := context.WithTimeout(t.Context(), 70*time.Millisecond)
	defer cancel()
	var output bytes.Buffer
	config := Config{TemperatureSensors: []string{sensor}, Interval: 20 * time.Millisecond}

	// Act
	err := Run(ctx, config, &output)

	// Assert
	require.NoError(t, err)
	samples, err := ReadCSV(&output)
	require.NoError(t, err)
	require.NotEmpty(t, samples)
	assert.InDelta(t, 40, samples[0].TemperatureC, 0)
}
