package units

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		t.Run(test.input, func(t *testing.T) {
			// Act
			got, err := ParseBytes(test.input)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestParseBytesRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{"", "GiB", "16XB", "-1G", "0", "1.2.3G"} {
		t.Run(input, func(t *testing.T) {
			// Act
			_, err := ParseBytes(input)

			// Assert
			assert.Error(t, err)
		})
	}
}

func TestBytesUnmarshalText(t *testing.T) {
	// Arrange
	var size Bytes

	// Act
	err := size.UnmarshalText([]byte("32GiB"))

	// Assert
	require.NoError(t, err)
	assert.Equal(t, Bytes(32<<30), size)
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
		t.Run(want, func(t *testing.T) {
			// Act
			got := input.String()

			// Assert
			assert.Equal(t, want, got)
		})
	}
}

func TestFormatters(t *testing.T) {
	tests := []struct {
		name   string
		format func() string
		want   string
	}{
		{"bandwidth MB/s", func() string { return FormatBandwidth(512.4e6) }, "512 MB/s"},
		{"bandwidth GB/s", func() string { return FormatBandwidth(3_512e6) }, "3.51 GB/s"},
		{"iops plain", func() string { return FormatIOPS(812) }, "812 IOPS"},
		{"iops kilo", func() string { return FormatIOPS(245_320) }, "245.3k IOPS"},
		{"iops mega", func() string { return FormatIOPS(1_250_000) }, "1.25M IOPS"},
		{"latency ns", func() string { return FormatLatency(850) }, "850 ns"},
		{"latency us", func() string { return FormatLatency(85_230) }, "85.2 µs"},
		{"latency ms", func() string { return FormatLatency(1_234_000) }, "1.23 ms"},
		{"duration seconds", func() string { return FormatDuration(45 * time.Second) }, "45s"},
		{"duration minutes", func() string { return FormatDuration(5*time.Minute + 3*time.Second) }, "5m03s"},
		{"duration hours", func() string { return FormatDuration(65 * time.Minute) }, "1h05m"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Act
			got := test.format()

			// Assert
			assert.Equal(t, test.want, got)
		})
	}
}
