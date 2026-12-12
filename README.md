<h1 align="center">diskbench</h1>

<p align="center">
  <strong>See how a disk behaves beyond its peak throughput, and compare runs in your browser.</strong>
</p>

<p align="center">
  <a href="https://github.com/pkgshed/diskbench/actions/workflows/ci.yml"><img src="https://github.com/pkgshed/diskbench/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI status"></a>
  <a href="https://github.com/pkgshed/diskbench/releases/latest"><img src="https://img.shields.io/github/v/release/pkgshed/diskbench" alt="Latest release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/pkgshed/diskbench" alt="Licence"></a>
</p>

`diskbench` runs a suite of [fio](https://github.com/axboe/fio) benchmarks against a disk on Linux, and packs the results of each run into one archive file. The number on the box of a drive, its peak sequential throughput, says little about the drive once its write cache is full, under a mixed load, or while a database waits for a flush. `diskbench` measures these cases too. Its viewer page shows a run as a report with coordinated charts, reads the results in plain words, and compares up to eight drives or setups side by side.

`diskbench` is for people who choose between NVMe drives, check a RAID or filesystem setup, or look for the point where a drive slows down.

## Features

`diskbench` offers the following:

- **Ten kinds of tests in one run.** Burst and sustained throughput, random IOPS, mixed workloads, latency percentiles from p50 to p99.99, scaling over queue depth, job count, and block size, page cache effects, flush and durability, filesystem metadata, and trim. See [The benchmark suite](docs/suite.md).
- **The write cache cliff, measured.** Sustained writes run long enough to exhaust the fast write cache of a drive. The report shows where throughput dropped for good and the speed that remains. When writes fall to half their speed or less, it estimates the size of the cache.
- **Commit latency as a database sees it.** Appends with `fdatasync`, alone and next to a background write load, show how long a commit waits.
- **Results in plain words.** Each test card reads its numbers for you: where a sweep stops gaining throughput, how long the latency tail is, how much a concurrent writer slows reads down, and whether the drive slowed down when it got hot. A conclusion lists the most notable readings, and notices warn about results that measure a cache rather than the disk.
- **One archive per run.** A run leaves a single file to keep or to share. It holds the report data, CSV files for your own analysis, and the raw fio output.
- **A report in your browser, without the network.** `diskbench serve` shows archives in a viewer page whose charts act as one. A sidebar lists the open runs and hides or shows a run everywhere with a click, one selector sets the latency percentile of every chart, and the timelines of a test zoom together. The page loads nothing from the network, so the archives never leave your computer.
- **Comparison in the browser.** The viewer page opens up to eight archives, scores them against a baseline, and sums up where each run gains or loses.
- **The drive during the test.** `diskbench` samples the utilization, the queue, and the temperature of the device every second. With `smartctl`, it records the drive health before and after a run.
- **Careful with your data.** `diskbench plan` shows every job and its duration before anything is written. A raw device needs a second confirmation, and `diskbench` refuses a device that is mounted, used as swap, or part of an LVM or RAID stack.
- **Plain fio job files.** Every test is a fio job file that you can read, run with fio alone, change, or replace with a suite of your own. Each run keeps its exact fio commands and the raw fio output.
- **One binary, signed releases.** `diskbench` is a single binary, or a container image that brings fio along. Every release is signed.

## Install

`diskbench` runs on Linux, on amd64 and arm64. It needs [fio](https://github.com/axboe/fio) with the `libaio` or `io_uring` engine. `smartctl` from smartmontools is optional and adds drive health snapshots. The container image holds both.

Install `diskbench` in one of the following ways:

- **Release archive:** Download the archive for your architecture from the [releases page](https://github.com/pkgshed/diskbench/releases), and put the `diskbench` binary from it into a directory on your `PATH`. To check the download first, see [Verify a release](docs/verify.md).
- **Container image:** `ghcr.io/pkgshed/diskbench` holds `diskbench`, fio, and `smartctl`, so the host needs only Docker or Podman. See [Run in a container](docs/container.md).
- **Go 1.27 or later:** Run the following command:

  ```sh
  go install github.com/pkgshed/diskbench/cmd/diskbench@latest
  ```

  Go puts `diskbench` into the `bin` directory of `go env GOPATH`, which must be on your `PATH`. This build runs benchmarks and writes archives, but it has no viewer page, and `diskbench serve` fails in it. To look at runs, use a release archive or the container image.

To confirm the installation, run `diskbench --version`. It prints `diskbench` and its version.

## Get started

The quick profile gives a first look at a drive in about seven minutes. It writes a working set of 4 GiB to the target, an empty directory on the filesystem that you want to measure. The target needs free space for the working set plus 1 GiB.

1. Preview what the quick profile does on your target, without running fio:

   ```sh
   diskbench plan --target TARGET_DIR --profile quick
   ```

   Replace `TARGET_DIR` with the directory, for example `/mnt/nvme/bench`. The plan lists every job and its duration, and ends with the estimated total:

   ```text
   Estimated duration 6m40s plus 4 size-bound stage(s) that depend on device speed
   ```

2. Run the profile:

   ```sh
   diskbench run --target TARGET_DIR --profile quick --name "NAME"
   ```

   Replace `NAME` with a name for the run, for example `990 Pro 2TB, ext4`. Without `--name`, `diskbench` names the run after the disk model. To record more about the run, such as its RAID level, add labels; see [Name and label a run](docs/usage.md#name-and-label-a-run).

   When the run ends, `diskbench` prints the absolute path of the run archive. It writes the archive into the `results` directory below the current directory, for example as `results/20261211T150301Z-990-pro-2tb-ext4.diskbench.zip`.

3. Serve the viewer page:

   ```sh
   diskbench serve
   ```

   The command prints the address of the page:

   ```text
   Viewer     http://127.0.0.1:8080/
   ```

4. Open the address in your browser, click **Choose archives…**, and select the run archive.

To evaluate a drive in depth, run the `standard` profile, which takes about two hours, or benchmark the raw device; see [Run benchmarks](docs/usage.md). To compare runs, open their archives in one viewer page; see [Compare runs](docs/report.md#compare-runs).

## Documentation

The following guides describe `diskbench` in detail:

- [Run benchmarks](docs/usage.md): what a run needs, the profiles and the options that adjust them, raw block devices, and how `diskbench` measures.
- [The report](docs/report.md): how to open run archives, read the report, and compare runs.
- [The benchmark suite](docs/suite.md): what each category measures, the format of the job files, and how to run a suite of your own.
- [Run in a container](docs/container.md): the container image, and how a run in a container differs from a run on the host.
- [Run data](docs/runs.md): the run directory and the run archive.
- [Verify a release](docs/verify.md): how to check the signature of a download.
- [Development](docs/development.md): how to build, test, and release `diskbench`.
- [Changelog](CHANGELOG.md): the changes of each release.

## Licence

For the licence of `diskbench`, see [LICENSE](LICENSE). `diskbench` includes third-party software: Go modules in the binary, and Apache ECharts (Apache License 2.0), Solid (MIT), and other packages in the viewer page. To read their full licence texts, run `diskbench licences`. The About page of the viewer lists the same software, each with its licence notice. The container image also holds fio and smartmontools, both under the GNU General Public License, and the packages of its Alpine Linux base, each under its own licence.
