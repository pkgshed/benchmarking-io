// Package monitor samples the device under test while fio runs: the
// kernel's I/O counters from /proc/diskstats, the same source iostat
// uses, and the disk temperature from hwmon.
package monitor

import (
	"bufio"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// Sample holds device activity over one interval, iostat-style.
type Sample struct {
	// UnixMs is the wall-clock end of the interval, comparable with
	// fio's job_start.
	UnixMs           int64
	UtilPercent      float64
	ReadIOPS         float64
	WriteIOPS        float64
	ReadBytesPerSec  float64
	WriteBytesPerSec float64
	// QueueSize is the average number of requests in flight, iostat's
	// aqu-sz.
	QueueSize    float64
	ReadAwaitMs  float64
	WriteAwaitMs float64
	// TemperatureC is the hottest sensor reading, or NaN without one.
	TemperatureC float64
}

// Config selects what to sample.
type Config struct {
	// Device is the name in /proc/diskstats, for example "nvme0n1" or
	// "dm-2". Empty skips the I/O counters.
	Device string
	// TemperatureSensors are hwmon temp*_input files in millidegrees.
	TemperatureSensors []string
	Interval           time.Duration
}

// Enabled reports whether there is anything to sample.
func (c Config) Enabled() bool {
	return c.Device != "" || len(c.TemperatureSensors) > 0
}

const diskstatsPath = "/proc/diskstats"

// Run samples until ctx ends and writes one CSV row per interval to
// output.
func Run(ctx context.Context, config Config, output io.Writer) error {
	writer := csv.NewWriter(output)
	if err := writer.Write(csvHeader); err != nil {
		return fmt.Errorf("write monitor header: %w", err)
	}

	previous, err := readDeviceCounters(config.Device)
	if err != nil {
		return err
	}
	previousTime := time.Now()

	ticker := time.NewTicker(config.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			writer.Flush()
			return writer.Error()
		case now := <-ticker.C:
			current, err := readDeviceCounters(config.Device)
			if err != nil {
				return err
			}

			sample := derive(previous, current, now.Sub(previousTime))
			sample.UnixMs = now.UnixMilli()
			sample.TemperatureC = hottest(config.TemperatureSensors)

			if err := writer.Write(sample.record()); err != nil {
				return fmt.Errorf("write monitor sample: %w", err)
			}
			// Flushing every sample keeps the file complete if the run is
			// killed.
			writer.Flush()
			if err := writer.Error(); err != nil {
				return fmt.Errorf("write monitor sample: %w", err)
			}
			previous, previousTime = current, now
		}
	}
}

// counters are the cumulative fields of one /proc/diskstats line that
// the samples derive from. See the kernel's iostats documentation.
type counters struct {
	reads        uint64
	readSectors  uint64
	readMs       uint64
	writes       uint64
	writeSectors uint64
	writeMs      uint64
	ioTicksMs    uint64
	queueMs      uint64
}

func readDeviceCounters(device string) (counters, error) {
	if device == "" {
		return counters{}, nil
	}

	file, err := os.Open(diskstatsPath)
	if err != nil {
		return counters{}, fmt.Errorf("read diskstats: %w", err)
	}
	defer func() { _ = file.Close() }()
	return parseDiskstats(file, device)
}

func parseDiskstats(reader io.Reader, device string) (counters, error) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 14 || fields[2] != device {
			continue
		}

		values := make([]uint64, 11)
		for index := range values {
			value, err := strconv.ParseUint(fields[3+index], 10, 64)
			if err != nil {
				return counters{}, fmt.Errorf("parse diskstats for %s: field %d: %w", device, 4+index, err)
			}
			values[index] = value
		}
		return counters{
			reads:        values[0],
			readSectors:  values[2],
			readMs:       values[3],
			writes:       values[4],
			writeSectors: values[6],
			writeMs:      values[7],
			ioTicksMs:    values[9],
			queueMs:      values[10],
		}, nil
	}
	if err := scanner.Err(); err != nil {
		return counters{}, fmt.Errorf("read diskstats: %w", err)
	}
	return counters{}, fmt.Errorf("read diskstats: device %s not found", device)
}

// derive turns two counter snapshots into rates, the way iostat -x does.
func derive(previous, current counters, elapsed time.Duration) Sample {
	seconds := elapsed.Seconds()
	elapsedMs := seconds * 1000
	if seconds <= 0 {
		return Sample{}
	}

	reads := float64(current.reads - previous.reads)
	writes := float64(current.writes - previous.writes)
	return Sample{
		UtilPercent:      math.Min(100, float64(current.ioTicksMs-previous.ioTicksMs)/elapsedMs*100),
		ReadIOPS:         reads / seconds,
		WriteIOPS:        writes / seconds,
		ReadBytesPerSec:  float64(current.readSectors-previous.readSectors) * 512 / seconds,
		WriteBytesPerSec: float64(current.writeSectors-previous.writeSectors) * 512 / seconds,
		QueueSize:        float64(current.queueMs-previous.queueMs) / elapsedMs,
		ReadAwaitMs:      perOperation(current.readMs-previous.readMs, reads),
		WriteAwaitMs:     perOperation(current.writeMs-previous.writeMs, writes),
	}
}

func perOperation(milliseconds uint64, operations float64) float64 {
	if operations == 0 {
		return 0
	}
	return float64(milliseconds) / operations
}

// hottest returns the highest temperature in degrees Celsius among the
// sensors, or NaN when none can be read.
func hottest(sensors []string) float64 {
	result := math.NaN()
	for _, sensor := range sensors {
		data, err := os.ReadFile(sensor)
		if err != nil {
			continue
		}
		millidegrees, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
		if err != nil {
			continue
		}
		if celsius := millidegrees / 1000; math.IsNaN(result) || celsius > result {
			result = celsius
		}
	}
	return result
}
