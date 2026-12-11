package target

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

const mountInfo = `22 1 254:0 / / rw,relatime shared:1 - ext4 /dev/mapper/vg-root rw,errors=remount-ro
66 22 0:52 / /tmp rw,nosuid,nodev shared:182 - tmpfs tmpfs rw,size=6000624k
165 22 254:2 / /home rw,relatime shared:194 - ext4 /dev/mapper/vg-home rw
170 165 259:3 / /home/me/fast\040disk rw,noatime shared:3 - xfs /dev/nvme0n1p1 rw,discard
171 22 0:60 / /srv rw - btrfs /dev/sdb rw,ssd
`

func TestParseMountInfo(t *testing.T) {
	mounts, err := parseMountInfo(strings.NewReader(mountInfo))
	if err != nil {
		t.Fatalf("parseMountInfo returned error: %v", err)
	}
	if len(mounts) != 5 {
		t.Fatalf("mounts = %d, want 5", len(mounts))
	}

	want := Mount{
		MountPoint:   "/home/me/fast disk",
		Source:       "/dev/nvme0n1p1",
		FSType:       "xfs",
		Options:      "rw,noatime",
		SuperOptions: "rw,discard",
		Major:        259,
		Minor:        3,
	}
	if mounts[3] != want {
		t.Errorf("mount 3 = %+v, want %+v", mounts[3], want)
	}
}

func TestParseMountInfoRejectsMalformedLines(t *testing.T) {
	for _, line := range []string{"22 1 254:0 / / rw", "22 1 x:0 / / rw - ext4 /dev/sda rw"} {
		if _, err := parseMountInfo(strings.NewReader(line + "\n")); err == nil {
			t.Errorf("parseMountInfo(%q) succeeded, want an error", line)
		}
	}
}

func TestMountOf(t *testing.T) {
	mounts, err := parseMountInfo(strings.NewReader(mountInfo))
	if err != nil {
		t.Fatalf("parseMountInfo returned error: %v", err)
	}

	tests := map[string]string{
		"/home/me/fast disk/bench": "/home/me/fast disk",
		"/home/me/other":           "/home",
		"/homework":                "/",
		"/tmp":                     "/tmp",
		"/":                        "/",
	}
	for path, wantMountPoint := range tests {
		mount, found := mountOf(mounts, path)
		if !found || mount.MountPoint != wantMountPoint {
			t.Errorf("mountOf(%q) = %q, %v; want %q", path, mount.MountPoint, found, wantMountPoint)
		}
	}
}

// fakeSysfs models an LVM volume (dm-2) on a SATA partition (sda3) and a
// RAID1 (md0) over two NVMe drives, one with a temperature sensor.
func fakeSysfs() sysfs {
	link := func(target string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(target), Mode: fs.ModeSymlink}
	}
	text := func(value string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(value + "\n")}
	}

	sata := "devices/pci0000:00/0000:00:1f.2/ata1/host1/target1:0:0/1:0:0:0/block/sda"
	nvme0 := "devices/pci0000:00/0000:00:01.1/0000:01:00.0/nvme/nvme0/nvme0n1"
	nvme1 := "devices/pci0000:00/0000:00:01.2/0000:02:00.0/nvme/nvme1/nvme1n1"

	files := fstest.MapFS{
		"dev/block/254:2":     link("../../devices/virtual/block/dm-2"),
		"dev/block/9:0":       link("../../devices/virtual/block/md0"),
		"dev/block/259:0":     link("../../" + nvme0),
		"class/block/sda3":    link("../../" + sata + "/sda3"),
		"class/block/nvme0n1": link("../../" + nvme0),
		"class/block/nvme1n1": link("../../" + nvme1),
		"class/block/dm-2":    link("../../devices/virtual/block/dm-2"),

		"devices/virtual/block/dm-2/size": text("150994944"),
		"devices/virtual/block/md0/size":  text("3906764800"),

		sata + "/sda3/holders/dm-2": link("../../../../../../../../../../virtual/block/dm-2"),
		nvme0 + "/holders/md0":      link("../../../../../../../virtual/block/md0"),
		nvme1 + "/holders/md0":      link("../../../../../../../virtual/block/md0"),

		sata + "/sda3/partition":            text("3"),
		sata + "/size":                      text("335544320"),
		sata + "/queue/rotational":          text("1"),
		sata + "/queue/logical_block_size":  text("512"),
		sata + "/queue/physical_block_size": text("4096"),
		sata + "/queue/scheduler":           text("none [mq-deadline] kyber"),
		sata + "/queue/write_cache":         text("write back"),
		sata + "/queue/discard_max_bytes":   text("0"),
		sata + "/device/model":              text("QEMU HARDDISK"),
		sata + "/device/rev":                text("2.5+"),

		nvme0 + "/size":                      text("3907029168"),
		nvme0 + "/queue/rotational":          text("0"),
		nvme0 + "/queue/discard_max_bytes":   text("2199023255040"),
		nvme0 + "/device/model":              text("Example NVMe 2TB"),
		nvme0 + "/device/firmware_rev":       text("1B2QGXA7"),
		nvme0 + "/device/hwmon3/temp1_input": text("41850"),
		nvme1 + "/size":                      text("3907029168"),
		nvme1 + "/device/model":              text("Example NVMe 2TB"),
	}
	return sysfs{files: files, root: "/sys"}
}

func TestResolveDeviceThroughLVM(t *testing.T) {
	device, err := fakeSysfs().resolveDevice(254, 2)
	if err != nil {
		t.Fatalf("resolveDevice returned error: %v", err)
	}
	if device.Name != "dm-2" || len(device.Disks) != 1 {
		t.Fatalf("device = %+v, want dm-2 on one disk", device)
	}

	disk := device.Disks[0]
	want := Disk{
		Name:              "sda",
		Model:             "QEMU HARDDISK",
		Firmware:          "2.5+",
		Transport:         "ata",
		SizeBytes:         335544320 * 512,
		Rotational:        true,
		LogicalBlockSize:  512,
		PhysicalBlockSize: 4096,
		Scheduler:         "mq-deadline",
		WriteCache:        "write back",
	}
	if disk != want {
		t.Errorf("disk = %+v, want %+v", disk, want)
	}
}

func TestResolveDeviceThroughRAID(t *testing.T) {
	device, err := fakeSysfs().resolveDevice(9, 0)
	if err != nil {
		t.Fatalf("resolveDevice returned error: %v", err)
	}
	if device.Name != "md0" || len(device.Disks) != 2 {
		t.Fatalf("device = %+v, want md0 on two disks", device)
	}

	first := device.Disks[0]
	if first.Name != "nvme0n1" || first.Transport != "nvme" || first.Firmware != "1B2QGXA7" {
		t.Errorf("first disk = %+v", first)
	}
	wantSensor := "/sys/devices/pci0000:00/0000:00:01.1/0000:01:00.0/nvme/nvme0/nvme0n1/device/hwmon3/temp1_input"
	if first.TemperatureSensor != wantSensor {
		t.Errorf("sensor = %q, want %q", first.TemperatureSensor, wantSensor)
	}
	if device.Disks[1].TemperatureSensor != "" {
		t.Errorf("second disk has sensor %q, want none", device.Disks[1].TemperatureSensor)
	}
}

func TestResolveUnknownDevice(t *testing.T) {
	if _, err := fakeSysfs().resolveDevice(8, 99); err == nil {
		t.Error("resolveDevice(8:99) succeeded, want an error")
	}
}

func TestDiskSize(t *testing.T) {
	size, err := fakeSysfs().diskSize("dm-2")
	if err != nil || size != 150994944*512 {
		t.Errorf("diskSize(dm-2) = %d, %v", size, err)
	}
}

func TestDeviceNumberDecoding(t *testing.T) {
	// makedev(259, 3) and makedev(254, 300) as glibc encodes them.
	tests := []struct {
		encoded      uint64
		major, minor uint32
	}{
		{(259 << 8) | 3, 259, 3},
		{(254 << 8) | (300 & 0xff) | ((300 &^ 0xff) << 12), 254, 300},
	}
	for _, test := range tests {
		if major, minor := deviceMajor(test.encoded), deviceMinor(test.encoded); major != test.major || minor != test.minor {
			t.Errorf("decode %#x = %d:%d, want %d:%d", test.encoded, major, minor, test.major, test.minor)
		}
	}
}

func TestCheckUsable(t *testing.T) {
	filesystem := Target{Kind: Filesystem, Path: "/mnt/test", CapacityBytes: 10 << 30}
	if err := filesystem.CheckUsable(8<<30, ""); err != nil {
		t.Errorf("8 GiB on 10 GiB free: %v", err)
	}
	if err := filesystem.CheckUsable(10<<30, ""); err == nil {
		t.Error("10 GiB on 10 GiB free succeeded, want an error about the reserve")
	}

	device := Target{Kind: BlockDevice, Path: "/dev/null-device", CapacityBytes: 100 << 30}
	err := device.CheckUsable(1<<30, "")
	if err == nil || !strings.Contains(err.Error(), "--destroy-data /dev/null-device") {
		t.Errorf("unconfirmed device error = %v, want a hint to pass --destroy-data", err)
	}
	if err := device.CheckUsable(1<<30, "/dev/other"); err == nil {
		t.Error("confirmation of another device succeeded, want an error")
	}
}
