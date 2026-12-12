# The benchmark suite

This reference is for people who want to know what `diskbench` measures, or who change its tests. It lists what the built-in suite measures, describes the format of its fio job files, and shows how to run a suite of your own. For the profiles, which choose jobs from the suite, see [Profiles](usage.md#profiles).

## What the suite measures

The suite groups its jobs into categories. Each job is one fio job file and reports one headline number, which the file declares. The following table lists the categories:

| Category | Tests | What it tells you |
| --- | --- | --- |
| Peak performance | 1 MiB sequential read and write at a queue depth (QD) of 32, as short bursts without ramp-up and as steady runs | Peak throughput, and what the fast write cache of an SSD, its SLC cache, delivers before it fills |
| Sustained performance | Medium and long 1 MiB sequential writes, a long 4 KiB random write, and a long 1 MiB sequential read | The write cache cliff, the steady state after the cache, write consistency, and thermal throttling |
| Random performance | 4, 8, and 16 KiB random read and write at QD32 | Small-block IOPS at common database page sizes |
| Mixed workloads | 70/30 and 50/50 random read and write; a QD1 reader next to a sequential or random writer | Real-world mixes, and read latency under write contention |
| Latency | 4 KiB random read, write, and 70/30 mix at QD1, and 70/30 at QD16 | Completion latency percentiles from p50 to p99.99 |
| Scalability | Queue depth from 1 to 64, from 1 to 16 jobs, and block size from 4 KiB to 1 MiB | Where throughput saturates, and where latency starts to climb |
| Cache behaviour | Sequential read, random read, and sequential write, each buffered and with `O_DIRECT` | The effect of the page cache and read-ahead |
| Flush and durability | 4 KiB appends with `fdatasync`, alone and next to a sequential writer; 4 KiB random writes with `fsync`; 16 KiB writes with `O_DIRECT` and `O_DSYNC` | Commit latency as a database sees it, and how much a background write load such as a checkpoint delays commits |
| Filesystem metadata | File create, stat, and delete, with 1 and 4 jobs | Metadata and journal performance |
| Trim and discard | Hole punching on a filesystem; `BLKDISCARD` and trim-then-write on a block device | How the stack handles deallocation |

Before the measured tests, a preparation job writes the whole working set once, so that reads hit written blocks rather than sparse or trimmed ones. Trim jobs run last, because they destroy the working set.

While fio runs, `diskbench` samples the target device once a second from `/proc/diskstats`, as `iostat -x` does. When the driver provides a temperature sensor, it also reads the drive temperature from the hwmon sensors of the kernel.

## Job files

Every job is a plain fio job file in [`suite/jobs`](../suite/jobs). A header of comments describes the test to `diskbench`, and fio ignores it. The following job file measures random read IOPS at QD32:

```ini
# diskbench:title       = 4 KiB random read, QD32
# diskbench:category    = random
# diskbench:metric      = read.iops
# diskbench:description = Random read IOPS at a moderate queue depth.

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

The header takes the following keys:

`title`, `category`
: Required. Name the test and the report section that it appears in.

`metric`
: Required. The headline number, written as `DIRECTION.MEASURE`. The direction is `read`, `write`, `trim`, `sync` (fsync and fdatasync latency), or `total` (the sum of all directions). The measure is `iops`, `bandwidth`, or a percentile such as `p99` or `p99.9`.

`sweep`
: Optional. Marks a scaling test whose sections vary `iodepth`, `numjobs`, or `bs`. Separate the sections with `stonewall`, so that they run one after another.

`requires`
: Optional. Restricts the job to a `filesystem` or a `block-device` target.

`reference`
: Optional. Names the job that this one varies, by its ID such as `latency/randread-4k-qd1`: the same I/O without an added load, or a shorter run of it. Both jobs must measure the same kind of metric. The viewer page compares their headlines in a reading on the test card.

`description`
: Optional. Explains what the test tells you.

`diskbench` sets the following variables for every job:

| Variable | Value |
| --- | --- |
| `TARGET` | The data file, `TARGET_DIR/diskbench.data`, or the block device |
| `SIZE` | The working set in bytes |
| `LOG_SIZE` | The size in bytes of the log region at the start of the working set: an eighth of the working set, at most 256 MiB, in whole 4 KiB blocks |
| `DATA_SIZE` | The rest of the working set in bytes, `SIZE` minus `LOG_SIZE`, starting at the offset `LOG_SIZE` |
| `IOENGINE` | `libaio` or `io_uring` |
| `META_DIR` | The directory for metadata tests, `TARGET_DIR/diskbench.meta`; filesystem targets only |
| `RAMP_TIME` | The ramp-up in seconds |
| `BURST_RUNTIME`, `POINT_RUNTIME`, `RUNTIME`, `MEDIUM_RUNTIME`, `SUSTAINED_RUNTIME` | The runtime classes in seconds |

A job that pairs log writes with a background load writes the log with `size=${LOG_SIZE}`, and the load with `offset=${LOG_SIZE}` and `size=${DATA_SIZE}`, so that the two never share blocks.

`diskbench` refuses a job that uses any other variable, because fio would silently replace it with an empty string. It adds the reporting options itself: `json+` output, `group_reporting`, and the bandwidth, IOPS, and histogram logs.

To run a job file with plain fio, set its variables in the environment. The following command runs the random read job against `/mnt/test/fio.data`, with a working set of 16 GiB:

```sh
TARGET=/mnt/test/fio.data SIZE=17179869184 IOENGINE=libaio \
  RUNTIME=60 RAMP_TIME=5 \
  fio --group_reporting suite/jobs/random/randread-4k-qd32.fio
```

## Customize the suite

To change jobs or profiles without rebuilding `diskbench`, follow these steps:

1. Copy the built-in suite to a directory:

   ```sh
   diskbench export-suite my-suite
   ```

2. Edit or add job files below `my-suite/jobs`, and profiles in `my-suite/profiles`. A profile is a JSON file that lists job IDs, the working set, the ramp and settle times, and the five runtime classes.

3. Preview a profile of your suite:

   ```sh
   diskbench plan --suite my-suite --target TARGET_DIR --profile PROFILE
   ```

   Replace `TARGET_DIR` with the directory to measure, and `PROFILE` with the filename of your profile without `.json`. To run the profile, use the same flags with `diskbench run`.
