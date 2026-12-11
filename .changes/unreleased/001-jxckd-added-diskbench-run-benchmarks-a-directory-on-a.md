---
kind: Added
---
* `diskbench run` benchmarks a directory on a filesystem, or a raw block device with `--destroy-data`, with a suite of fio jobs: peak and sustained throughput, random IOPS, mixed workloads, latency percentiles, queue depth, job count and block size scaling, page cache effects, flush and durability, filesystem metadata, and trim. It refuses a device that is mounted, used as swap, or part of an LVM or RAID stack.
* The profiles `quick`, `standard` and `full` choose the jobs, the working set and the runtimes. `--size`, `--runtime`, `--ramp-time`, `--settle-time` and `--only` adjust a profile, and `--ioengine` selects `libaio` or `io_uring` for the queue depth tests.
* `diskbench plan` shows the jobs of a profile and their duration on a target without running fio, and `diskbench list` shows every profile and job.
* While fio runs, `diskbench` samples the target device once a second from `/proc/diskstats` and reads the drive temperature from the hwmon sensors of the kernel. With `smartctl` installed, it records the health of the drive before and after a run.
* Each run writes an offline HTML report with coordinated charts: run chips that filter every chart, one latency percentile selector for all latency charts, a shared zoom for the timelines of a test, sweep charts that show where latency climbs without more throughput, and consistency notes that estimate the size of the fast write cache. `report.json` and CSV files hold every value.
* Each run also writes a run archive, a `.diskbench.zip` file with the run document, its CSV files and the raw fio data. `diskbench archive` writes the archive of an existing run directory.
* Every report page opens up to eight run archives from your disk, with a button or by drag and drop, and compares them against a baseline with a score per run and per category. `comparison.csv` and `scores.csv` download the comparison.
* `diskbench viewer FILE` writes a report page without runs, and `diskbench serve` serves that page. The archives that you open stay in your browser, because the page may load nothing from the network.
* `diskbench report` builds the report of a run directory again, or a comparison page of up to eight run directories.
* `diskbench export-suite` copies the built-in job files and profiles into a directory, and `--suite` runs your own suite from there.
* Each release on GitHub has archives of `diskbench` for Linux on amd64 and arm64, with their checksums in `checksums.txt`.
