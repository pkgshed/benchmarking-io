package units

import (
	"testing"
	"time"
)

func TestParseBytes(t *testing.T) {
	tests := []struct {
		input string
		want  Bytes
	}{
		{"4096", 4096},
		{"4k", 4 << 10},
		{"16GiB", 16 << 30},
		{"16 gib", 16 << 30},
		{"1.5G", 3 << 29},
		{"500GB", 500e9},
		{"2T", 2 << 40},
		{"1kB", 1000},
	}
	for _, test := range tests {
		got, err := ParseBytes(test.input)
		if err != nil {
			t.Errorf("ParseBytes(%q) returned error: %v", test.input, err)
			continue
		}
		if got != test.want {
			t.Errorf("ParseBytes(%q) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestParseBytesRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "GiB", "16XB", "-1G", "0", "1.2.3G"} {
		if got, err := ParseBytes(input); err == nil {
			t.Errorf("ParseBytes(%q) = %d, want an error", input, got)
		}
	}
}

func TestBytesString(t *testing.T) {
	tests := map[Bytes]string{
		512:       "512 B",
		1536:      "1.5 KiB",
		16 << 30:  "16 GiB",
		(1 << 40): "1 TiB",
		1e12:      "931.32 GiB",
	}
	for input, want := range tests {
		if got := input.String(); got != want {
			t.Errorf("Bytes(%d).String() = %q, want %q", int64(input), got, want)
		}
	}
}

func TestFormatters(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"bandwidth MB/s", FormatBandwidth(512.4e6), "512 MB/s"},
		{"bandwidth GB/s", FormatBandwidth(3_512e6), "3.51 GB/s"},
		{"iops plain", FormatIOPS(812), "812 IOPS"},
		{"iops kilo", FormatIOPS(245_320), "245.3k IOPS"},
		{"iops mega", FormatIOPS(1_250_000), "1.25M IOPS"},
		{"latency ns", FormatLatency(850), "850 ns"},
		{"latency us", FormatLatency(85_230), "85.2 µs"},
		{"latency ms", FormatLatency(1_234_000), "1.23 ms"},
		{"duration seconds", FormatDuration(45 * time.Second), "45s"},
		{"duration minutes", FormatDuration(5*time.Minute + 3*time.Second), "5m03s"},
		{"duration hours", FormatDuration(65 * time.Minute), "1h05m"},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, test.got, test.want)
		}
	}
}
