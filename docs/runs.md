# Run data

This reference is for people who keep, share, or process `diskbench` runs. It describes what a run leaves on disk: its run directory, and the run archive that the viewer page opens.

## Run directory

Every run creates a directory that keeps everything needed to rebuild or audit its archive. The directory and its archive have the following layout:

```text
results/20261211T150301Z-NAME/
  run.json                          the manifest of the run
  smart/DISK.before.json            drive health before the run
  smart/DISK.after.json             drive health after the run
  jobs/CATEGORY/NAME/job.fio        the job file as run
  jobs/CATEGORY/NAME/command.txt    the exact fio command and variables
  jobs/CATEGORY/NAME/fio.json       fio's json+ output
  jobs/CATEGORY/NAME/fio.stderr     fio's error output
  jobs/CATEGORY/NAME/monitor.csv    device samples
  jobs/CATEGORY/NAME/logs/          fio bandwidth, IOPS, and histogram logs
results/20261211T150301Z-NAME.diskbench.zip
```

`run.json` holds the name, the labels, the target, the host, the profile, the variables, and the status of each job. The `smart` directory holds the `smartctl` snapshots of each disk, when `smartctl` could record them.

## Run archives

A run archive is a zip file that holds one run, for the viewer page to open and for you to keep or share. It contains the following entries:

| Entry | Content |
| --- | --- |
| `diskbench-archive.json` | The archive format, the version of the run document, the name of the run, and the `diskbench` version that wrote it |
| `run-report.json` | The run document that the viewer page reads |
| `csv/` | The CSV files of the run; see [CSV files](report.md#csv-files) |
| `raw/` | The run directory: manifest, job files, fio output, logs, and device samples |

The raw run lets a later `diskbench` rebuild the run document after its format changes. The same run always gives the same archive bytes, because the entries are sorted and carry the start time of the run.

To archive a run again, for example a run from an older `diskbench` or a run whose archive you deleted, run the following command:

```sh
diskbench archive RUN_DIR
```

Replace `RUN_DIR` with the run directory, or with the `raw` directory that you unpacked from an archive. `diskbench` writes the archive next to the directory, or to the path that you give with `--output`. It never replaces an existing archive, so delete the old file first.
