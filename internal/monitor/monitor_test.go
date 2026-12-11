package monitor

import (
	"bytes"
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const diskstats = `   8       0 sda 24334 19829 2656089 13797 5416 16671 1256465 12845 0 11828 29657 0 0 0 0 1026 3014
 254       2 dm-2 22396 0 1195298 15752 18196 0 827272 27100 3 12828 42852 0 0 0 0 0 0
`

func TestParseDiskstats(t *testing.T) {
	got, err := parseDiskstats(strings.NewReader(diskstats), "dm-2")
	if err != nil {
		t.Fatalf("parseDiskstats returned error: %v", err)
	}
	want := counters{
		reads:        22396,
		readSectors:  1195298,
		readMs:       15752,
		writes:       18196,
		writeSectors: 827272,
		writeMs:      27100,
		ioTicksMs:    12828,
		queueMs:      42852,
	}
	if got != want {
		t.Errorf("counters = %+v, want %+v", got, want)
	}

	if _, err := parseDiskstats(strings.NewReader(diskstats), "nvme0n1"); err == nil {
		t.Error("parseDiskstats for a missing device succeeded, want an error")
	}
}

func TestDerive(t *testing.T) {
	previous := counters{reads: 100, readSectors: 800, readMs: 50, writes: 10, writeSectors: 2048, writeMs: 40, ioTicksMs: 1000, queueMs: 2000}
	current := counters{reads: 1100, readSectors: 8800, readMs: 550, writes: 60, writeSectors: 4096, writeMs: 140, ioTicksMs: 1500, queueMs: 4000}

	got := derive(previous, current, time.Second)
	want := Sample{
		UtilPercent:      50,
		ReadIOPS:         1000,
		WriteIOPS:        50,
		ReadBytesPerSec:  8000 * 512,
		WriteBytesPerSec: 2048 * 512,
		QueueSize:        2,
		ReadAwaitMs:      0.5,
		WriteAwaitMs:     2,
	}
	if got != want {
		t.Errorf("derive = %+v, want %+v", got, want)
	}
}

func TestDeriveCapsUtilisation(t *testing.T) {
	got := derive(counters{ioTicksMs: 0}, counters{ioTicksMs: 1100}, time.Second)
	if got.UtilPercent != 100 {
		t.Errorf("util = %v, want the 100 %% cap", got.UtilPercent)
	}
}

func TestHottest(t *testing.T) {
	directory := t.TempDir()
	cool := filepath.Join(directory, "temp1_input")
	hot := filepath.Join(directory, "temp2_input")
	if err := os.WriteFile(cool, []byte("38850\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hot, []byte("71000\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := hottest([]string{cool, hot, filepath.Join(directory, "missing")}); got != 71 {
		t.Errorf("hottest = %v, want 71", got)
	}
	if got := hottest(nil); !math.IsNaN(got) {
		t.Errorf("hottest without sensors = %v, want NaN", got)
	}
}

func TestCSVRoundTrip(t *testing.T) {
	samples := []Sample{
		{UnixMs: 1000, UtilPercent: 99.5, ReadIOPS: 1234.5, QueueSize: 31.2, TemperatureC: 45},
		{UnixMs: 2000, UtilPercent: 12, WriteBytesPerSec: 3e9, TemperatureC: math.NaN()},
	}

	var buffer bytes.Buffer
	buffer.WriteString(strings.Join(csvHeader, ",") + "\n")
	for _, sample := range samples {
		buffer.WriteString(strings.Join(sample.record(), ",") + "\n")
	}

	got, err := ReadCSV(&buffer)
	if err != nil {
		t.Fatalf("ReadCSV returned error: %v", err)
	}
	if len(got) != 2 || got[0] != samples[0] || got[1].WriteBytesPerSec != 3e9 || !math.IsNaN(got[1].TemperatureC) {
		t.Errorf("round trip = %+v, want %+v", got, samples)
	}
}

func TestRunWritesSamplesUntilCancelled(t *testing.T) {
	directory := t.TempDir()
	sensor := filepath.Join(directory, "temp1_input")
	if err := os.WriteFile(sensor, []byte("40000\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 70*time.Millisecond)
	defer cancel()

	var output bytes.Buffer
	config := Config{TemperatureSensors: []string{sensor}, Interval: 20 * time.Millisecond}
	if err := Run(ctx, config, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	samples, err := ReadCSV(&output)
	if err != nil {
		t.Fatalf("ReadCSV returned error: %v", err)
	}
	if len(samples) == 0 || samples[0].TemperatureC != 40 {
		t.Errorf("samples = %+v, want at least one at 40 °C", samples)
	}
}
