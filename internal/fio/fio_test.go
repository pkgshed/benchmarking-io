package fio

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// The testdata files come from a real fio 3.41 run of a job file with a
// mixed reader group, a concurrent two-clone writer group and a stonewalled
// fdatasync group. A warning line was added in front of the JSON.

func loadOutput(t *testing.T) Output {
	t.Helper()
	data, err := os.ReadFile("testdata/output.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	output, err := ParseOutput(data)
	if err != nil {
		t.Fatalf("ParseOutput returned error: %v", err)
	}
	return output
}

func TestParseOutput(t *testing.T) {
	output := loadOutput(t)

	if !strings.HasPrefix(output.Version, "fio-") {
		t.Errorf("version = %q", output.Version)
	}
	if len(output.Jobs) != 3 {
		t.Fatalf("jobs = %d, want 3", len(output.Jobs))
	}

	reader, writer, wal := output.Jobs[0], output.Jobs[1], output.Jobs[2]
	if reader.Name != "reader" || writer.GroupID != 1 || wal.GroupID != 2 {
		t.Errorf("names and groups = %s/%d, %s/%d, %s/%d",
			reader.Name, reader.GroupID, writer.Name, writer.GroupID, wal.Name, wal.GroupID)
	}
	if reader.StartMs == 0 || wal.StartMs <= reader.StartMs {
		t.Errorf("job starts = %d, %d; want the stonewalled group to start later", reader.StartMs, wal.StartMs)
	}
	if reader.Read.TotalIOs == 0 || reader.Write.TotalIOs == 0 || reader.Read.IOPS <= 0 {
		t.Errorf("reader directions = %+v, %+v", reader.Read, reader.Write)
	}
	if wal.Sync.Latency.Samples == 0 {
		t.Error("wal group has no sync latency samples")
	}
	if output.GlobalOptions["size"] != "32M" {
		t.Errorf("global size option = %q", output.GlobalOptions["size"])
	}
}

func TestParseOutputRejectsGarbage(t *testing.T) {
	for _, input := range []string{"", "fio: error\n", "{\"jobs\": []}"} {
		if _, err := ParseOutput([]byte(input)); err == nil {
			t.Errorf("ParseOutput(%q) succeeded, want an error", input)
		}
	}
}

// TestPercentilesMatchFio checks the histogram maths against the
// percentiles fio itself printed for the same distributions.
func TestPercentilesMatchFio(t *testing.T) {
	output := loadOutput(t)
	distributions := map[string]LatencyResult{
		"reader read":  output.Jobs[0].Read.CompletionLatency,
		"reader write": output.Jobs[0].Write.CompletionLatency,
		"writer write": output.Jobs[1].Write.CompletionLatency,
		"wal sync":     output.Jobs[2].Sync.Latency,
	}

	for name, latency := range distributions {
		histogram, err := latency.Histogram()
		if err != nil {
			t.Fatalf("%s: Histogram returned error: %v", name, err)
		}
		if histogram.Total() != uint64(latency.Samples) {
			t.Errorf("%s: histogram holds %d samples, fio counted %d", name, histogram.Total(), latency.Samples)
		}

		for key, want := range latency.Percentiles {
			percent, err := strconv.ParseFloat(key, 64)
			if err != nil {
				t.Fatalf("%s: bad percentile key %q", name, key)
			}
			if got := histogram.Percentile(percent); got != want {
				t.Errorf("%s: p%v = %v, fio says %v", name, percent, got, want)
			}
		}
	}
}

func TestBucketValuesMatchFioBins(t *testing.T) {
	known := map[float64]bool{}
	for index := range HistogramBuckets {
		known[BucketValue(index)] = true
	}

	output := loadOutput(t)
	for key := range output.Jobs[0].Read.CompletionLatency.Bins {
		value, err := strconv.ParseFloat(key, 64)
		if err != nil {
			t.Fatalf("bad bin key %q", key)
		}
		if !known[value] {
			t.Errorf("fio bin %v is not a bucket value", value)
		}
	}
}

func TestBucketValue(t *testing.T) {
	tests := map[int]float64{
		0:   0,
		127: 127,
		128: 129,  // group 2: width 2, middle of [128, 130)
		191: 255,  // last bucket of group 2: middle of [254, 256)
		192: 258,  // group 3: width 4, middle of [256, 260)
		256: 516,  // group 4: width 8, middle of [512, 520)
		320: 1032, // group 5: width 16, middle of [1024, 1040)
	}
	for index, want := range tests {
		if got := BucketValue(index); got != want {
			t.Errorf("BucketValue(%d) = %v, want %v", index, got, want)
		}
	}
}

func TestCoarseBucketValue(t *testing.T) {
	// Coarseness 1 merges buckets 256 and 257, covering [512, 528).
	if got := coarseBucketValue(128, 1); got != 520 {
		t.Errorf("coarseBucketValue(128, 1) = %v, want 520", got)
	}
	if got := coarseBucketValue(256, 0); got != BucketValue(256) {
		t.Errorf("coarseness 0 must match BucketValue, got %v", got)
	}
}

func TestParseLog(t *testing.T) {
	file, err := os.Open("testdata/bw.log")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer file.Close()

	samples, err := ParseLog(file)
	if err != nil {
		t.Fatalf("ParseLog returned error: %v", err)
	}
	want := []Sample{
		{TimeMs: 1068, Value: 188026, Direction: DirectionRead},
		{TimeMs: 1068, Value: 80561, Direction: DirectionWrite},
		{TimeMs: 2068, Value: 171152, Direction: DirectionRead},
		{TimeMs: 2068, Value: 73044, Direction: DirectionWrite},
	}
	if len(samples) != len(want) {
		t.Fatalf("samples = %+v, want %+v", samples, want)
	}
	for index := range want {
		if samples[index] != want[index] {
			t.Errorf("sample %d = %+v, want %+v", index, samples[index], want[index])
		}
	}
}

func TestParseLogRejectsMalformedLines(t *testing.T) {
	for _, input := range []string{"1000, 5\n", "x, 5, 0\n", "1000, y, 0\n"} {
		if _, err := ParseLog(strings.NewReader(input)); err == nil {
			t.Errorf("ParseLog(%q) succeeded, want an error", input)
		}
	}
}

func TestParseHistogramLog(t *testing.T) {
	file, err := os.Open("testdata/clat_hist.log")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer file.Close()

	samples, err := ParseHistogramLog(file)
	if err != nil {
		t.Fatalf("ParseHistogramLog returned error: %v", err)
	}
	// fio writes no line for the final, partial interval, so this 2 s
	// run logged only its first second, once per direction.
	if len(samples) != 2 {
		t.Fatalf("samples = %d, want 2", len(samples))
	}
	if samples[0].TimeMs != 1001 || samples[0].Direction != DirectionRead || samples[1].Direction != DirectionWrite {
		t.Errorf("samples = %d/%d, %d/%d", samples[0].TimeMs, samples[0].Direction, samples[1].TimeMs, samples[1].Direction)
	}

	output := loadOutput(t)
	var reads []Histogram
	for _, sample := range samples {
		if sample.Direction == DirectionRead {
			reads = append(reads, sample.Histogram)
		}
	}

	// The logged second holds about half of the reads of the 2 s run.
	merged := Merge(reads...)
	logged, counted := float64(merged.Total()), float64(output.Jobs[0].Read.TotalIOs)
	if logged > counted || logged < 0.4*counted {
		t.Errorf("histogram log holds %v reads, fio counted %v", logged, counted)
	}

	median, fioMedian := merged.Percentile(50), output.Jobs[0].Read.CompletionLatency.Percentiles["50.000000"]
	if math.Abs(median-fioMedian)/fioMedian > 0.1 {
		t.Errorf("median from log = %v, fio says %v", median, fioMedian)
	}
}

func TestHistogramMathOnEmptyInput(t *testing.T) {
	var empty Histogram
	if empty.Percentile(99) != 0 || empty.Mean() != 0 || empty.Total() != 0 {
		t.Error("empty histogram must report zeros")
	}
	if _, err := (LatencyResult{Samples: 5}).Histogram(); err == nil {
		t.Error("Histogram without bins succeeded, want an error about json+")
	}
}
