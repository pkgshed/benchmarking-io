# Run in a container

This guide is for people who run `diskbench` in a container, so that the host needs no fio. Each release publishes a container image, `ghcr.io/pkgshed/diskbench`, for Linux on amd64 and arm64. The image holds `diskbench`, fio, and `smartctl`, and it takes the same commands and flags as the binary. For the commands and flags, see [Run benchmarks](usage.md).

## Before you begin

- Docker or Podman. The examples use `docker`.
- A directory for the results on a disk other than the one that you measure.

## Run a profile on a filesystem

To run the quick profile on a filesystem, run the following command:

```sh
docker run --rm \
  --hostname "$(hostname)" \
  --volume TARGET_DIR:/target \
  --volume RESULTS_DIR:/work/results \
  ghcr.io/pkgshed/diskbench:VERSION run --target /target --profile quick
```

Replace the following:

- `TARGET_DIR`: the absolute path of a directory on the filesystem that you want to measure.
- `RESULTS_DIR`: the absolute path of a directory on another disk.
- `VERSION`: a release, such as `0.1.0`.

The run directory and its run archive go to `RESULTS_DIR`.

## How a run in a container differs

A run in a container differs from a run on the host in the following points:

- Mount both directories. Without the mount at `/target`, the run measures the storage of the container engine. Without the mount at `/work/results`, the results are gone when the container exits.
- `--hostname` gives the run the name of the host. Without it, the run details show the ID of the container as the host. They name the Alpine Linux release of the image as the operating system, next to the kernel of the host. To record the operating system of the host as well, add a label such as `--label os="Debian 14"`, which the run details show next to the detected one.
- Drive health snapshots need direct access to the drive, which `--privileged` grants. Without it, the run logs a warning and records no drive health.
- A filesystem that reports no device number of its own, such as btrfs, needs `--privileged` as well, because `diskbench` then finds the disk through its device file. Without it, the run records no device samples and no drive temperature.

## Benchmark a raw block device

To benchmark a raw block device, as [Benchmark a raw block device](usage.md#benchmark-a-raw-block-device) describes, give the container the devices of the host with `--privileged`:

```sh
docker run --rm --privileged \
  --hostname "$(hostname)" \
  --volume RESULTS_DIR:/work/results \
  ghcr.io/pkgshed/diskbench:VERSION \
  run --target /dev/DEVICE --destroy-data /dev/DEVICE --profile standard
```

Replace `DEVICE` with the device name, for example `nvme1n1`, and the other placeholders as in [Run a profile on a filesystem](#run-a-profile-on-a-filesystem).

## Serve the viewer page

To serve the viewer page from the image, publish its port:

```sh
docker run --rm --publish 127.0.0.1:8080:8080 \
  ghcr.io/pkgshed/diskbench:VERSION serve --listen 0.0.0.0:8080
```

Replace `VERSION` with a release, such as `0.1.0`. The viewer page is then at `http://127.0.0.1:8080/` on the host. To open run archives in it, see [Open run archives](report.md#open-run-archives).
