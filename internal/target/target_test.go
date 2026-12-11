package target

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadMounts(t *testing.T) []Mount {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata", "mountinfo"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })

	mounts, err := parseMountInfo(file)
	require.NoError(t, err)
	return mounts
}

// fixtureSysfs is testdata/sysfs: an LVM volume (dm-2) on a SATA
// partition (sda3), and a RAID1 (md0) over two NVMe drives of which one
// has a temperature sensor.
func fixtureSysfs() sysfs {
	return sysfs{files: os.DirFS(filepath.Join("testdata", "sysfs")), root: "/sys"}
}

func TestParseMountInfo(t *testing.T) {
	// Act
	mounts := loadMounts(t)

	// Assert
	require.Len(t, mounts, 5)
	assert.Equal(t, Mount{
		MountPoint:   "/home/me/fast disk",
		Source:       "/dev/nvme0n1p1",
		FSType:       "xfs",
		Options:      "rw,noatime",
		SuperOptions: "rw,discard",
		Major:        259,
		Minor:        3,
	}, mounts[3])
}

func TestParseMountInfoRejectsMalformedLines(t *testing.T) {
	for name, line := range map[string]string{
		"no separator":      "22 1 254:0 / / rw",
		"bad device number": "22 1 x:0 / / rw - ext4 /dev/sda rw",
	} {
		t.Run(name, func(t *testing.T) {
			// Act
			_, err := parseMountLine(line)

			// Assert
			assert.Error(t, err)
		})
	}
}

func TestMountOf(t *testing.T) {
	// Arrange
	mounts := loadMounts(t)
	tests := map[string]string{
		"/home/me/fast disk/bench": "/home/me/fast disk",
		"/home/me/other":           "/home",
		"/homework":                "/",
		"/tmp":                     "/tmp",
		"/":                        "/",
	}

	for path, want := range tests {
		t.Run(path, func(t *testing.T) {
			// Act
			mount, found := mountOf(mounts, path)

			// Assert
			require.True(t, found)
			assert.Equal(t, want, mount.MountPoint)
		})
	}
}

func TestResolveDeviceThroughLVM(t *testing.T) {
	// Act
	device, err := fixtureSysfs().resolveDevice(254, 2)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, &Device{
		Name: "dm-2",
		Disks: []Disk{{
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
		}},
	}, device)
}

func TestResolveDeviceThroughRAID(t *testing.T) {
	// Act
	device, err := fixtureSysfs().resolveDevice(9, 0)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, "md0", device.Name)
	require.Len(t, device.Disks, 2)

	first, second := device.Disks[0], device.Disks[1]
	assert.Equal(t, "nvme0n1", first.Name)
	assert.Equal(t, "nvme", first.Transport)
	assert.Equal(t, "1B2QGXA7", first.Firmware)
	assert.Equal(t, "/sys/devices/pci0000:00/0000:00:01.1/0000:01:00.0/nvme/nvme0/nvme0n1/device/hwmon3/temp1_input", first.TemperatureSensor)
	assert.Equal(t, "nvme1n1", second.Name)
	assert.Empty(t, second.TemperatureSensor)
}

func TestResolveUnknownDevice(t *testing.T) {
	// Act
	_, err := fixtureSysfs().resolveDevice(8, 99)

	// Assert
	assert.Error(t, err)
}

func TestDiskSize(t *testing.T) {
	// Act
	size, err := fixtureSysfs().diskSize("dm-2")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, int64(150994944*512), size)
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
		// Act
		major, minor := deviceMajor(test.encoded), deviceMinor(test.encoded)

		// Assert
		assert.Equal(t, test.major, major)
		assert.Equal(t, test.minor, minor)
	}
}

func TestCheckUsableOnFilesystem(t *testing.T) {
	// Arrange
	filesystem := Target{Kind: Filesystem, Path: "/mnt/test", CapacityBytes: 10 << 30}

	// Act
	fits := filesystem.CheckUsable(8<<30, "")
	leavesNoReserve := filesystem.CheckUsable(10<<30, "")

	// Assert
	require.NoError(t, fits)
	assert.ErrorContains(t, leavesNoReserve, "reserve")
}

func TestCheckUsableRequiresDeviceConfirmation(t *testing.T) {
	// Arrange
	device := Target{Kind: BlockDevice, Path: "/dev/null-device", CapacityBytes: 100 << 30}

	// Act
	unconfirmed := device.CheckUsable(1<<30, "")
	otherDevice := device.CheckUsable(1<<30, "/dev/other")

	// Assert
	require.ErrorContains(t, unconfirmed, "--destroy-data /dev/null-device")
	assert.Error(t, otherDevice)
}
