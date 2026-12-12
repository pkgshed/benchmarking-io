# Run data

This reference describes what a run leaves on disk: its run directory, and the run archive that the report page opens.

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

To rebuild a report, for example after updating `diskbench`, run `diskbench report RUN_DIR`.

## Run archives

A run archive is a zip file that holds one run, for the report page to open and for you to keep or share. It contains the following entries:

| Entry | Content |
| --- | --- |
| `diskbench-archive.json` | The archive format, the version of the run document, the run label and the `diskbench` version that wrote it |
| `run-report.json` | The run document that the report page reads |
| `csv/` | The CSV files of the run, as described in [Report files](report.md#report-files) |
| `raw/` | The run directory without its `report/` directory: manifest, job files, fio output, logs and device samples |

The raw run lets a later `diskbench` rebuild the run document after its format changes. The same run always gives the same archive bytes, because entries are sorted and carry the run's start time.

To archive a run again, for example a run from an older `diskbench` or one whose archive you deleted, run the following command:

```sh
diskbench archive RUN_DIR
```

Replace `RUN_DIR` with the run directory, or with the `raw` directory unpacked from an archive. The archive goes next to it, or to the path you give with `--output`. `diskbench` never replaces an existing archive: delete the old file first.
