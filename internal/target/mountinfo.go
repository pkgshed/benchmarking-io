package target

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

// Mount is one line of /proc/self/mountinfo.
type Mount struct {
	MountPoint   string `json:"mount_point"`
	Source       string `json:"source"`
	FSType       string `json:"fs_type"`
	Options      string `json:"options"`
	SuperOptions string `json:"super_options"`
	Major        uint32 `json:"major"`
	Minor        uint32 `json:"minor"`
}

// parseMountInfo reads the format described in proc(5):
//
//	36 35 98:0 /mnt1 /mnt2 rw,noatime shared:1 - ext3 /dev/root rw,errors=continue
//
// The optional fields before the "-" separator vary in number.
func parseMountInfo(reader io.Reader) ([]Mount, error) {
	var mounts []Mount
	scanner := bufio.NewScanner(reader)
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		mount, err := parseMountLine(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("mountinfo line %d: %w", lineNumber, err)
		}
		mounts = append(mounts, mount)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read mountinfo: %w", err)
	}
	return mounts, nil
}

func parseMountLine(line string) (Mount, error) {
	before, after, found := strings.Cut(line, " - ")
	if !found {
		return Mount{}, fmt.Errorf("no separator in %q", line)
	}

	fields, tail := strings.Fields(before), strings.Fields(after)
	if len(fields) < 6 || len(tail) < 3 {
		return Mount{}, fmt.Errorf("too few fields in %q", line)
	}

	major, minor, err := parseDeviceNumber(fields[2])
	if err != nil {
		return Mount{}, err
	}

	return Mount{
		MountPoint:   unescapeOctal(fields[4]),
		Options:      fields[5],
		FSType:       tail[0],
		Source:       unescapeOctal(tail[1]),
		SuperOptions: tail[2],
		Major:        major,
		Minor:        minor,
	}, nil
}

func parseDeviceNumber(text string) (uint32, uint32, error) {
	majorText, minorText, found := strings.Cut(text, ":")
	if !found {
		return 0, 0, fmt.Errorf("device number %q: want major:minor", text)
	}
	major, err := strconv.ParseUint(majorText, 10, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("device number %q: %w", text, err)
	}
	minor, err := strconv.ParseUint(minorText, 10, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("device number %q: %w", text, err)
	}
	return uint32(major), uint32(minor), nil
}

// unescapeOctal decodes the \040-style escapes the kernel uses for
// spaces, tabs, newlines and backslashes in mountinfo paths.
func unescapeOctal(text string) string {
	if !strings.Contains(text, `\`) {
		return text
	}

	var builder strings.Builder
	for index := 0; index < len(text); index++ {
		if text[index] == '\\' && index+4 <= len(text) {
			if value, err := strconv.ParseUint(text[index+1:index+4], 8, 8); err == nil {
				builder.WriteByte(byte(value))
				index += 3
				continue
			}
		}
		builder.WriteByte(text[index])
	}
	return builder.String()
}

// mountOf returns the mount that contains path: the one with the longest
// mount point that is a prefix of it. Later mounts shadow earlier ones on
// the same mount point, so the last match of the longest length wins.
func mountOf(mounts []Mount, path string) (Mount, bool) {
	var best Mount
	bestLength := -1
	for _, mount := range mounts {
		if !isWithin(path, mount.MountPoint) {
			continue
		}
		if len(mount.MountPoint) >= bestLength {
			best, bestLength = mount, len(mount.MountPoint)
		}
	}
	return best, bestLength >= 0
}

func isWithin(path, directory string) bool {
	relative, err := filepath.Rel(directory, path)
	if err != nil {
		return false
	}
	return relative != ".." && !strings.HasPrefix(relative, "../")
}
