package runner

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/pkgshed/benchmarking-io/internal/manifest"
	"github.com/pkgshed/benchmarking-io/internal/smart"
	"github.com/pkgshed/benchmarking-io/internal/target"
)

// smartctlTimeout bounds one smartctl call; a sleeping HDD may need a
// few seconds to spin up.
const smartctlTimeout = 60 * time.Second

// healthRecorder stores smartctl snapshots of the target's disks.
type healthRecorder struct {
	smartctlPath string
	runDir       string
	logger       *slog.Logger
}

// before snapshots every disk and returns the health records, or a
// note when snapshots are not possible at all.
func (h healthRecorder) before(ctx context.Context, inspected target.Target) ([]manifest.Health, []string) {
	switch {
	case h.smartctlPath == "":
		return nil, []string{"smartctl was not found or is disabled, so drive health was not recorded."}
	case inspected.Device == nil:
		return nil, []string{"No local block device backs the target, so drive health was not recorded."}
	}

	var records []manifest.Health
	for _, disk := range inspected.Device.Disks {
		record := manifest.Health{Disk: disk.Name}
		record.Before, record.Error = h.capture(ctx, disk.Name, "before")
		records = append(records, record)
	}
	return records, nil
}

// after snapshots the disks whose before snapshot succeeded.
func (h healthRecorder) after(ctx context.Context, records []manifest.Health) []manifest.Health {
	for index := range records {
		record := &records[index]
		if record.Before == "" {
			continue
		}
		record.After, record.Error = h.capture(ctx, record.Disk, "after")
	}
	return records
}

// capture stores one snapshot and returns its path relative to the run
// directory, or an error message.
func (h healthRecorder) capture(ctx context.Context, disk, moment string) (string, string) {
	ctx, cancel := context.WithTimeout(ctx, smartctlTimeout)
	defer cancel()

	output, err := smart.Capture(ctx, h.smartctlPath, disk)
	if err != nil {
		h.logger.Warn("drive health snapshot failed", "disk", disk, "moment", moment, "error", err)
		return "", err.Error()
	}

	relativePath := filepath.Join(manifest.SmartDir, fmt.Sprintf("%s.%s.json", disk, moment))
	absolutePath := filepath.Join(h.runDir, relativePath)
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		return "", err.Error()
	}
	if err := os.WriteFile(absolutePath, output, 0o644); err != nil {
		return "", err.Error()
	}
	return filepath.ToSlash(relativePath), ""
}
