package target

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Disk describes a whole physical disk as sysfs reports it.
type Disk struct {
	Name              string `json:"name"`
	Model             string `json:"model,omitempty"`
	Firmware          string `json:"firmware,omitempty"`
	Transport         string `json:"transport,omitempty"`
	SizeBytes         int64  `json:"size_bytes"`
	Rotational        bool   `json:"rotational"`
	LogicalBlockSize  int    `json:"logical_block_size"`
	PhysicalBlockSize int    `json:"physical_block_size"`
	Scheduler         string `json:"scheduler,omitempty"`
	WriteCache        string `json:"write_cache,omitempty"`
	DiscardMaxBytes   int64  `json:"discard_max_bytes"`
	// TemperatureSensor is the absolute path of the disk's hwmon
	// temperature input, when the kernel driver provides one.
	TemperatureSensor string `json:"temperature_sensor,omitempty"`
}

// Device is the block device that fio's I/O enters, with the physical
// disks it ends up on. For LVM, dm-crypt or md RAID, Name is the virtual
// device and Disks are the members below it.
type Device struct {
	Name  string `json:"name"`
	Disks []Disk `json:"disks"`
}

// sysfs reads block device facts from a tree laid out like /sys.
type sysfs struct {
	files fs.FS
	// root is the absolute location of files, used to report paths
	// that other components open directly.
	root string
}

// resolveDevice finds the device with the given number and the physical
// disks below it.
func (s sysfs) resolveDevice(major, minor uint32) (*Device, error) {
	devicePath, err := s.followLink(path.Join("dev/block", fmt.Sprintf("%d:%d", major, minor)))
	if err != nil {
		return nil, fmt.Errorf("resolve block device %d:%d: %w", major, minor, err)
	}

	diskPaths, err := s.physicalDisks(devicePath, map[string]bool{})
	if err != nil {
		return nil, err
	}

	device := &Device{Name: path.Base(devicePath)}
	for _, diskPath := range diskPaths {
		device.Disks = append(device.Disks, s.describeDisk(diskPath))
	}
	return device, nil
}

// physicalDisks walks down a device stack to the whole disks at its
// bottom. LVM volumes, dm-crypt mappings and md RAIDs are built on
// member devices. Disks and partitions have no members and end the walk.
func (s sysfs) physicalDisks(devicePath string, visited map[string]bool) ([]string, error) {
	if visited[devicePath] {
		return nil, nil
	}
	visited[devicePath] = true

	members, err := s.members(path.Base(devicePath))
	if err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return []string{s.wholeDisk(devicePath)}, nil
	}

	var disks []string
	for _, memberPath := range members {
		below, err := s.physicalDisks(memberPath, visited)
		if err != nil {
			return nil, err
		}
		disks = append(disks, below...)
	}
	slices.Sort(disks)
	return slices.Compact(disks), nil
}

// members returns the paths of the block devices that the named device
// is built on. The kernel lists a device in the holders directory of
// each member, so the members are the block devices whose holders
// include the name.
func (s sysfs) members(name string) ([]string, error) {
	entries, err := fs.ReadDir(s.files, "class/block")
	if err != nil {
		return nil, fmt.Errorf("list block devices: %w", err)
	}

	var members []string
	for _, entry := range entries {
		candidatePath, err := s.followLink(path.Join("class/block", entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("resolve block device %s: %w", entry.Name(), err)
		}
		isMember, err := s.isHeldBy(candidatePath, name)
		if err != nil {
			return nil, err
		}
		if isMember {
			members = append(members, candidatePath)
		}
	}
	return members, nil
}

// isHeldBy reports whether the named device is built on the device at
// devicePath. sysfs gives every block device a holders directory. A
// missing one counts as empty, so test fixtures can leave out the
// holders of devices that nothing is built on.
func (s sysfs) isHeldBy(devicePath, holder string) (bool, error) {
	holders, err := fs.ReadDir(s.files, path.Join(devicePath, "holders"))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("read holders of %s: %w", path.Base(devicePath), err)
	}
	return slices.ContainsFunc(holders, func(entry fs.DirEntry) bool {
		return entry.Name() == holder
	}), nil
}

// wholeDisk returns the disk a partition belongs to, or the device
// itself when it is not a partition.
func (s sysfs) wholeDisk(devicePath string) string {
	if _, err := fs.Stat(s.files, path.Join(devicePath, "partition")); err == nil {
		return path.Dir(devicePath)
	}
	return devicePath
}

func (s sysfs) describeDisk(diskPath string) Disk {
	return Disk{
		Name:              path.Base(diskPath),
		Model:             s.readFirst(diskPath, "device/model"),
		Firmware:          s.readFirst(diskPath, "device/firmware_rev", "device/rev"),
		Transport:         transportOf(diskPath),
		SizeBytes:         s.readInt(diskPath, "size") * 512,
		Rotational:        s.readInt(diskPath, "queue/rotational") == 1,
		LogicalBlockSize:  int(s.readInt(diskPath, "queue/logical_block_size")),
		PhysicalBlockSize: int(s.readInt(diskPath, "queue/physical_block_size")),
		Scheduler:         selectedScheduler(s.readFirst(diskPath, "queue/scheduler")),
		WriteCache:        s.readFirst(diskPath, "queue/write_cache"),
		DiscardMaxBytes:   s.readInt(diskPath, "queue/discard_max_bytes"),
		TemperatureSensor: s.temperatureSensor(diskPath),
	}
}

// temperatureSensor finds the hwmon temperature input of a disk. NVMe
// controllers register it directly below the device, SATA drives with
// the drivetemp module one level further down.
func (s sysfs) temperatureSensor(diskPath string) string {
	for _, pattern := range []string{"device/hwmon*/temp1_input", "device/hwmon/hwmon*/temp1_input"} {
		matches, err := fs.Glob(s.files, path.Join(diskPath, pattern))
		if err == nil && len(matches) > 0 {
			return path.Join(s.root, matches[0])
		}
	}
	return ""
}

// diskSize returns the size of the named block device in bytes.
func (s sysfs) diskSize(name string) (int64, error) {
	devicePath, err := s.followLink(path.Join("class/block", name))
	if err != nil {
		return 0, err
	}
	size := s.readInt(devicePath, "size")
	if size <= 0 {
		return 0, fmt.Errorf("read size of %s: no size", name)
	}
	return size * 512, nil
}

// followLink resolves a sysfs symlink to a path relative to the root.
func (s sysfs) followLink(link string) (string, error) {
	target, err := fs.ReadLink(s.files, link)
	if err != nil {
		return "", err
	}
	if path.IsAbs(target) {
		return strings.TrimPrefix(path.Clean(target), s.root+"/"), nil
	}
	return path.Join(path.Dir(link), target), nil
}

func (s sysfs) readFirst(base string, names ...string) string {
	for _, name := range names {
		data, err := fs.ReadFile(s.files, path.Join(base, name))
		if err == nil {
			return strings.TrimSpace(string(data))
		}
	}
	return ""
}

func (s sysfs) readInt(base, name string) int64 {
	value, err := strconv.ParseInt(s.readFirst(base, name), 10, 64)
	if err != nil {
		return 0
	}
	return value
}

// selectedScheduler picks the active scheduler, which sysfs shows in
// brackets, for example "none [mq-deadline] kyber".
func selectedScheduler(text string) string {
	start, end := strings.Index(text, "["), strings.Index(text, "]")
	if start == -1 || end < start {
		return text
	}
	return text[start+1 : end]
}

// transportOf guesses the bus from the device path, for example
// devices/pci0000:00/0000:00:1f.2/ata1/host1/.../block/sda.
func transportOf(diskPath string) string {
	segments := strings.Split(diskPath, "/")
	for _, transport := range []string{"nvme", "usb", "ata", "virtio", "mmc"} {
		for _, segment := range segments {
			if strings.HasPrefix(segment, transport) {
				return transport
			}
		}
	}
	return ""
}
