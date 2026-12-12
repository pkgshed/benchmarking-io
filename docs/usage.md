# Run benchmarks

This guide is for people who benchmark a disk with `diskbench`. It shows what a run needs, how to choose and adjust a profile, how to name and label a run, and how to benchmark a raw block device, and it explains how `diskbench` measures. For a first run, see [Get started](../README.md#get-started). For a run in a container, see [Run in a container](container.md).

The guide assumes that you can run fio and read its basic options. It doesn't cover Windows or macOS, where `diskbench` doesn't run, or formal qualification standards such as the SNIA Solid State Storage Performance Test Specification, which `diskbench` doesn't implement.

## Before you begin

A run needs the following:

- Linux. The monitor reads `/proc/diskstats` and sysfs.
- fio with the `libaio` or `io_uring` engine. The suite is tested with fio 3.41.
- A target that you can overwrite: an empty directory on the filesystem under test, or an unused block device. A directory needs free space for the working set plus 1 GiB.
- Root access, to benchmark a raw block device or to read SMART data.
- Optional: `smartctl` from smartmontools, for drive health snapshots before and after a run.

> **Warning:** A raw block device target loses all its data. `diskbench` refuses a device unless you repeat its path with `--destroy-data`, and it refuses a device that is mounted, used as swap, or part of an LVM or RAID stack.

## Profiles

A profile chooses the jobs, their order, the working set size, and the runtimes. The built-in profiles are the following:

| Profile | Jobs | Working set | Sustained runtime | Duration on a filesystem |
| --- | --- | --- | --- | --- |
| `quick` | 15 | 4 GiB | 3 minutes | About 7 minutes |
| `standard` | 39 | 16 GiB | 30 minutes | About 2 hours |
| `full` | 44 | 64 GiB | 60 minutes | About 4.5 hours |

The durations leave out the size-bound jobs (the preparation fill and the metadata tests), because their length depends on the speed of the device. To see every profile and job, run `diskbench list`. To see the duration on your target, run `diskbench plan`.

Choose a working set larger than the DRAM cache of the drive and, ideally, larger than the free memory of the host, so that buffered tests can't run from the page cache. A larger working set also leaves less free space on the drive, which shrinks a dynamic SLC cache, the fast write cache of many SSDs. Sustained tests run long enough to exhaust any write cache, whatever the working set size.

## Common options

Every run needs `--target`, the directory or block device to measure. The following flags adjust a run. `plan` takes the same flags, except `--results`, `--keep-data`, and `--no-health`, which only `run` takes:

| Flag | Effect |
| --- | --- |
| `--profile NAME` | Selects the profile: `quick`, `standard` (default), `full`, or one from `--suite`. |
| `--size SIZE` | Sets the working set, for example `64GiB`. IEC units and bare letters such as `G` are powers of two; SI units such as `GB` are powers of ten. |
| `--runtime CLASS=DURATION` | Overrides one runtime class: `burst`, `point` (one step of a sweep), `standard`, `medium`, or `sustained`. Repeat the flag for several classes, for example `--runtime sustained=60m`. |
| `--ramp-time DURATION` | Sets the ramp-up that steady tests leave out of their statistics. |
| `--settle-time DURATION` | Sets the idle pause between jobs, which gives the drive time to flush its write cache. |
| `--name TEXT` | Names the run; see [Name and label a run](#name-and-label-a-run). |
| `--label KEY=VALUE` | Attaches a label to the run. Repeat the flag for several labels. |
| `--only LIST` | Runs only the listed job IDs or categories of the profile, for example `--only random,latency/randread-4k-qd1`. |
| `--ioengine ENGINE` | Selects `libaio` (default) or `io_uring` for the queue depth tests. |
| `--results DIR` | Sets where run directories go. Keep it off the disk under test. |
| `--keep-data` | Keeps the data file after the run. By default, `diskbench` deletes it. |
| `--no-health` | Skips the `smartctl` snapshots. |
| `--suite DIR` | Uses your own job files and profiles instead of the built-in suite. |
| `--log-level LEVEL` | Sets the log detail: `debug`, `info` (default), `warn`, or `error`. |

`diskbench` writes the plan and the path of the run archive to standard output. It logs the progress of every job to standard error: one line when a job starts, and one per reporting group when it ends, with its IOPS, throughput, and p99 latency. On a terminal, log lines are coloured unless the `NO_COLOR` environment variable is set. For every flag, run `diskbench --help` or `diskbench COMMAND --help`.

To stop a run cleanly, press Ctrl+C once. fio stops the current job and still writes its results, and `diskbench` writes the archive of the jobs that finished. To quit immediately, press Ctrl+C again.

## Name and label a run

`--name TEXT` names the run. The viewer page shows the name in every legend and table, and `diskbench` names the run directory and the run archive after it. Without `--name`, `diskbench` names the run after the model of the disk, or after the target directory when it finds no disk.

To record what `diskbench` can't detect, such as the RAID level or the cooling of the drive, attach labels with `--label KEY=VALUE`. Repeat the flag for several labels:

```sh
diskbench run --target TARGET_DIR --name "990 Pro, ext4" \
  --label raid=raid10 --label cooling=heatsink
```

Replace `TARGET_DIR` with the directory to measure.

`diskbench` records the labels as you give them and sets none itself. To see the name and the labels that a run gets, run `diskbench plan` with the same flags. Labels follow these rules:

- A key holds lowercase letters, digits, dots, dashes, and underscores. It starts and ends with a letter or a digit, and it has at most 63 characters.
- A value is one line of text with at most 256 characters.
- A run takes at most 32 labels, and each key only once.
- A key that names a setting of the run isn't allowed, because the setting has a flag of its own: `name`, `profile`, `size`, `ioengine`, `target`, `runtime`, `ramp-time`, and `settle-time`.
- A key that names something that `diskbench` detects is allowed: `host`, `os`, `kernel`, `cpu`, `memory`, `filesystem`, `device`, `disk`, and `fio`. Use one where you know better, such as the drive behind a virtual disk or the host of a container. `diskbench` still records what it detected, and the viewer page shows your label next to it; see [Run details](report.md#run-details).

You can't change the labels of a run after the run.

## Benchmark a raw block device

A raw device removes the effects of the filesystem and enables the `BLKDISCARD` trim tests. `diskbench` skips the metadata and hole-punching tests, which need a filesystem.

To benchmark an unused device, run the following command as root:

```sh
diskbench run --target /dev/DEVICE --destroy-data /dev/DEVICE \
  --profile standard
```

Replace `DEVICE` with the device name, for example `nvme1n1`. The working set is the first `--size` bytes of the device.

## Measurement method

`diskbench` measures as follows:

- Latencies are fio completion latencies (`clat`), from submission to completion. Percentiles come from the latency histograms in the `json+` output of fio, computed the way fio computes them.
- fio logs bandwidth, IOPS, and latency histograms once a second, so timelines have a resolution of one second. fio writes no histogram line for the final interval, so latency timelines end one second early.
- Burst and sustained tests have no ramp-up, so their timelines start from a rested drive. Other tests discard a ramp-up period.
- All jobs use the same file or device region as their working set, so jobs influence each other through the state of the drive. The settle time between jobs reduces this, and each profile runs burst tests first and sustained and trim tests last.
- A target on tmpfs measures memory, not a disk. The report shows a notice about it.
