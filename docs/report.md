# The report

This guide covers how to read the report of a run, how to open run archives in a report page, the files of a report, and how to compare runs.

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

## Open run archives

Any report page opens run archives, the `.diskbench.zip` files that `diskbench run` writes. The page reads them in the browser, so the files stay on your computer.

To get a page without runs, the viewer, do one of the following:

- Write the viewer to a file, and open that file in your browser:

  ```sh
  diskbench viewer FILE
  ```

  Replace `FILE` with the path of the page, for example `diskbench-viewer.html`. `diskbench` never replaces an existing file.

- Serve the viewer from `diskbench`, and open the address it prints:

  ```sh
  diskbench serve
  ```

  The viewer is at `http://127.0.0.1:8080/` until you press Ctrl-C. To use another address, pass `--listen HOST:PORT`, where port 0 picks a free port. The server sends only the page. Its content security policy forbids the page to fetch or load anything from the network, so archives never leave your browser, even when others reach the viewer through `--listen`.

To add runs to a page, do one of the following:

- Click **Open archives…** next to the run chips, and select one or more archives.
- Drag archives from your file manager and drop them anywhere on the page.

The page holds up to eight runs. It skips a file that isn't a run archive, that was written by a newer `diskbench`, or that holds a run the page already shows, and it names each skipped file with the reason. A page without runs shows only the button to open archives.

## Report files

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
diskbench report --output compare results/RUN_A results/RUN_B results/RUN_C
```

Replace `RUN_A`, `RUN_B` and `RUN_C` with run directory names. The first run is the baseline; choose another with `--baseline 2` or `--baseline LABEL`.

The page computes the comparison itself, from each run's headline numbers. For each test, the comparison takes its headline metric: the best point of a sweep, one value per group for tests with several groups, and one value otherwise. Each value becomes a ratio to the baseline, oriented so that above 1 is better: throughput ratios divide the run by the baseline, latency ratios the baseline by the run. A run's score is the geometric mean of its ratios, overall and per category, so one extreme test can't dominate. Preparation jobs don't count.

The overview of a comparison offers two downloads: `comparison.csv`, with every headline number per run and its ratio to the baseline, and `scores.csv`, with the overall and per-category scores.

Compare runs only when their profiles, working sets and hosts match what you want to compare. The run details section of the report lists them side by side.
