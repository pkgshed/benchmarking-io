// Package units parses and formats the quantities that diskbench deals
// with: byte sizes, throughput, IOPS and latency.
//
// Sizes are always handed to fio as exact byte counts. fio's own suffix
// handling depends on its kb_base option, and in its default mode "KiB"
// means 1000 bytes, so passing suffixed strings through would be ambiguous.
package units

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Bytes is a size in bytes.
type Bytes int64

var byteSuffixes = map[string]int64{
	"":    1,
	"B":   1,
	"K":   1 << 10,
	"KIB": 1 << 10,
	"M":   1 << 20,
	"MIB": 1 << 20,
	"G":   1 << 30,
	"GIB": 1 << 30,
	"T":   1 << 40,
	"TIB": 1 << 40,
	"KB":  1e3,
	"MB":  1e6,
	"GB":  1e9,
	"TB":  1e12,
}

// ParseBytes parses a size such as "16GiB", "500GB" or "4096".
//
// IEC suffixes (KiB, MiB, GiB, TiB) and bare letters (K, M, G, T) are
// powers of two, as in fio and dd. SI suffixes (kB, MB, GB, TB) are powers
// of ten, as on drive labels. Suffixes are case-insensitive.
func ParseBytes(text string) (Bytes, error) {
	trimmed := strings.TrimSpace(text)
	numberEnd := strings.IndexFunc(trimmed, func(r rune) bool {
		return !unicode.IsDigit(r) && r != '.'
	})
	if numberEnd == -1 {
		numberEnd = len(trimmed)
	}

	number, suffix := trimmed[:numberEnd], strings.TrimSpace(trimmed[numberEnd:])
	multiplier, known := byteSuffixes[strings.ToUpper(suffix)]
	if !known {
		return 0, fmt.Errorf("parse size %q: unknown unit %q", text, suffix)
	}

	value, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return 0, fmt.Errorf("parse size %q: %w", text, err)
	}

	size := value * float64(multiplier)
	if size <= 0 || size > math.MaxInt64 {
		return 0, fmt.Errorf("parse size %q: out of range", text)
	}
	return Bytes(math.Round(size)), nil
}

// UnmarshalText implements encoding.TextUnmarshaler with ParseBytes, so
// sizes parse from command-line flags.
func (b *Bytes) UnmarshalText(text []byte) error {
	parsed, err := ParseBytes(string(text))
	if err != nil {
		return err
	}
	*b = parsed
	return nil
}

// String formats the size with the largest binary unit that keeps the
// value at or above one, for example "16 GiB" or "1.5 MiB".
func (b Bytes) String() string {
	units := []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	value := float64(b)
	unit := 0
	for value >= 1024 && unit < len(units)-1 {
		value /= 1024
		unit++
	}
	return trimFloat(value, 2) + " " + units[unit]
}

// FormatBandwidth formats bytes per second in decimal megabytes or
// gigabytes per second, the units drive specifications use.
func FormatBandwidth(bytesPerSecond float64) string {
	megabytes := bytesPerSecond / 1e6
	if megabytes >= 1000 {
		return trimFloat(megabytes/1000, 2) + " GB/s"
	}
	return trimFloat(megabytes, significantDecimals(megabytes)) + " MB/s"
}

// FormatIOPS formats an operation rate with a k or M suffix.
func FormatIOPS(iops float64) string {
	switch {
	case iops >= 1e6:
		return trimFloat(iops/1e6, 2) + "M IOPS"
	case iops >= 1e3:
		return trimFloat(iops/1e3, 1) + "k IOPS"
	default:
		return trimFloat(iops, significantDecimals(iops)) + " IOPS"
	}
}

// FormatLatency formats a latency given in nanoseconds in the unit that
// keeps three significant digits readable.
func FormatLatency(nanoseconds float64) string {
	switch {
	case nanoseconds >= 1e9:
		return trimFloat(nanoseconds/1e9, 2) + " s"
	case nanoseconds >= 1e6:
		return trimFloat(nanoseconds/1e6, significantDecimals(nanoseconds/1e6)) + " ms"
	case nanoseconds >= 1e3:
		return trimFloat(nanoseconds/1e3, significantDecimals(nanoseconds/1e3)) + " µs"
	default:
		return trimFloat(nanoseconds, 0) + " ns"
	}
}

// FormatDuration formats a duration as hours, minutes and seconds without
// sub-second noise, for example "1h05m" or "45s".
func FormatDuration(duration time.Duration) string {
	seconds := int64(duration.Round(time.Second).Seconds())
	hours, minutes := seconds/3600, (seconds%3600)/60
	seconds %= 60

	switch {
	case hours > 0:
		return fmt.Sprintf("%dh%02dm", hours, minutes)
	case minutes > 0:
		return fmt.Sprintf("%dm%02ds", minutes, seconds)
	default:
		return fmt.Sprintf("%ds", seconds)
	}
}

// significantDecimals returns how many decimals keep about three
// significant digits for values between 1 and 1000.
func significantDecimals(value float64) int {
	switch {
	case value >= 100:
		return 0
	case value >= 10:
		return 1
	default:
		return 2
	}
}

func trimFloat(value float64, decimals int) string {
	text := strconv.FormatFloat(value, 'f', decimals, 64)
	if strings.Contains(text, ".") {
		text = strings.TrimRight(strings.TrimRight(text, "0"), ".")
	}
	return text
}
