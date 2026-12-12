<h1 align="center">diskbench</h1>

<p align="center">
  <strong>See how a disk behaves beyond its peak throughput, in one offline report.</strong>
</p>

<p align="center">
  <a href="https://github.com/pkgshed/diskbench/actions/workflows/ci.yml"><img src="https://github.com/pkgshed/diskbench/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI status"></a>
  <a href="https://github.com/pkgshed/diskbench/releases/latest"><img src="https://img.shields.io/github/v/release/pkgshed/diskbench" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/pkgshed/diskbench" alt="Licence"></a>
</p>

`diskbench` runs a suite of [fio](https://github.com/axboe/fio) benchmarks against a disk on Linux and builds one offline HTML report from the results. The number on the box of a drive, its peak sequential throughput, says little about the drive once its write cache is full, under a mixed load, or while a database waits for a flush. `diskbench` measures these cases too, and compares up to eight drives or setups side by side.

It is for people who choose between NVMe drives, check a RAID or filesystem setup, or look for the point where a drive slows down.

## Features

- **Ten kinds of tests in one run.** Burst and sustained throughput, random IOPS, mixed workloads, latency percentiles from p50 to p99.99, scaling over queue depth, job count and block size, page cache effects, flush and durability, filesystem metadata, and trim. See [The benchmark suite](docs/suite.md).
- **The write cache cliff, measured.** Sustained writes run long enough to exhaust the fast write cache of a drive. The report shows where throughput dropped for good, estimates the size of the cache, and shows the speed that remains.
- **Commit latency as a database sees it.** Appends with `fdatasync`, alone and next to a background write load, show how long a commit waits.
- **One report, no server.** The report is a single HTML file that works offline. Its charts act as one: a click filters a run everywhere, one selector sets the latency percentile of every chart, and the timelines of a test zoom together. CSV and JSON files hold every value for your own analysis.
- **Comparison in the browser.** Each run packs into one archive file. Any report page opens up to eight archives and scores them against a baseline, and the archives never leave your computer.
- **The drive during the test.** `diskbench` samples the utilization, the queue and the temperature of the device every second, and with `smartctl` it records the drive health before and after a run.
- **Careful with your data.** `diskbench plan` shows every job and its duration before anything is written. A raw device needs a second confirmation, and a device that is mounted, used as swap, or part of an LVM or RAID stack is refused.
- **Plain fio job files.** Every test is a fio job file that you can read, run with fio alone, change, or replace with a suite of your own. Each run keeps its exact fio commands and the raw fio output.
- **Simple to install, and signed.** `diskbench` is a single binary, or a container image that brings fio along. Every release is signed.

## Install

`diskbench` runs on Linux, on amd64 and arm64. It needs [fio](https://github.com/axboe/fio) with the `libaio` or `io_uring` engine. `smartctl` from smartmontools is optional and adds drive health snapshots. The container image holds both.

Install `diskbench` in one of the following ways:

- **Release archive:** Download the archive for your architecture from the [releases](https://github.com/pkgshed/diskbench/releases), and put the `diskbench` from it into a directory on your `PATH`. To check the download first, see [Verify a release](docs/verify.md).
- **Container image:** `ghcr.io/pkgshed/diskbench` holds `diskbench`, fio and `smartctl`, so the host needs only Docker or Podman. See [Run in a container](docs/container.md).
- **With Go 1.27 or later:**

  ```sh
  go install github.com/pkgshed/diskbench/cmd/diskbench@latest
  ```

  Go puts `diskbench` into the `bin` directory of `go env GOPATH`, which must be on your `PATH`.

To confirm the installation, run `diskbench --version`.

## Get started

The quick profile takes about seven minutes and writes a working set of 4 GiB to the target. The target is an empty directory on the filesystem that you want to measure.

1. Preview what the quick profile does on your target, without running fio:

   ```sh
   diskbench plan --target TARGET_DIR --profile quick
   ```

   Replace `TARGET_DIR` with the directory, for example `/mnt/nvme/bench`. The plan lists every job, its duration and the estimated total.

2. Run the profile:

   ```sh
   diskbench run --target TARGET_DIR --profile quick --label "LABEL"
   ```

   Replace `LABEL` with a name for this run, for example `990 Pro 2TB, ext4`. Without `--label`, the run is named after the disk model.

3. Open the report. When the run ends, `diskbench` prints its path, for example `results/20261211T150301Z-990-pro-2tb-ext4/report/index.html`, and the path of the run archive next to the run directory.

To evaluate a drive in depth, run the `standard` profile, which takes about two hours, or benchmark the raw device, as [Run benchmarks](docs/usage.md) describes. To compare two runs, open both archives in one report page, as [The report](docs/report.md#compare-runs) describes.

## Documentation

- [Run benchmarks](docs/usage.md): what a run needs, the profiles, the options that adjust them, raw block devices, and how measurements are taken.
- [The report](docs/report.md): how to read the report, open run archives, and compare runs.
- [The benchmark suite](docs/suite.md): what each category measures, the format of the job files, and how to run a suite of your own.
- [Run in a container](docs/container.md): the container image, and what differs from a run on the host.
- [Run data](docs/runs.md): the run directory and the run archive.
- [Verify a release](docs/verify.md): how to check the signature of a download.
- [Development](docs/development.md): how to build, test and release `diskbench`.
- [Changelog](CHANGELOG.md): the changes of each release.

## Licence

For the licence of `diskbench`, see [LICENSE](LICENSE). The report page bundles Apache ECharts (Apache License 2.0) and Solid (MIT); each report lists the full licence texts of its bundled packages. The container image also holds fio and smartmontools, both under the GNU General Public License, and the packages of its Alpine Linux base, each under its own licence.
