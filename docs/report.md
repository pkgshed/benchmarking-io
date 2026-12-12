# The report

This guide is for people who look at `diskbench` runs in the viewer page. It shows how to open run archives, read the report, link to a test, and compare runs, and it lists the readings of the report and the CSV files of a run.

## Open run archives

`diskbench run` packs each run into a run archive, a `.diskbench.zip` file next to the run directory. You open archives in the viewer page that `diskbench serve` serves. The page reads archives in your browser, so the files stay on your computer. The release archives and the container image include the viewer page. A `diskbench` that `go install` built has none, and its `serve` command fails with an error.

1. Serve the viewer page:

   ```sh
   diskbench serve
   ```

   The command prints the address of the page, `http://127.0.0.1:8080/` by default, and serves it until you press Ctrl+C. To use another address, pass `--listen HOST:PORT`, where port `0` picks a free port.

2. Open the address in your browser.

3. Add runs in one of the following ways:

   - Click **Add runs** in the sidebar, or **Choose archives…** on an empty page, and select one or more archives.
   - Drag archives from your file manager and drop them anywhere on the page.

The page holds up to eight runs. It skips a file that isn't a run archive, that a newer `diskbench` wrote, or that holds a run the page already shows, and it lists each skipped file with the reason.

The server sends only the page. Its content security policy forbids the page to fetch or load anything from the network, so archives never leave your browser, even when others reach the viewer through `--listen`.

## Read the report

The page shows a bar across the top, a sidebar on the left, and the report in a framed panel beside the sidebar.

### App bar

The bar across the top names `diskbench` and its version, links the viewer and the About page, and switches the colour theme between the theme of the system, light, and dark. A build between releases shows **development build** in place of a version number; to see its version, hover over it. To see what a button that shows only an icon does, hover over it or move the keyboard focus to it.

### Sidebar

The sidebar lists the open runs and stays in view while the page scrolls. It has the following groups:

- **Runs:** a card per run, with its colour, its name, and, in a comparison, how it scores against the baseline. To hide or show a run in every chart and table, click its name. To show only that run, Alt-click its name. The **…** button of a card opens the menu of the run. In a comparison, the menu hides or shows the run, shows only this run, or makes it the baseline, which compares the other runs with it. **Remove from the page** takes the run off the page, and its archive stays where it is. Each run keeps its colour while it stays open. **Add runs** at the end of the list opens more archives.
- **View:** the latency percentile, from p50 to p99.99, which drives every latency chart and table column and the marker in every latency distribution. In a comparison, the **Name runs by** select is here as well; see [Compare runs](#compare-runs).
- **Sections:** the sections of the page, with the one in view marked. To go to a section, click it.

To give the charts the full width, click **Collapse the sidebar** at the top of the sidebar. The sidebar collapses to a strip with one colour per run; to hide or show a run, click its colour. To open the sidebar again, click **Expand the sidebar**. In a narrow window, the sidebar becomes a panel above the report.

### Sections of the report

The report has the following sections:

- **Overview:** notices about skipped or failed jobs and about results that measure something other than the drive; for a single run, tiles with one headline per category; for a comparison, the scores by category; and dot plots of every headline result on log scales.
- **One section per category:** a card per test.
- **Conclusion:** the most notable readings of the tests.
- **Run details:** what `diskbench` recorded about each run, and the health of its drive.

The charts act as one:

- When you hover over a run in a chart, a run card, or a table row, the page highlights that run everywhere on screen.
- Within a test card, charts that share an axis share their pointer, tooltip, and zoom. To zoom all timelines of a test together, drag a slider under a timeline, or hold Shift and scroll.
- To go to the test that a point of the overview summarizes, click the point.

Each test card holds a summary table and, depending on the test, the following charts:

- **Sweeps:** throughput and latency against queue depth, job count, or block size, and latency against throughput, where the knee of the curve shows queueing that costs latency without adding throughput.
- **Other tests:** latency distributions on a percentile axis where p90, p99, and p99.9 are evenly spaced, and paired throughput and latency timelines, with the utilization and the temperature of the device when `diskbench` could monitor it.

Below its charts, a test card holds its readings and a data table with every group, direction, and percentile. Both are closed until you open them. The CSV files hold all values; see [CSV files](#csv-files).

### Readings

A reading states what the numbers of a test show, in plain words and with the numbers it rests on, and then what they likely mean. An interpretation says "likely" or gives an example, because the numbers can't show what happens inside the drive. A reading stays out when the data doesn't support it, for example a percentile that too few samples back. The conclusion lists the most notable readings of the page, each with a link to its test.

The readings cover the following:

- **Comparison:** in how many tests each run did better or worse than the baseline, the median difference, and the largest gain and loss. Differences within 3 % count as equal.
- **Twin tests:** a test whose job file names the test it varies compares the two headlines. A latency test says how much an added load, such as a concurrent writer, slows its I/Os down. A throughput test says how much of the speed of the shorter run a long run keeps.
- **Sweeps:** the step at which throughput reaches 90 % of its best, and what the next step adds in throughput and costs in p99 latency.
- **Page cache:** how much faster or slower the buffered half of a cache test ran than its O_DIRECT half.
- **Durability:** synced writes or flushes per second, and how long a flush took. Flushes faster than 100 µs at the median draw a warning: something acknowledged them before the data reached flash, such as power-loss protection or a cache that loses data on a power failure.
- **Latency tail:** how much longer the slowest I/Os took than the median, when p99.9 or p99 is at least 10 times the median, and always for the headline of a latency test. A percentile counts only with at least ten samples beyond it.
- **Mixed workloads:** whether reads or writes waited at least twice as long at p99.
- **Consistency:** for timelines of 30 seconds or more, the starting and the steady throughput, the slowest 1 % of seconds as a share of the median, and the point where throughput dropped for good. Only a drop of writes to half or less names the fast write cache of the drive, whose size the data written before the drop approximates.
- **Latency spikes:** seconds whose p99 latency rose above 5 times its typical level, and whether throughput fell in the same seconds.
- **Heat:** for a test whose drive `diskbench` monitored, a drive that passed 70 °C, and whether its throughput fell to 80 % or less of the level before, which likely means thermal throttling.
- **Variation:** in a comparison, a difference smaller than how much the runs varied from second to second in their steady phase, measured as half the band from their slowest to their fastest 1 % of seconds. The test card says so, the comparison summary counts these differences, and the chart of the tests relative to the baseline draws them as hollow dots. One run of each can't show whether such a difference would repeat.
- **CPU:** jobs that kept a CPU busy, so the CPU likely limited their result. A notice warns about it, except on tmpfs.
- **Wear:** in the run details, what an NVMe drive counted as written during the run, and how far its wear indicator rose. The write counters of SATA drives use units that differ by vendor, so they stay out.
- **Link:** a notice when results exceed what the SATA link of the disk carries, or what a spinning disk serves, which points to a cache in front of the disk.

### Run details

The run details at the end of the report list, for each run, what `diskbench` recorded and the labels that the run got:

- The rows start with how the run went, its settings, and what `diskbench` detected on the host, such as the disks and the kernel.
- A label with the key of something that `diskbench` detects shows next to the detected value, after `label:`. It never replaces that value. For example, a run in a container shows the operating system of the image, and below it your label with the operating system of the host.
- The other labels follow in a group of their own, one row per key. A run without the label shows a dash.
- With two or more runs on the page, a sentence above the table names the rows in which the runs differ, and each of those rows carries a `≠` sign. How a run went, such as its start time, doesn't count as a difference. A hidden run doesn't count either.

## Link to a test

Each section and test card of the report has an address of its own: the address of the page, followed by `#` and the names of the section and the test, such as `http://127.0.0.1:8080/#random-performance--4-kib-random-write-qd32`. To link to a test, follow these steps:

1. Click the link button next to the title of its test card. The address bar shows the address of the card.
2. Copy the address from the address bar.

The page holds no runs until its reader opens archives, so the link leads to its test once the reader opens an archive that holds the test. The links in the sidebar, the conclusion, and the overview change the address as well, so the Back button of your browser returns to where you were.

## CSV files

Every run archive holds the values of its run as CSV files, in its `csv` directory. A run archive is a zip file. To extract the CSV files, run the following command:

```sh
unzip ARCHIVE 'csv/*'
```

Replace `ARCHIVE` with the path of the run archive. The `csv` directory contains the following files:

| File | Content |
| --- | --- |
| `summary.csv` | One row per run, test, group, and direction: workload parameters, IOPS, MB/s, mean, min, max, and percentile latencies, and CPU usage |
| `latency-percentiles.csv` | Latency distributions, one row per percentile |
| `timeseries.csv` | Per-second IOPS, MB/s, and latency percentiles |
| `device-timeseries.csv` | Per-second device utilization, queue size, IOPS, MB/s, await, and temperature |
| `labels.csv` | The labels of the run, one row per label: run, key, and value |

Throughput uses decimal units, as drive specifications do: 1 MB/s is 10^6 bytes per second. Latencies in CSV files are in microseconds.

## Compare runs

To compare runs, open their archives in one viewer page; see [Open run archives](#open-run-archives). The first run that you open is the baseline. To choose another baseline, follow these steps:

1. In the sidebar, click the **…** button on the card of the run.
2. Click **Make baseline**.

The page calls each run by its name. When the runs differ in a setting, in something that `diskbench` detected, or in a label, the **Name runs by** select in the sidebar lists what they differ in. To call the runs by one of these everywhere on the page, select it. For example, select the I/O engine to call two runs of one drive `libaio` and `io_uring`. The following rules apply:

- The page calls a run by its label when the run has one for the entry, and otherwise by what `diskbench` recorded.
- Runs that share a value add their name in brackets, and a run without a value keeps its name.
- The run details then list the names of the runs in a row of their own. The run cards in the sidebar keep the name of each run as their title, and say what the page shows the run as.
- The choice lasts while the page is open, and no file keeps it. The `comparison.csv` and `scores.csv` downloads always use the names of the runs.

The page computes the comparison itself, from the headline numbers of each run. For each test, the comparison takes its headline metric: the best point of a sweep, one value per group for tests with several groups, and one value otherwise. Each value becomes a ratio to the baseline, oriented so that above 1 is better: throughput ratios divide the run by the baseline, and latency ratios divide the baseline by the run. The score of a run is the geometric mean of its ratios, overall and per category, so one extreme test can't dominate. Preparation jobs don't count.

The overview of a comparison offers two downloads: `comparison.csv`, with every headline number per run and its ratio to the baseline, and `scores.csv`, with the overall and per-category scores.

Compare runs only when their profiles, working sets, and hosts match what you want to compare. The run details list them side by side and mark every row in which the runs differ.
