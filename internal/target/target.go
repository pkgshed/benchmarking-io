// Package target inspects where a benchmark writes: a directory on a
// filesystem, or a raw block device. It resolves the physical disks behind
// the target and refuses unsafe targets.
package target

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/pkgshed/benchmarking-io/internal/units"
)

// Kind says whether jobs write to a file or to a raw device.
type Kind string

const (
	Filesystem  Kind = "filesystem"
	BlockDevice Kind = "block-device"
)

// File and directory names used inside a filesystem target.
const (
	DataFileName = "diskbench.data"
	MetaDirName  = "diskbench.meta"
)

// metadataReserve is kept free on a filesystem target for the files the
// metadata jobs create.
const metadataReserve = units.Bytes(1 << 30)

// Target is an inspected benchmark target.
type Target struct {
	Kind Kind `json:"kind"`
	// Path is the directory or device the user named, with symlinks
	// resolved.
	Path string `json:"path"`
	// DataPath is the file or device fio reads and writes.
	DataPath string `json:"data_path"`
	// MetaDir is where metadata jobs create files. It is empty for
	// block devices.
	MetaDir string `json:"meta_dir,omitempty"`
	Mount   *Mount `json:"mount,omitempty"`
	// Device is nil when no local block device backs the target, as on
	// tmpfs, ZFS or NFS.
	Device *Device `json:"device,omitempty"`
	// CapacityBytes is the free space of a filesystem, including the
	// existing data file, or the size of a block device.
	CapacityBytes int64 `json:"capacity_bytes"`
}

const (
	sysfsRoot     = "/sys"
	mountInfoPath = "/proc/self/mountinfo"
)

// Inspect examines path, which must be a directory or a block device.
func Inspect(path string) (Target, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return Target{}, fmt.Errorf("inspect target: %w", err)
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return Target{}, fmt.Errorf("inspect target: %w", err)
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return Target{}, fmt.Errorf("inspect target: %w", err)
	}

	system := sysfs{files: os.DirFS(sysfsRoot), root: sysfsRoot}
	switch mode := info.Mode(); {
	case mode.IsDir():
		return inspectDirectory(resolved, system)
	case mode&os.ModeDevice != 0 && mode&os.ModeCharDevice == 0:
		return inspectBlockDevice(resolved, info, system)
	default:
		return Target{}, fmt.Errorf("inspect target %s: want a directory or a block device", path)
	}
}

func inspectDirectory(directory string, system sysfs) (Target, error) {
	file, err := os.Open(mountInfoPath)
	if err != nil {
		return Target{}, fmt.Errorf("inspect target: %w", err)
	}
	defer func() { _ = file.Close() }()

	mounts, err := parseMountInfo(file)
	if err != nil {
		return Target{}, fmt.Errorf("inspect target: %w", err)
	}
	mount, found := mountOf(mounts, directory)
	if !found {
		return Target{}, fmt.Errorf("inspect target %s: no mount contains it", directory)
	}

	dataPath := filepath.Join(directory, DataFileName)
	capacity, err := freeSpace(directory, dataPath)
	if err != nil {
		return Target{}, err
	}

	return Target{
		Kind:          Filesystem,
		Path:          directory,
		DataPath:      dataPath,
		MetaDir:       filepath.Join(directory, MetaDirName),
		Mount:         &mount,
		Device:        resolveMountDevice(mount, system),
		CapacityBytes: capacity,
	}, nil
}

// resolveMountDevice finds the block device behind a mount. Filesystems
// such as btrfs report an anonymous device number, so the mount source
// is tried next. Without a local block device the result is nil.
func resolveMountDevice(mount Mount, system sysfs) *Device {
	major, minor := mount.Major, mount.Minor
	if major == 0 {
		info, err := os.Stat(mount.Source)
		if err != nil {
			return nil
		}
		stat, isUnix := info.Sys().(*syscall.Stat_t)
		if !isUnix || info.Mode()&os.ModeDevice == 0 {
			return nil
		}
		major, minor = deviceMajor(stat.Rdev), deviceMinor(stat.Rdev)
	}

	device, err := system.resolveDevice(major, minor)
	if err != nil {
		return nil
	}
	return device
}

// freeSpace returns the space available for the data file: the free
// space of the filesystem plus what an existing data file already uses.
func freeSpace(directory, dataPath string) (int64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(directory, &stat); err != nil {
		return 0, fmt.Errorf("inspect target %s: statfs: %w", directory, err)
	}
	free := int64(stat.Bavail) * stat.Bsize

	info, err := os.Stat(dataPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return free, nil
	case err != nil:
		return 0, fmt.Errorf("inspect target %s: %w", dataPath, err)
	}
	return free + info.Size(), nil
}

func inspectBlockDevice(devicePath string, info os.FileInfo, system sysfs) (Target, error) {
	stat, isUnix := info.Sys().(*syscall.Stat_t)
	if !isUnix {
		return Target{}, fmt.Errorf("inspect target %s: no device number", devicePath)
	}

	major, minor := deviceMajor(stat.Rdev), deviceMinor(stat.Rdev)
	device, err := system.resolveDevice(major, minor)
	if err != nil {
		return Target{}, fmt.Errorf("inspect target: %w", err)
	}
	size, err := system.diskSize(device.Name)
	if err != nil {
		return Target{}, fmt.Errorf("inspect target: %w", err)
	}

	return Target{
		Kind:          BlockDevice,
		Path:          devicePath,
		DataPath:      devicePath,
		Device:        device,
		CapacityBytes: size,
	}, nil
}

// CheckUsable refuses targets that cannot hold the working set, and raw
// devices unless confirmDevice names the same device. A device that is
// mounted, part of a RAID or LVM stack, or used as swap is refused too.
func (t Target) CheckUsable(size units.Bytes, confirmDevice string) error {
	switch t.Kind {
	case Filesystem:
		return t.checkFilesystem(size)
	case BlockDevice:
		return t.checkBlockDevice(size, confirmDevice)
	}
	return fmt.Errorf("check target: unknown kind %q", t.Kind)
}

func (t Target) checkFilesystem(size units.Bytes) error {
	needed := int64(size + metadataReserve)
	if needed > t.CapacityBytes {
		return fmt.Errorf("check target %s: working set %s plus %s reserve exceeds %s available",
			t.Path, size, metadataReserve, units.Bytes(t.CapacityBytes))
	}
	return nil
}

func (t Target) checkBlockDevice(size units.Bytes, confirmDevice string) error {
	if !t.confirms(confirmDevice) {
		return fmt.Errorf("check target %s: benchmarking a raw device overwrites its data; pass --destroy-data %s to confirm",
			t.Path, t.Path)
	}
	if int64(size) > t.CapacityBytes {
		return fmt.Errorf("check target %s: working set %s exceeds device size %s",
			t.Path, size, units.Bytes(t.CapacityBytes))
	}
	return checkNotInUse(t.Path)
}

func (t Target) confirms(confirmDevice string) bool {
	if confirmDevice == "" {
		return false
	}
	resolved, err := filepath.EvalSymlinks(confirmDevice)
	if err != nil {
		return false
	}
	return resolved == t.Path
}

// checkNotInUse opens the device exclusively. Linux refuses that with
// EBUSY while a filesystem, device mapper, md, swap or another exclusive
// opener holds the device or one of its partitions.
func checkNotInUse(devicePath string) error {
	switch descriptor, err := syscall.Open(devicePath, syscall.O_RDONLY|syscall.O_EXCL|syscall.O_CLOEXEC, 0); {
	case errors.Is(err, syscall.EBUSY):
		return fmt.Errorf("check target %s: device is in use (mounted, swap, or part of LVM or RAID)", devicePath)
	case err != nil:
		return fmt.Errorf("check target %s: open: %w", devicePath, err)
	default:
		return syscall.Close(descriptor)
	}
}

// deviceMajor and deviceMinor decode a Linux dev_t, as the glibc
// gnu_dev_major and gnu_dev_minor macros do.
func deviceMajor(device uint64) uint32 {
	return uint32(((device >> 8) & 0xfff) | ((device >> 32) &^ 0xfff))
}

func deviceMinor(device uint64) uint32 {
	return uint32((device & 0xff) | ((device >> 12) &^ 0xff))
}
