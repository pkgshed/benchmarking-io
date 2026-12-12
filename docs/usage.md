# Run benchmarks

This guide covers what a run needs, the profiles and the options that adjust them, the name and the labels of a run, raw block device targets, and how `diskbench` takes its measurements. For a first run, see [Get started](../README.md#get-started). For a run in a container, see [Run in a container](container.md).

The guide assumes that you can run fio and read its basic options. `diskbench` doesn't run on Windows or macOS, and it doesn't implement a formal qualification standard such as the SNIA Solid State Storage Performance Test Specification.

## Before you begin

- Linux. The monitor reads `/proc/diskstats` and sysfs.
- fio with the `libaio` or `io_uring` engine. The suite was tested with fio 3.41.
- Optional: `smartctl` from smartmontools, for drive health snapshots before and after a run.
- Root access, to benchmark a raw block device or to read SMART data.
- A target that you can overwrite: an empty directory on the filesystem under test, or an unused block device.

> **Warning:** A raw block device target loses all its data. `diskbench` refuses a device unless you repeat its path with `--destroy-data`, and it refuses devices that are mounted, used as swap, or part of an LVM or RAID stack.

## Profiles

A profile chooses the jobs, their order, the working set size and the runtimes. Durations exclude the size-bound jobs (the preparation fill and the metadata tests), whose length depends on device speed.

| Profile | Jobs | Working set | Sustained runtime | Duration on a filesystem |
| --- | --- | --- | --- | --- |
| `quick` | 15 | 4 GiB | 3 minutes | About 7 minutes |
| `standard` | 39 | 16 GiB | 30 minutes | About 2 hours |
| `full` | 44 | 64 GiB | 60 minutes | About 4.5 hours |

Run `diskbench list` to see every profile and job, and `diskbench plan` for the exact duration on your target.

Choose a working set larger than the drive's DRAM cache and, ideally, larger than the free memory of the host, so buffered tests can't run from the page cache. A larger working set also leaves less free space on the drive, which shrinks a dynamic SLC cache. Sustained tests run long enough to exhaust any write cache regardless of the working set size.

## Common options

The following flags of `run` and `plan` adjust a profile:

| Flag | Effect |
| --- | --- |
| `--size SIZE` | Sets the working set, for example `64GiB`. IEC units and bare letters such as `G` are powers of two; SI units such as `GB` are powers of ten. |
| `--runtime CLASS=DURATION` | Overrides one runtime class: `burst`, `point` (one step of a sweep), `standard`, `medium` or `sustained`. Repeat the flag for several classes, for example `--runtime sustained=60m`. |
| `--ramp-time DURATION` | Sets the ramp-up that steady tests exclude from their statistics. |
| `--settle-time DURATION` | Sets the idle pause between jobs, which gives the drive time to flush its write cache. |
| `--name TEXT` | Names the run, see [Name and label a run](#name-and-label-a-run). |
| `--label KEY=VALUE` | Attaches a label to the run. Repeat the flag for several labels. |
| `--only LIST` | Runs only the listed job IDs or categories of the profile, for example `--only random,latency/randread-4k-qd1`. |
| `--ioengine ENGINE` | Selects `libaio` (default) or `io_uring` for the queue depth tests. |
| `--results DIR` | Sets where run directories go. Keep it off the disk under test. |
| `--keep-data` | Keeps the data file after the run. By default `diskbench` deletes it. |
| `--no-health` | Skips the `smartctl` snapshots. |
| `--suite DIR` | Uses your own job files and profiles instead of the built-in suite. |
| `--log-level LEVEL` | Sets the log detail: `debug`, `info` (default), `warn` or `error`. |

`diskbench` writes the plan and the path of the run archive to standard output, and logs the progress of every job to standard error: one line when a job starts and one per reporting group when it ends, with its IOPS, throughput and p99 latency. Log lines are coloured on a terminal unless the `NO_COLOR` environment variable is set. Run `diskbench --help` or `diskbench COMMAND --help` for every flag.

Press Ctrl+C once to stop a run cleanly: fio stops the current job and still writes its results, and `diskbench` writes the archive of the finished jobs. Press it again to quit immediately.

## Name and label a run

`--name TEXT` names the run. The viewer page shows the name in every legend and table, and the run directory and the run archive are named after it. Without `--name`, the run is named after the model of the disk, or after the target directory when `diskbench` finds no disk.

`--label KEY=VALUE` attaches a label to the run, for what `diskbench` can't know, such as the RAID level or the cooling of the drive. Repeat the flag for several labels:

```sh
diskbench run --target TARGET_DIR --name "990 Pro, ext4" --label raid=raid10 --label cooling=heatsink
```

`diskbench` records the labels as you give them and sets none itself. `diskbench plan` shows the name and the labels that a run would get. The following rules apply:

- A key holds lowercase letters, digits, dots, dashes and underscores. It starts and ends with a letter or a digit, and it has at most 63 characters.
- A value is one line of text with at most 256 characters.
- A run takes at most 32 labels, and each key only once.
- A key that names a setting of the run is refused, because the setting has a flag of its own: `name`, `profile`, `size`, `ioengine`, `target`, `runtime`, `ramp-time` and `settle-time`.
- A key that names something `diskbench` detects is allowed: `host`, `os`, `kernel`, `cpu`, `memory`, `filesystem`, `device`, `disk` and `fio`. Use one where you know better, such as the drive behind a virtual disk or the host of a container. `diskbench` still records what it detected, and the viewer page shows your label next to it, as [Read the report](report.md#read-the-report) describes.

The labels of a run can't change after the run.

## Benchmark a raw block device

A raw device removes filesystem effects and enables the `BLKDISCARD` trim tests. Metadata and hole-punching tests need a filesystem and are skipped.

To benchmark an unused device, run the following command as root:

```sh
diskbench run --target /dev/DEVICE --destroy-data /dev/DEVICE --profile standard
```

Replace `DEVICE` with the device name, for example `nvme1n1`. The working set is the first `--size` bytes of the device.

## How measurements are taken

- Latencies are fio completion latencies (`clat`), from submission to completion. Percentiles come from fio's latency histograms in its `json+` output, computed the way fio computes them.
- fio logs bandwidth, IOPS and latency histograms once a second, so timelines have one-second resolution. fio writes no histogram line for the final interval, so latency timelines end one second early.
- Burst and sustained tests have no ramp-up, so their timelines start from a rested drive. Other tests discard a ramp-up period.
- Each job's working set is the same file or device region, so jobs influence each other through the drive's state. The settle time between jobs reduces this; the job order in each profile puts burst tests first and sustained and trim tests last.
- A target on tmpfs measures memory, not a disk. The report says so.
