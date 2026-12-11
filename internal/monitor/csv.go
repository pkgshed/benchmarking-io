package monitor

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
)

var csvHeader = []string{
	"unix_ms",
	"util_pct",
	"read_iops",
	"write_iops",
	"read_bytes_per_s",
	"write_bytes_per_s",
	"queue_size",
	"read_await_ms",
	"write_await_ms",
	"temperature_c",
}

func (s Sample) record() []string {
	return []string{
		strconv.FormatInt(s.UnixMs, 10),
		formatValue(s.UtilPercent),
		formatValue(s.ReadIOPS),
		formatValue(s.WriteIOPS),
		formatValue(s.ReadBytesPerSec),
		formatValue(s.WriteBytesPerSec),
		formatValue(s.QueueSize),
		formatValue(s.ReadAwaitMs),
		formatValue(s.WriteAwaitMs),
		formatValue(s.TemperatureC),
	}
}

// formatValue writes NaN as an empty cell, so spreadsheets read it as
// missing.
func formatValue(value float64) string {
	if math.IsNaN(value) {
		return ""
	}
	return strconv.FormatFloat(value, 'f', 3, 64)
}

// ReadCSV reads samples that Run wrote.
func ReadCSV(reader io.Reader) ([]Sample, error) {
	records, err := csv.NewReader(reader).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read monitor samples: %w", err)
	}
	if len(records) == 0 || !slices.Equal(records[0], csvHeader) {
		return nil, fmt.Errorf("read monitor samples: unexpected header")
	}

	samples := make([]Sample, 0, len(records)-1)
	for index, record := range records[1:] {
		sample, err := parseRecord(record)
		if err != nil {
			return nil, fmt.Errorf("read monitor samples: row %d: %w", index+2, err)
		}
		samples = append(samples, sample)
	}
	return samples, nil
}

func parseRecord(record []string) (Sample, error) {
	unixMs, err := strconv.ParseInt(record[0], 10, 64)
	if err != nil {
		return Sample{}, fmt.Errorf("unix_ms: %w", err)
	}

	values := make([]float64, len(record)-1)
	for index, text := range record[1:] {
		if text == "" {
			values[index] = math.NaN()
			continue
		}
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return Sample{}, fmt.Errorf("%s: %w", csvHeader[index+1], err)
		}
		values[index] = value
	}

	return Sample{
		UnixMs:           unixMs,
		UtilPercent:      values[0],
		ReadIOPS:         values[1],
		WriteIOPS:        values[2],
		ReadBytesPerSec:  values[3],
		WriteBytesPerSec: values[4],
		QueueSize:        values[5],
		ReadAwaitMs:      values[6],
		WriteAwaitMs:     values[7],
		TemperatureC:     values[8],
	}, nil
}
