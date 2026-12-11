// Package sysinfo records the host a benchmark ran on, so results from
// different machines or kernels are not compared unknowingly.
package sysinfo

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// System describes the benchmark host.
type System struct {
	Hostname    string `json:"hostname"`
	OS          string `json:"os"`
	Kernel      string `json:"kernel"`
	CPUModel    string `json:"cpu_model"`
	CPUs        int    `json:"cpus"`
	MemoryBytes int64  `json:"memory_bytes"`
	FioVersion  string `json:"fio_version"`
}

// Collect gathers what it can. Facts it cannot read stay empty rather
// than failing the run.
func Collect(ctx context.Context, fioPath string) System {
	hostname, _ := os.Hostname()
	return System{
		Hostname:    hostname,
		OS:          osName(),
		Kernel:      kernelRelease(),
		CPUModel:    cpuModel(),
		CPUs:        runtime.NumCPU(),
		MemoryBytes: memoryBytes(),
		FioVersion:  FioVersion(ctx, fioPath),
	}
}

// FioVersion runs fio --version and returns its trimmed output, or an
// empty string when fio cannot run.
func FioVersion(ctx context.Context, fioPath string) string {
	output, err := exec.CommandContext(ctx, fioPath, "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func osName() string {
	value := keyValue("/etc/os-release", "PRETTY_NAME", "=")
	return strings.Trim(value, `"`)
}

func kernelRelease() string {
	var name syscall.Utsname
	if err := syscall.Uname(&name); err != nil {
		return ""
	}

	var builder strings.Builder
	for _, character := range name.Release {
		if character == 0 {
			break
		}
		builder.WriteByte(byte(character))
	}
	return builder.String()
}

func cpuModel() string {
	return keyValue("/proc/cpuinfo", "model name", ":")
}

func memoryBytes() int64 {
	fields := strings.Fields(keyValue("/proc/meminfo", "MemTotal", ":"))
	if len(fields) != 2 || fields[1] != "kB" {
		return 0
	}
	kibibytes, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return 0
	}
	return kibibytes * 1024
}

// keyValue returns the trimmed value of the first line in path whose key
// matches. It returns an empty string, meaning unknown, when the file
// cannot be read or has no such key.
func keyValue(path, key, separator string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lineKey, value, found := strings.Cut(scanner.Text(), separator)
		if found && strings.TrimSpace(lineKey) == key {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
