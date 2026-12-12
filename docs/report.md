# The report

This guide covers how to open a run in the viewer page, how to read its report, the CSV files of a run, and how to compare runs.

## Open run archives

`diskbench run` packs each run into a run archive, a `.diskbench.zip` file next to the run directory. To look at a run, open its archive in the viewer page that `diskbench` serves. The page reads archives in the browser, so the files stay on your computer. The viewer page is part of the release archives and of the container image. A `diskbench` that `go install` built has none, and its `serve` command says so.

1. Serve the viewer, and open the address it prints:

   ```sh
   diskbench serve
   ```

   The viewer is at `http://127.0.0.1:8080/` until you press Ctrl-C. To use another address, pass `--listen HOST:PORT`, where port 0 picks a free port. The server sends only the page. Its content security policy forbids the page to fetch or load anything from the network, so archives never leave your browser, even when others reach the viewer through `--listen`.

2. Add runs to the page in one of the following ways:

   - Click **Add runs** in the sidebar, or **Choose archives…** on an empty page, and select one or more archives.
   - Drag archives from your file manager and drop them anywhere on the page.

The page holds up to eight runs. It skips a file that isn't a run archive, that was written by a newer `diskbench`, or that holds a run the page already shows, and it names each skipped file with the reason.

## Read the report

A bar across the top of the page names `diskbench` and its version, links the viewer and the About page, and switches the colour theme between the theme of the system, light and dark. Hover over a button that shows only an icon, or move the keyboard focus to it, to see what it does. A build between releases shows **development build** in place of a version number. Hover over it to see its version. The report fills the framed panel below the bar.

The sidebar on the left of the panel lists the open runs and stays in view while the page scrolls:

- **Runs:** one card per run, with its colour, its name, and in a comparison how it scores against the baseline. Click the name of a run to hide or show it in every chart and table, or Alt-click it to show only that run. The **…** button of a card opens the menu of the run. In a comparison, the menu hides or shows the run, shows only this run, or makes it the baseline, which compares the other runs with it. **Remove from the page** takes the run off the page, and its archive stays where it is. Each run keeps its colour while it stays open. **Add runs** at the end of the list opens more archives.
- **View:** the latency percentile, from p50 to p99.99, which drives every latency chart and table column and the marker in every latency distribution. In a comparison, the **Name runs by** select is here as well, see [Compare runs](#compare-runs).
- **Sections:** the sections of the page, with the one in view marked. Click one to go to it.

The **Collapse the sidebar** button, at the top of the sidebar, collapses it to a strip with one colour per run, which gives the charts the full width. Click a colour to hide or show its run, and **Expand the sidebar** to open the sidebar again. In a narrow window, the sidebar becomes a panel above the report.

The report opens with an overview: notices about skipped or failed jobs, for a single run tiles with one headline per category, for a comparison the scores by category, and dot plots of every headline result on log scales. A section per category follows, with one card per test. The conclusion lists the most notable readings of the tests, and the report ends with run details and drive health.

All charts behave as one coordinated visualization:

- Hovering over a run in a chart, a run card or a table row highlights that run everywhere on screen.
- Within a test card, charts that share an axis share their pointer, tooltip and zoom. Drag a slider under a timeline, or hold Shift and scroll, to zoom all timelines of the test together.
- Clicking a point in the overview jumps to the test it summarizes.

Each test card holds a summary table and, depending on the test, these charts:

- Sweeps: throughput and latency against queue depth, job count or block size, and latency against throughput, where the knee of the curve shows queueing that costs latency without adding throughput.
- Other tests: latency distributions on a percentile axis where p90, p99 and p99.9 are evenly spaced, and paired throughput and latency timelines, with device utilization and temperature when the device could be monitored.

Every chart has a data table in the card, and the CSV files hold all values.

Below its charts, each test card holds its readings, closed like its data table until you open them: what the numbers show, in plain words and with the numbers they rest on, followed by what they likely mean. An interpretation says "likely" or gives an example, because the page can't look inside the drive. A reading stays out when the data doesn't support it, for example a percentile that too few samples back. The conclusion after the tests lists the most notable readings of the page, each with a link to its test, and notices at the top of the overview warn about results that measure something other than the drive. The readings cover the following:

- **Comparison:** in how many tests each run did better or worse than the baseline, the median difference, and the largest gain and loss. Differences within 3 % count as equal.
- **Twin tests:** a test whose job file names the test it varies compares the two headlines. A latency test says how much an added load, such as a concurrent writer, slows its I/Os down. A throughput test says how much of the speed of the shorter run a long run keeps.
- **Sweeps:** the step at which throughput reaches 90 % of its best, and what the next step adds in throughput and costs in p99 latency.
- **Page cache:** how much faster or slower the buffered half of a cache test ran than its O_DIRECT half.
- **Durability:** synced writes or flushes per second, and how long a flush took. Flushes faster than 100 µs at the median draw a warning: something acknowledged them before the data reached flash, such as power-loss protection or a cache that loses data on a power failure.
- **Latency tail:** how much longer the slowest I/Os took than the median, when p99.9 or p99 is at least 10 times the median, and always for the headline of a latency test. A percentile counts only with at least ten samples beyond it.
- **Mixed workloads:** whether reads or writes waited at least twice as long at p99.
- **Consistency:** for timelines of 30 seconds or more, the starting and steady throughput, the slowest 1 % of seconds as a share of the median, and the point where throughput dropped for good. Only a drop of writes to half or less names the fast write cache of the drive, whose size the data written before the drop approximates.
- **Latency spikes:** seconds whose p99 latency rose above 5 times its typical level, and whether throughput fell in the same seconds.
- **Heat:** for a test whose drive was monitored, a drive that passed 70 °C, and whether its throughput fell to 80 % or less of the level before, which likely means thermal throttling.
- **Variation:** in a comparison, a difference smaller than how much the runs varied from second to second in their steady phase, measured as half the band from their slowest to their fastest 1 % of seconds. The test card says so, the comparison summary counts these differences, and the chart of the tests relative to the baseline draws them as hollow dots. One run of each can't show whether such a difference would repeat.
- **CPU:** jobs that kept a CPU busy, so the CPU likely limited their result. A notice warns about it, except on tmpfs.
- **Wear:** in the run details, what an NVMe drive counted written during the run, and how far its wear indicator rose. The write counters of SATA drives use units that differ by vendor, so they stay out.
- **Link:** a notice when results exceed what the SATA link of the disk carries, or what a spinning disk serves, which points to a cache in front of the disk.

The run details at the end of the report list, for each run, what `diskbench` recorded and the labels that the run got:

- The rows start with how the run went, its settings, and what `diskbench` detected on the host, such as the disks and the kernel.
- A label with the key of something that `diskbench` detects shows next to the detected value, after `label:`. It never replaces that value. For example, a run in a container shows the operating system of the image, and below it your label with the operating system of the host.
- The other labels follow in a group of their own, one row per key. A run without the label shows a dash.
- With two or more runs on the page, a sentence above the table names the rows in which the runs differ, and each of those rows carries a `≠` sign. How a run went, such as its start time, doesn't count as a difference. A hidden run doesn't count either.

## CSV files

Every run archive holds the values of its run as CSV files, in its `csv` directory. A run archive is a zip file, so any unzip tool gets them out, for example `unzip ARCHIVE 'csv/*'`. The directory contains the following files:

| File | Content |
| --- | --- |
| `summary.csv` | One row per run, test, group and direction: workload parameters, IOPS, MB/s, mean, min, max and percentile latencies, CPU usage |
| `latency-percentiles.csv` | Latency distributions, one row per percentile |
| `timeseries.csv` | Per-second IOPS, MB/s and latency percentiles |
| `device-timeseries.csv` | Per-second device utilization, queue size, IOPS, MB/s, await and temperature |
| `labels.csv` | The labels of the run, one row per label: run, key and value |

Throughput uses decimal units, as drive specifications do: 1 MB/s is 10^6 bytes per second. Latencies in CSV files are in microseconds.

## Compare runs

To compare runs, open their archives in one viewer page, as described in [Open run archives](#open-run-archives). The first run you open is the baseline. To choose another, open the menu of that run with the **…** button of its card in the sidebar, and click **Make baseline**.

The page calls each run by its name. When the runs differ in a setting, in something that `diskbench` detected, or in a label, the **Name runs by** select in the sidebar lists what they differ in. Choose an entry to call the runs by it everywhere on the page, for example `libaio` and `io_uring` for two runs of one drive with different I/O engines. The following rules apply:

- A run is called by its label when it has one for the entry, and otherwise by what `diskbench` recorded.
- Runs that share a value add their name in brackets, and a run without a value keeps its name.
- The run details then list the names of the runs in a row of their own. The run cards in the sidebar keep the name of each run as their title, and say what the page shows the run as.
- The choice lasts while the page is open, and no file keeps it. The `comparison.csv` and `scores.csv` downloads always use the names of the runs.

The page computes the comparison itself, from each run's headline numbers. For each test, the comparison takes its headline metric: the best point of a sweep, one value per group for tests with several groups, and one value otherwise. Each value becomes a ratio to the baseline, oriented so that above 1 is better: throughput ratios divide the run by the baseline, latency ratios the baseline by the run. A run's score is the geometric mean of its ratios, overall and per category, so one extreme test can't dominate. Preparation jobs don't count.

The overview of a comparison offers two downloads: `comparison.csv`, with every headline number per run and its ratio to the baseline, and `scores.csv`, with the overall and per-category scores.

Compare runs only when their profiles, working sets and hosts match what you want to compare. The run details list them side by side and mark every row in which the runs differ.
