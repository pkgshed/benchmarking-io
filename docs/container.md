# Run in a container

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
- `--hostname` gives the run the name of the host. Without it, the report shows the ID of the container. The report names the Alpine Linux release of the image as the operating system, next to the kernel of the host. To record the operating system of the host as well, add a label such as `--label os="Debian 14"`, which the report shows next to the detected one.
- Drive health snapshots need direct access to the drive, which `--privileged` grants. Without it, the run logs a warning and records no drive health.
- A filesystem that reports no device number of its own, such as btrfs, needs `--privileged` as well, because `diskbench` then finds the disk through its device file. Without it, the run records no device samples and no drive temperature.

To benchmark a raw block device, as [Benchmark a raw block device](usage.md#benchmark-a-raw-block-device) describes, give the container the devices of the host with `--privileged`:

```sh
docker run --rm --privileged \
  --hostname "$(hostname)" \
  --volume RESULTS_DIR:/work/results \
  ghcr.io/pkgshed/diskbench:VERSION run --target /dev/DEVICE --destroy-data /dev/DEVICE --profile standard
```

To serve the viewer from the image, as [Open run archives](report.md#open-run-archives) describes, publish its port:

```sh
docker run --rm --publish 127.0.0.1:8080:8080 ghcr.io/pkgshed/diskbench:VERSION serve --listen 0.0.0.0:8080
```

The viewer is then at `http://127.0.0.1:8080/` on the host.
