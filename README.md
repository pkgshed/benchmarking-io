# benchmarking-io

`diskbench` evaluates a disk with [fio](https://github.com/axboe/fio) beyond peak sequential throughput. It runs a suite of fio job files that cover burst and sustained throughput, random IOPS, latency percentiles under load, queue depth, thread and block size scaling, mixed and contending workloads, page cache effects, flush latency, filesystem metadata and TRIM. It then builds an offline HTML report with coordinated charts, plus CSV and JSON files for your own analysis. Each run is also packed into one archive file, and the report page opens up to eight archives from your disk to compare them against a baseline.

This README is for people who benchmark storage on Linux, for example to choose between NVMe drives, to check a RAID or filesystem setup, or to find where a drive slows down. It assumes you can run fio and read its basic options. It doesn't cover Windows or macOS, and it doesn't implement a formal qualification standard such as the SNIA Solid State Storage Performance Test Specification.

## Before you begin

- Linux. The monitor reads `/proc/diskstats` and sysfs.
- fio with the `libaio` or `io_uring` engine. The suite was tested with fio 3.41.
- Go 1.27 or later, to build `diskbench`.
- Optional: `smartctl` from smartmontools, for drive health snapshots before and after a run.
- Root access, to benchmark a raw block device or to read SMART data.
- A target that you can overwrite: an empty directory on the filesystem under test, or an unused block device.

> **Warning:** A raw block device target loses all its data. `diskbench` refuses a device unless you repeat its path with `--destroy-data`, and it refuses devices that are mounted, used as swap, or part of an LVM or RAID stack.

## Quick start

1. Build the binary:

   ```sh
   go build -o diskbench ./cmd/diskbench
   ```

2. Preview what the quick profile does on your target, without running fio:

   ```sh
   ./diskbench plan --target TARGET_DIR --profile quick
   ```

   Replace `TARGET_DIR` with a directory on the filesystem you want to measure, for example `/mnt/nvme/bench`. The plan lists every job, its duration and the estimated total.

3. Run the profile:

   ```sh
   ./diskbench run --target TARGET_DIR --profile quick --label "LABEL"
   ```

   Replace `LABEL` with a name for this run, for example `990 Pro 2TB, ext4`. Without `--label`, the run is named after the disk model.

4. Open the report. When the run ends, `diskbench` prints its path, for example `results/20261211T150301Z-990-pro-2tb-ext4/report/index.html`, and the path of the run archive next to the run directory. The page works offline and contains everything it needs.

To compare runs, see [Compare runs](#compare-runs). To run `diskbench` without installing Go or fio, see [Run in a container](#run-in-a-container).

## What the suite measures

The suite groups its jobs into categories. Each job is one fio job file and reports one headline number, declared in the file.

| Category | Tests | What it tells you |
| --- | --- | --- |
| Peak performance | 1 MiB sequential read and write at QD32, as short bursts without ramp-up and as steady runs | Peak throughput, and what an SLC write cache delivers before it fills |
| Sustained performance | Medium and long 1 MiB sequential writes, a long 4 KiB random write, a long 1 MiB sequential read | The write cache cliff, post-cache steady state, write consistency and thermal throttling |
| Random performance | 4, 8 and 16 KiB random read and write at QD32 | Small-block IOPS at common database page sizes |
| Mixed workloads | 70/30 and 50/50 random read/write; a QD1 reader next to a sequential or random writer | Real-world mixes and read latency under write contention |
| Latency | 4 KiB random read, write and 70/30 mixed at QD1, and 70/30 at QD16 | Completion latency percentiles from p50 to p99.99 |
| Scalability | Queue depth 1 to 64, 1 to 16 jobs, block size 4 KiB to 1 MiB | Where throughput saturates and where latency starts to climb |
| Cache behaviour | Sequential read, random read and sequential write, each buffered and with `O_DIRECT` | The effect of the page cache and read-ahead |
| Flush and durability | 4 KiB appends with `fdatasync`, alone and next to a sequential writer; 4 KiB random writes with `fsync`; 16 KiB writes with `O_DIRECT` and `O_DSYNC` | Commit latency as a database sees it, and how much a background write load such as a checkpoint delays commits |
| Filesystem metadata | File create, stat and delete, with 1 and 4 jobs | Metadata and journal performance |
| Trim and discard | Hole punching on a filesystem; `BLKDISCARD` and trim-then-write on a block device | How the stack handles deallocation |

Before the measured tests, a preparation job writes the whole working set once, so reads hit written blocks rather than sparse or trimmed ones. Trim jobs run last because they destroy the working set.

While fio runs, `diskbench` samples the target device once a second from `/proc/diskstats`, as `iostat -x` does, and reads the drive temperature from the kernel's hwmon sensors when the driver provides one.

## Profiles

A profile chooses the jobs, their order, the working set size and the runtimes. Durations exclude the size-bound jobs (the preparation fill and the metadata tests), whose length depends on device speed.

| Profile | Jobs | Working set | Sustained runtime | Duration on a filesystem |
| --- | --- | --- | --- | --- |
| `quick` | 15 | 4 GiB | 3 minutes | About 7 minutes |
| `standard` | 38 | 16 GiB | 30 minutes | About 2 hours |
| `full` | 43 | 64 GiB | 60 minutes | About 4.5 hours |

Run `./diskbench list` to see every profile and job, and `./diskbench plan` for the exact duration on your target.

Choose a working set larger than the drive's DRAM cache and, ideally, larger than the free memory of the host, so buffered tests can't run from the page cache. A larger working set also leaves less free space on the drive, which shrinks a dynamic SLC cache. Sustained tests run long enough to exhaust any write cache regardless of the working set size.

## Common options

The following flags of `run` and `plan` adjust a profile:

| Flag | Effect |
| --- | --- |
| `--size SIZE` | Sets the working set, for example `64GiB`. IEC units and bare letters such as `G` are powers of two; SI units such as `GB` are powers of ten. |
| `--runtime CLASS=DURATION` | Overrides one runtime class: `burst`, `point` (one step of a sweep), `standard`, `medium` or `sustained`. Repeat the flag for several classes, for example `--runtime sustained=60m`. |
| `--ramp-time DURATION` | Sets the ramp-up that steady tests exclude from their statistics. |
| `--settle-time DURATION` | Sets the idle pause between jobs, which gives the drive time to flush its write cache. |
| `--only LIST` | Runs only the listed job IDs or categories of the profile, for example `--only random,latency/randread-4k-qd1`. |
| `--ioengine ENGINE` | Selects `libaio` (default) or `io_uring` for the queue depth tests. |
| `--results DIR` | Sets where run directories go. Keep it off the disk under test. |
| `--keep-data` | Keeps the data file after the run. By default `diskbench` deletes it. |
| `--no-health` | Skips the `smartctl` snapshots. |
| `--suite DIR` | Uses your own job files and profiles instead of the built-in suite. |
| `--log-level LEVEL` | Sets the log detail: `debug`, `info` (default), `warn` or `error`. |

`diskbench` writes the plan and the report path to standard output, and logs the progress of every job to standard error: one line when a job starts and one per reporting group when it ends, with its IOPS, throughput and p99 latency. Log lines are coloured on a terminal unless the `NO_COLOR` environment variable is set. Run `./diskbench --help` or `./diskbench COMMAND --help` for every flag.

Press Ctrl+C once to stop a run cleanly: fio stops the current job and still writes its results, and `diskbench` writes the report for the finished jobs. Press it again to quit immediately.

## Benchmark a raw block device

A raw device removes filesystem effects and enables the `BLKDISCARD` trim tests. Metadata and hole-punching tests need a filesystem and are skipped.

To benchmark an unused device, run the following command as root:

```sh
./diskbench run --target /dev/DEVICE --destroy-data /dev/DEVICE --profile standard
```

Replace `DEVICE` with the device name, for example `nvme1n1`. The working set is the first `--size` bytes of the device.

## Run in a container

Each release publishes a container image, `ghcr.io/pkgshed/diskbench`, for Linux on amd64 and arm64. The image holds `diskbench`, fio and `smartctl`, so the host needs only a container engine such as Docker or Podman. It takes the same commands and flags as the binary.

To run the quick profile on a filesystem, run the following command:

```sh
docker run --rm \
  --hostname "$(hostname)" \
  --volume TARGET_DIR:/target \
  --volume RESULTS_DIR:/work/results \
  ghcr.io/pkgshed/diskbench:VERSION run --target /target --profile quick
```

Replace `TARGET_DIR` with the absolute path of a directory on the filesystem that you want to measure, `RESULTS_DIR` with the absolute path of a directory on another disk, and `VERSION` with a release, such as `0.1.0`. The run directory, with the report and the run archive, goes to `RESULTS_DIR`.

A run in a container differs from a run on the host in the following points:

- Mount both directories. Without the mount at `/target`, the run measures the storage of the container engine. Without the mount at `/work/results`, the results are gone when the container exits.
- `--hostname` gives the run the name of the host. Without it, the report shows the ID of the container. The report names the Alpine Linux release of the image as the operating system, next to the kernel of the host.
- Drive health snapshots need direct access to the drive, which `--privileged` grants. Without it, the run logs a warning and records no drive health.
- A filesystem that reports no device number of its own, such as btrfs, needs `--privileged` as well, because `diskbench` then finds the disk through its device file. Without it, the run records no device samples and no drive temperature.

To benchmark a raw block device, as [Benchmark a raw block device](#benchmark-a-raw-block-device) describes, give the container the devices of the host with `--privileged`:

```sh
docker run --rm --privileged \
  --hostname "$(hostname)" \
  --volume RESULTS_DIR:/work/results \
  ghcr.io/pkgshed/diskbench:VERSION run --target /dev/DEVICE --destroy-data /dev/DEVICE --profile standard
```

To serve the viewer from the image, as [Open run archives](#open-run-archives) describes, publish its port:

```sh
docker run --rm --publish 127.0.0.1:8080:8080 ghcr.io/pkgshed/diskbench:VERSION serve --listen 0.0.0.0:8080
```

The viewer is then at `http://127.0.0.1:8080/` on the host.

## Read the report

The report opens with an overview: notices about skipped or failed jobs, tiles with one headline per category (or, when comparing, one score per run), and dot plots of every headline result on log scales. A section per category follows, with one card per test, and the report ends with run details and drive health.

All charts behave as one coordinated visualization:

- The run chips at the top are the shared legend and filter. Click a chip to hide or show a run in every chart and table, or Alt-click it to show only that run. Click **×** on a chip to remove the run from the page. Each run keeps its colour while it stays open.
- The latency percentile selector, from p50 to p99.99, drives every latency chart and table column, and the marker in every latency distribution.
- Hovering over a run in a chart, chip or table row highlights that run everywhere on screen.
- Within a test card, charts that share an axis share their pointer, tooltip and zoom. Drag a slider under a timeline, or hold Shift and scroll, to zoom all timelines of the test together.
- Clicking a point in the overview jumps to the test it summarizes.

Each test card holds a summary table and, depending on the test, these charts:

- Sweeps: throughput and latency against queue depth, job count or block size, and latency against throughput, where the knee of the curve shows queueing that costs latency without adding throughput.
- Other tests: latency distributions on a percentile axis where p90, p99 and p99.9 are evenly spaced, and paired throughput and latency timelines, with device utilization and temperature when the device could be monitored.
- Long timelines: a consistency note with the starting and steady throughput, the slowest 1 % of seconds as a share of the median, and the point where throughput dropped for good. For writes, the data written before that drop approximates the size of the drive's fast write cache.

Every chart has a data table in the card, and the CSV files hold all values.

### Open run archives

Any report page opens run archives, the `.diskbench.zip` files that `diskbench run` writes. The page reads them in the browser, so the files stay on your computer.

To get a page without runs, the viewer, do one of the following:

- Write the viewer to a file, and open that file in your browser:

  ```sh
  ./diskbench viewer FILE
  ```

  Replace `FILE` with the path of the page, for example `diskbench-viewer.html`. `diskbench` never replaces an existing file.

- Serve the viewer from `diskbench`, and open the address it prints:

  ```sh
  ./diskbench serve
  ```

  The viewer is at `http://127.0.0.1:8080/` until you press Ctrl-C. To use another address, pass `--listen HOST:PORT`, where port 0 picks a free port. The server sends only the page. Its content security policy forbids the page to fetch or load anything from the network, so archives never leave your browser, even when others reach the viewer through `--listen`.

To add runs to a page, do one of the following:

- Click **Open archives…** next to the run chips, and select one or more archives.
- Drag archives from your file manager and drop them anywhere on the page.

The page holds up to eight runs. It skips a file that isn't a run archive, that was written by a newer `diskbench`, or that holds a run the page already shows, and it names each skipped file with the reason. A page without runs shows only the button to open archives.

### Report files

The report directory contains the following files:

| File | Content |
| --- | --- |
| `index.html` | The interactive report, with its code, styles and data inlined |
| `report.json` | The data embedded in the page: one document per run, and the baseline |
| `summary.csv` | One row per run, test, group and direction: workload parameters, IOPS, MB/s, mean, min, max and percentile latencies, CPU usage |
| `latency-percentiles.csv` | Latency distributions, one row per percentile |
| `timeseries.csv` | Per-second IOPS, MB/s and latency percentiles |
| `device-timeseries.csv` | Per-second device utilization, queue size, IOPS, MB/s, await and temperature |

Throughput uses decimal units, as drive specifications do: 1 MB/s is 10^6 bytes per second. Latencies in CSV files are in microseconds.

## Compare runs

To compare runs, open their archives in one report page or in the viewer, as described in [Open run archives](#open-run-archives). The first run you open is the baseline. To choose another, use the **Baseline** menu next to the run chips.

To write a comparison page that opens with its runs already loaded, pass up to eight run directories to `report`:

```sh
./diskbench report --output compare results/RUN_A results/RUN_B results/RUN_C
```

Replace `RUN_A`, `RUN_B` and `RUN_C` with run directory names. The first run is the baseline; choose another with `--baseline 2` or `--baseline LABEL`.

The page computes the comparison itself, from each run's headline numbers. For each test, the comparison takes its headline metric: the best point of a sweep, one value per group for tests with several groups, and one value otherwise. Each value becomes a ratio to the baseline, oriented so that above 1 is better: throughput ratios divide the run by the baseline, latency ratios the baseline by the run. A run's score is the geometric mean of its ratios, overall and per category, so one extreme test can't dominate. Preparation jobs don't count.

The overview of a comparison offers two downloads: `comparison.csv`, with every headline number per run and its ratio to the baseline, and `scores.csv`, with the overall and per-category scores.

Compare runs only when their profiles, working sets and hosts match what you want to compare. The run details section of the report lists them side by side.

## How measurements are taken

- Latencies are fio completion latencies (`clat`), from submission to completion. Percentiles come from fio's latency histograms in its `json+` output, computed the way fio computes them.
- fio logs bandwidth, IOPS and latency histograms once a second, so timelines have one-second resolution. fio writes no histogram line for the final interval, so latency timelines end one second early.
- Burst and sustained tests have no ramp-up, so their timelines start from a rested drive. Other tests discard a ramp-up period.
- Each job's working set is the same file or device region, so jobs influence each other through the drive's state. The settle time between jobs reduces this; the job order in each profile puts burst tests first and sustained and trim tests last.
- A target on tmpfs measures memory, not a disk. The report says so.

## Run directory

Every run creates a directory that keeps everything needed to rebuild or audit its report:

```text
results/20261211T150301Z-LABEL/
  run.json                          manifest: target, host, profile, variables, job status
  smart/DISK.before.json            smartctl snapshots, when available
  jobs/CATEGORY/NAME/job.fio        the job file as run
  jobs/CATEGORY/NAME/command.txt    the exact fio command and variables
  jobs/CATEGORY/NAME/fio.json       fio's json+ output
  jobs/CATEGORY/NAME/fio.stderr     fio's error output
  jobs/CATEGORY/NAME/monitor.csv    device samples
  jobs/CATEGORY/NAME/logs/          fio bandwidth, IOPS and histogram logs
  report/                           the report files
results/20261211T150301Z-LABEL.diskbench.zip
```

To rebuild a report, for example after updating `diskbench`, run `./diskbench report RUN_DIR`.

### Run archives

A run archive is a zip file that holds one run, for the report page to open and for you to keep or share. It contains the following entries:

| Entry | Content |
| --- | --- |
| `diskbench-archive.json` | The archive format, the version of the run document, the run label and the `diskbench` version that wrote it |
| `run-report.json` | The run document that the report page reads |
| `csv/` | The CSV files of the run, as described in [Report files](#report-files) |
| `raw/` | The run directory without its `report/` directory: manifest, job files, fio output, logs and device samples |

The raw run lets a later `diskbench` rebuild the run document after its format changes. The same run always gives the same archive bytes, because entries are sorted and carry the run's start time.

To archive a run again, for example a run from an older `diskbench` or one whose archive you deleted, run the following command:

```sh
./diskbench archive RUN_DIR
```

Replace `RUN_DIR` with the run directory, or with the `raw` directory unpacked from an archive. The archive goes next to it, or to the path you give with `--output`. `diskbench` never replaces an existing archive: delete the old file first.

## Job files

Every job is a plain fio job file in [`suite/jobs`](suite/jobs). A header of comments describes the test to `diskbench`; fio ignores it:

```ini
# diskbench:title       = 4 KiB random read, QD32
# diskbench:category    = random
# diskbench:metric      = read.iops
# diskbench:description = Small-block random read IOPS at a moderate queue depth.

[global]
filename=${TARGET}
size=${SIZE}
ioengine=${IOENGINE}
direct=1
time_based=1
runtime=${RUNTIME}
ramp_time=${RAMP_TIME}

[randread-4k]
rw=randread
bs=4k
iodepth=32
```

The header has these keys:

`title`, `category`
: Required. Name the test and the report section it appears in.

`metric`
: Required. The headline number, written as `DIRECTION.MEASURE`. The direction is `read`, `write`, `trim`, `sync` (fsync and fdatasync latency) or `total` (the sum of all directions). The measure is `iops`, `bandwidth` or a percentile such as `p99` or `p99.9`.

`sweep`
: Optional. Marks a scaling test whose sections vary `iodepth`, `numjobs` or `bs`. Separate the sections with `stonewall` so they run one after another.

`requires`
: Optional. Restricts the job to a `filesystem` or a `block-device` target.

`description`
: Optional. Explains what the test tells you.

`diskbench` sets the following variables for every job:

| Variable | Value |
| --- | --- |
| `TARGET` | The data file, `TARGET_DIR/diskbench.data`, or the block device |
| `SIZE` | The working set in bytes |
| `LOG_SIZE` | The size in bytes of the log region at the start of the working set: an eighth of the working set, at most 256 MiB, in whole 4 KiB blocks |
| `DATA_SIZE` | The rest of the working set in bytes, `SIZE` minus `LOG_SIZE`, starting at offset `LOG_SIZE` |
| `IOENGINE` | `libaio` or `io_uring` |
| `META_DIR` | The directory for metadata tests, `TARGET_DIR/diskbench.meta`; filesystem targets only |
| `RAMP_TIME` | The ramp-up in seconds |
| `BURST_RUNTIME`, `POINT_RUNTIME`, `RUNTIME`, `MEDIUM_RUNTIME`, `SUSTAINED_RUNTIME` | The runtime classes in seconds |

A job that pairs log writes with a background load writes the log with `size=${LOG_SIZE}` and the load with `offset=${LOG_SIZE}` and `size=${DATA_SIZE}`, so the two never share blocks.

`diskbench` refuses a job that uses any other variable, because fio would silently replace it with an empty string. It adds the reporting options itself: `json+` output, `group_reporting` and the bandwidth, IOPS and histogram logs.

To run a job file with plain fio, set its variables in the environment:

```sh
TARGET=/mnt/test/fio.data SIZE=17179869184 IOENGINE=libaio RUNTIME=60 RAMP_TIME=5 \
  fio --group_reporting suite/jobs/random/randread-4k-qd32.fio
```

### Customize the suite

To change jobs or profiles without rebuilding `diskbench`:

1. Copy the built-in suite to a directory:

   ```sh
   ./diskbench export-suite my-suite
   ```

2. Edit or add job files below `my-suite/jobs` and profiles in `my-suite/profiles`. A profile is a JSON file that lists job IDs, the working set, the ramp and settle times and the five runtime classes.

3. Use your suite with `--suite`:

   ```sh
   ./diskbench plan --suite my-suite --target TARGET_DIR --profile PROFILE
   ```

   Replace `PROFILE` with the file name of your profile without `.json`.

## Verify a release

Every release is signed with [cosign](https://github.com/sigstore/cosign). The signing uses no key: the workflow that builds the release signs with its GitHub identity, and [Sigstore](https://www.sigstore.dev) records each signature in its public transparency log. To verify a download, you need cosign 3 or later.

Each archive of a release, and its `checksums.txt`, has a signature next to it: a file with the same name and the ending `.sigstore.json`. To verify an archive, download it with its signature into one directory, and run the following command there:

```sh
cosign verify-blob \
  --certificate-identity "https://github.com/pkgshed/benchmarking-io/.github/workflows/goreleaser.yml@refs/tags/TAG" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --bundle ARCHIVE.sigstore.json \
  ARCHIVE
```

Replace `TAG` with the tag of the release, such as `v0.1.0`, and `ARCHIVE` with the name of the archive, such as `diskbench_0.1.0_linux_amd64.tar.gz`. cosign prints `Verified OK` when the workflow of this repository signed exactly this file for exactly this tag. A file that changed, or a signature from another repository, workflow or tag, fails.

To verify the container image, run the following command:

```sh
cosign verify \
  --certificate-identity "https://github.com/pkgshed/benchmarking-io/.github/workflows/goreleaser.yml@refs/tags/TAG" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  ghcr.io/pkgshed/diskbench:VERSION
```

Replace `VERSION` with the version of the image, such as `0.1.0`, and `TAG` with its tag, such as `v0.1.0`.

## Development

The code is organized as follows:

| Path | Responsibility |
| --- | --- |
| `cmd/diskbench` | Command-line interface |
| `suite` | Built-in job files and profiles, embedded into the binary |
| `internal/jobfile` | Job file header, sections, reporting groups and duration estimates |
| `internal/profile`, `internal/catalogue` | Profiles and suite loading |
| `internal/target` | Target inspection, device resolution through sysfs, safety checks |
| `internal/runner` | Running fio, the monitor and `smartctl`; the run manifest |
| `internal/fio` | Parsing fio's JSON+ output, logs and histograms |
| `internal/results`, `internal/headline` | Loading runs, timeline analysis, and the headline number of each test |
| `internal/report` | The run document, JSON and CSV files, and the embedded report page |
| `internal/archive` | Run archives |
| `web/report` | The report page: a Solid and TypeScript app built into one HTML file |

The [justfile](justfile) holds the common tasks. Run `just` to list them. The main ones:

| Recipe | Effect |
| --- | --- |
| `just build` | Builds `diskbench` into the repository root. |
| `just check` | Runs every check: Go lint and tests, the change files, frontend lint, types and tests, and the freshness of generated files. |
| `just lint` | Runs golangci-lint with the rules in [`.golangci.yml`](.golangci.yml). |
| `just fmt` | Formats the Go and frontend code. |
| `just update-golden` | Rewrites the golden files under `testdata/` after an intended output change. |
| `just generate-types` | Regenerates the TypeScript types of the report data from `internal/report/model.go`. |
| `just frontend-dev` | Serves the report page with live reload on the data of the Go test fixture. |
| `just frontend-build` | Builds the report page into `internal/report/frontend/index.html`. |
| `just demo-report` | Builds a sample report from a short run on tmpfs, so report changes can be checked without wearing a disk. |
| `just change` | Records a change for the changelog, see [Changelog](#changelog). |
| `just changes` | Checks the change files and the changelog. |

golangci-lint, tygo, wlz and frz are pinned in their own modules below [`tools`](tools) and run through `go tool`, so they need no separate installation. Recipes longer than a few lines live in [`scripts`](scripts).

### Report page

The report page lives in [`web/report`](web/report): a [Solid](https://www.solidjs.com) app in TypeScript, built with Vite and `vite-plugin-singlefile` into one self-contained HTML file. It draws its charts with a tree-shaken build of [Apache ECharts](https://echarts.apache.org). The frontend tools need [bun](https://bun.sh) and [Node.js](https://nodejs.org), which runs Vite and vitest. The `packageManager` field of `web/report/package.json` names the bun version, `web/report/.nvmrc` names the Node.js version, and the lockfile pins every package.

The build writes `internal/report/frontend/index.html`, which is committed and embedded into the Go binary, so building or installing `diskbench` needs Go only. When `diskbench` writes a report, it replaces the page's two placeholders with the report title and the JSON data. `just check` rebuilds the page and fails when the committed file is out of date.

The TypeScript types of the report data are generated from the Go model with [tygo](https://github.com/gzuidhof/tygo), so both sides change together. The Go tests keep the document of a sample run as the golden file `internal/report/testdata/run-report.json.golden`; the frontend tests and the development server use it as their data. Merging runs and comparing them happen only in the page, in `web/report/src/model`.

The page reads archives with its own small zip reader in `web/report/src/archive`, on the browser's `DecompressionStream`. It reads only the entries it needs and checks their size limits and checksums. The Go tests keep the archive of the sample run as the golden file `internal/archive/testdata/fixture.diskbench.zip.golden`, and the frontend tests read the same file, so a format change on either side fails a test.

A build plugin collects the licences of the bundled packages into the page, where the footer shows them under **Third-party licences**.

The tests use recorded fio output and need neither fio nor a disk. They follow the arrange, act, assert pattern with testify and load their inputs from `testdata/` directories. Large expected outputs, such as the CSV exports and the plan text, are golden files compared with `gotest.tools/v3/golden`; after an intended change, review the diff of `just update-golden`. The frontend tests use vitest and cover the formatting, data access, comparison, archive reading and chart building code.

### Changelog

[`CHANGELOG.md`](CHANGELOG.md) lists the changes of each release. [wandelzeug](https://github.com/pkgshed/wandelzeug) writes it from change files in `.changes/unreleased`, one Markdown file per change, so branches don't conflict over the changelog. Its configuration is [`.changes/wandelzeug.yaml`](.changes/wandelzeug.yaml).

When users of `diskbench` notice a change, such as a new option, a changed default or a fixed bug, record it on the same branch:

```sh
just change
```

`just change` runs `wlz new`, which asks for the kind of the change, such as `Added` or `Fixed`, and the text of its entry. To record a change without questions, pass them as options:

```sh
just change --kind Added --body "* TEXT"
```

Replace `TEXT` with the entry as users read it, for example `` `--keep-data` for `run`, which keeps the data file after the run``. The kinds `Changed` and `Fixed` also take `--breaking` or `--no-breaking`. Commit the change file together with the change. Refactoring, tests and CI need no change file.

`just check` validates the change files and the changelog. Don't edit the changelog between its `wlz` markers by hand: wandelzeug writes the releases there from the change files.

### Continuous integration and releases

Three GitHub Actions workflows in [`.github/workflows`](.github/workflows) build on each other:

| Workflow | Runs on | Effect |
| --- | --- | --- |
| CI | Pushes to `main`, pull requests | Runs `just check` |
| Release | Pushed version tags such as `v1.2.0` | Runs the CI checks, then builds, signs and publishes the release with [GoReleaser](https://goreleaser.com): the archives, the container image, and the notes from the changelog |
| Release rehearsal | Pushes to `main`, pull requests | Releases the pending changes with frz in the runner's checkout, then runs the release's GoReleaser steps without publishing, and builds and checks the container image |

The workflows install the tool versions the repository names: Go from `go.mod`, Node.js and bun as described in [Report page](#report-page), and `just` from the CI workflow. GoReleaser and cosign are the exceptions to the `tools` modules: their versions are pinned in `.github/workflows/goreleaser.yml`, and their actions install them there. [`.goreleaser.yaml`](.goreleaser.yaml) configures the release: `tar.gz` archives for Linux on amd64 and arm64, a checksum file, and the container image. The description of each GitHub release holds the notes of its version from the changelog, which `frz notes` renders. The configuration fixes timestamps, owners and file modes, so rebuilding a commit gives identical archives.

The [`Dockerfile`](Dockerfile) describes the container image: an Alpine Linux base, pinned by its digest, with fio and smartmontools, pinned by their versions. GoReleaser copies the binaries that it built into the image, for amd64 and arm64, and pushes the image to the GitHub container registry as `ghcr.io/pkgshed/diskbench`, with the version and `latest` as its tags. A pre-release doesn't move `latest`. The workflow also pins the QEMU and BuildKit images that build the image.

GoReleaser signs each archive, the checksum file and the pushed image with cosign, as [Verify a release](#verify-a-release) describes. The release workflow grants the job the identity token that cosign signs with, so the repository holds no signing key.

The rehearsal runs `frz release` in the runner's checkout. When no change is pending, it records a stand-in change first. It then builds the release with its notes, without publishing, and checks that the binary reports the new tag and that the archives match their checksums. GoReleaser builds images only while it publishes, so the rehearsal builds them with a snapshot, which pushes nothing. [`scripts/check-image.sh`](scripts/check-image.sh) then runs three short jobs in the amd64 image, and the arm64 image must start `diskbench` and fio under emulation. The rehearsal installs cosign but signs nothing, because every signature goes into the public log of Sigstore. A passing rehearsal and CI run on a commit of `main` mean that releasing that commit succeeds, except for the signing, the login to the registry and the push of the image, which only a release runs.

Releases use [freigabezeug](https://github.com/pkgshed/freigabezeug), which runs the pinned wlz as its engine, as [`.changes/freigabezeug.yaml`](.changes/freigabezeug.yaml) configures. To release the pending changes of `main` after its CI and rehearsal passed:

1. Check the release without changing anything:

   ```sh
   just release --dry-run
   ```

   The output names the version, which the kinds of the pending changes decide, for example `0.1.0`.

2. Release:

   ```sh
   just release
   ```

   frz has wandelzeug write the release into `CHANGELOG.md` and delete its change files, commits the result as `release VERSION`, and tags the commit with an annotated tag such as `v0.1.0`. git signs the tag when `tag.gpgSign` is on. frz pushes nothing.

3. Push the release commit and its tag:

   ```sh
   git push --atomic origin main TAG
   ```

   Replace `TAG` with the tag that frz created, for example `v0.1.0`. The tag starts the release workflow, which signs and publishes the GitHub release and the container image.

To see the notes of a release as its GitHub release shows them, run `just release-notes VERSION`, for example `just release-notes 0.1.0`. `diskbench --version` of a released binary reports its tag.

## Licence

For the licence of `diskbench`, see [LICENSE](LICENSE). The report page bundles Apache ECharts (Apache License 2.0) and Solid (MIT); each report lists the full licence texts of its bundled packages. The container image also holds fio and smartmontools, both under the GNU General Public License, and the packages of its Alpine Linux base, each under its own licence.
